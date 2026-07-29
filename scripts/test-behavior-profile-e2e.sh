#!/usr/bin/env bash
#
# E2E validation for the BehaviorProfile three-group separation feature.
#
# Validates scenarios S1-S3 end-to-end against a real control-plane process:
#   S1  Create a behavior profile via the HTTP API           -> persisted (SQLite row, returned with id)
#   S2  Create a room instance bound to that profile         -> etc/instances/index.json has behaviorProfileId
#   S3  Start the instance worker (dry-run)                  -> etc/instances/_runtime/<roomId>.yaml contains
#                                                               the behavior fields sourced from the profile
#
# Everything runs in an isolated temp BDR_DATA_DIR; the control plane is started
# with BDR_WORKER_DRY_RUN=1 so workers spawn with --dry-run (no Bilibili login).
#
# Dependencies: go, curl, python3 (used for JSON build/parse; jq not required).
#
# Usage:  ./scripts/test-behavior-profile-e2e.sh
# Exit:   0 on success, non-zero on first failed assertion.

set -euo pipefail

# ---------------------------------------------------------------------------
# Locate repo paths
# ---------------------------------------------------------------------------
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
APP_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"     # BilibiliDanmuRobot-app

PORT="${BDR_E2E_PORT:-19876}"
ADDR="127.0.0.1:${PORT}"
BASE="http://${ADDR}"
TOKEN="e2e-token-$$"
ROOM_ID="${BDR_E2E_ROOM:-90909090}"
SENTINEL_ROBOT="E2E_ROBOT_SENTINEL_$$"
SENTINEL_ENTRY="E2E_ENTRY_SENTINEL_$$"
SENTINEL_KEYWORD_KEY="e2eping"
SENTINEL_KEYWORD_VAL="E2E_PONG_SENTINEL_$$"
SENTINEL_CRON="E2E_CRON_SENTINEL_$$"
SENTINEL_WELCOME="E2E_WELCOME_SENTINEL_$$"

DATA_DIR="$(mktemp -d "${TMPDIR:-/tmp}/bdr-e2e-XXXXXX")"
BIN="${DATA_DIR}/bilidanmaku-e2e"
SERVER_PID=""
CODE_FILE="${DATA_DIR}/.http_code"

log()  { printf '\033[36m[e2e]\033[0m %s\n' "$*"; }
ok()   { printf '\033[32m[ ok ]\033[0m %s\n' "$*"; }
fail() { printf '\033[31m[FAIL]\033[0m %s\n' "$*" >&2; exit 1; }

cleanup() {
  local code=$?
  if [[ -n "${SERVER_PID}" ]] && kill -0 "${SERVER_PID}" 2>/dev/null; then
    kill "${SERVER_PID}" 2>/dev/null || true
    wait "${SERVER_PID}" 2>/dev/null || true
  fi
  if [[ -n "${DATA_DIR}" && -d "${DATA_DIR}" ]]; then
    rm -rf "${DATA_DIR}"
  fi
  if [[ ${code} -eq 0 ]]; then
    printf '\033[32m[done]\033[0m E2E passed; cleaned up %s\n' "${DATA_DIR}"
  else
    printf '\033[31m[done]\033[0m E2E failed (exit %s)\n' "${code}" >&2
  fi
}
trap cleanup EXIT

# ---------------------------------------------------------------------------
# Dependency checks
# ---------------------------------------------------------------------------
command -v go      >/dev/null 2>&1 || fail "go not found in PATH"
command -v curl    >/dev/null 2>&1 || fail "curl not found in PATH"
command -v python3 >/dev/null 2>&1 || fail "python3 not found in PATH"

# ---------------------------------------------------------------------------
# JSON helpers (python3-based)
# ---------------------------------------------------------------------------
# json_field <json> <dotted.path> : print a scalar field (empty if missing)
json_field() {
  JF_JSON="$1" JF_PATH="$2" python3 - <<'PY'
import os, json, sys
data = json.loads(os.environ["JF_JSON"])
cur = data
for part in os.environ["JF_PATH"].split("."):
    if part == "":
        continue
    if isinstance(cur, dict) and part in cur:
        cur = cur[part]
    else:
        print("")
        sys.exit(0)
if isinstance(cur, bool):
    print("true" if cur else "false")
elif cur is None:
    print("")
else:
    print(cur)
PY
}

# json_code_true <json> : exit 0 if .code == true
json_code_true() {
  JF_JSON="$1" python3 - <<'PY'
import os, json, sys
data = json.loads(os.environ["JF_JSON"])
sys.exit(0 if data.get("code") is True else 1)
PY
}

# ---------------------------------------------------------------------------
# auth'd curl helper -> echoes body to stdout, writes status code to CODE_FILE.
# api() runs inside command substitution (subshell), so HTTP_CODE is passed
# back via a file and re-read by the caller into HTTP_CODE.
# ---------------------------------------------------------------------------
HTTP_CODE=""
acct_body=""
profile_body=""
list_body=""
inst_body=""
start_body=""
api() {
  local method="$1" pathq="$2" body="${3:-}"
  local tmp; tmp="$(mktemp "${DATA_DIR}/resp-XXXXXX")"
  local code
  if [[ -n "${body}" ]]; then
    code="$(curl -sS -o "${tmp}" -w '%{http_code}' \
      -X "${method}" \
      -H "X-Auth-Token: ${TOKEN}" \
      -H "Content-Type: application/json" \
      --data "${body}" \
      "${BASE}${pathq}")"
  else
    code="$(curl -sS -o "${tmp}" -w '%{http_code}' \
      -X "${method}" \
      -H "X-Auth-Token: ${TOKEN}" \
      "${BASE}${pathq}")"
  fi
  printf '%s' "${code}" > "${CODE_FILE}"
  cat "${tmp}"
  rm -f "${tmp}"
}

# call_api <var> <method> <path> [body] : run api(), set named body var + HTTP_CODE
call_api() {
  local __outvar="$1" method="$2" pathq="$3" body="${4:-}"
  local __body
  __body="$(api "${method}" "${pathq}" "${body}")"
  HTTP_CODE="$(cat "${CODE_FILE}")"
  printf -v "${__outvar}" '%s' "${__body}"
}

# ---------------------------------------------------------------------------
# 1) Build the CLI binary
# ---------------------------------------------------------------------------
log "Building CLI binary ..."
( cd "${APP_DIR}" && go build -o "${BIN}" ./cli ) || fail "go build ./cli failed"
ok "built ${BIN}"

# ---------------------------------------------------------------------------
# 2) Seed an isolated data dir
#    - etc/default.yaml with RoomId: 0 (avoids Start roomId-mismatch guard);
#      WsServerUrl is supplied by go-zero struct defaults, DBPath/DBName explicit.
# ---------------------------------------------------------------------------
mkdir -p "${DATA_DIR}/etc/instances" "${DATA_DIR}/db" "${DATA_DIR}/logs" "${DATA_DIR}/token"
cat > "${DATA_DIR}/etc/default.yaml" <<'YAML'
# Minimal default config for E2E. RoomId:0 so the per-room Start guard
# (merged.RoomId != 0 && != roomId) does not trip. WsServerUrl falls back to
# the go-zero struct default.
RoomId: 0
DBPath: "./db"
DBName: "sqliteDataBase.db"
Log:
  Encoding: plain
YAML
ok "seeded data dir ${DATA_DIR}"

# ---------------------------------------------------------------------------
# 3) Start the control plane (dry-run worker mode, no auto-start)
# ---------------------------------------------------------------------------
log "Starting control plane on ${ADDR} ..."
(
  cd "${DATA_DIR}"
  BDR_WORKER_DRY_RUN=1 \
  exec "${BIN}" api serve \
    --serve-addr "${ADDR}" \
    --api-token "${TOKEN}" \
    --data-dir "${DATA_DIR}" \
    --auto-start=false \
    >"${DATA_DIR}/server.log" 2>&1
) &
SERVER_PID=$!

# wait for health
for _ in $(seq 1 50); do
  if curl -sS -o /dev/null "${BASE}/api/healthz" 2>/dev/null; then
    break
  fi
  if ! kill -0 "${SERVER_PID}" 2>/dev/null; then
    cat "${DATA_DIR}/server.log" >&2 || true
    fail "control plane exited during startup"
  fi
  sleep 0.2
done
curl -sS -o /dev/null "${BASE}/api/healthz" || { cat "${DATA_DIR}/server.log" >&2; fail "healthz never came up"; }
ok "control plane healthy"

# auth sanity: missing token must be rejected
unauth_code="$(curl -sS -o /dev/null -w '%{http_code}' "${BASE}/api/behavior/profiles")"
[[ "${unauth_code}" == "401" ]] || fail "expected 401 without token, got ${unauth_code}"
ok "auth gate enforced (401 without token)"

# ---------------------------------------------------------------------------
# 4) Create a bot account + fake its cookie files (Start requires them present)
# ---------------------------------------------------------------------------
log "Creating bot account ..."
call_api acct_body POST /api/bot-accounts '{"alias":"e2e-bot"}'
[[ "${HTTP_CODE}" == "200" ]] || fail "create bot account http ${HTTP_CODE}: ${acct_body}"
json_code_true "${acct_body}" || fail "create bot account code!=true: ${acct_body}"
BOT_ID="$(json_field "${acct_body}" "data.id")"
[[ -n "${BOT_ID}" ]] || fail "no bot account id: ${acct_body}"
ok "bot account id=${BOT_ID}"

mkdir -p "${DATA_DIR}/token/bot_accounts/${BOT_ID}"
printf 'fake-cookie-for-e2e\n' > "${DATA_DIR}/token/bot_accounts/${BOT_ID}/bili_token.txt"
printf '{"cookie":"fake"}\n'   > "${DATA_DIR}/token/bot_accounts/${BOT_ID}/bili_token.json"
ok "faked bot cookie files"

# ---------------------------------------------------------------------------
# S1) Create a behavior profile via the API
# ---------------------------------------------------------------------------
log "S1: creating behavior profile ..."
profile_payload="$(
  BP_NAME="E2E Profile $$" \
  BP_ROBOT="${SENTINEL_ROBOT}" \
  BP_ENTRY="${SENTINEL_ENTRY}" \
  BP_KKEY="${SENTINEL_KEYWORD_KEY}" \
  BP_KVAL="${SENTINEL_KEYWORD_VAL}" \
  BP_CRON="${SENTINEL_CRON}" \
  BP_WELCOME="${SENTINEL_WELCOME}" \
  python3 - <<'PY'
import os, json
print(json.dumps({
  "name": os.environ["BP_NAME"],
  "danmuLen": 40,
  "entryMsg": os.environ["BP_ENTRY"],
  "robotName": os.environ["BP_ROBOT"],
  "keywordReply": True,
  "keywordReplyList": { os.environ["BP_KKEY"]: os.environ["BP_KVAL"] },
  "interactWord": True,
  "welcomeDanmu": [os.environ["BP_WELCOME"]],
  "cronDanmu": True,
  "cronDanmuList": [ { "cron": "0 0 * * *", "random": False, "danmu": [os.environ["BP_CRON"]] } ],
}))
PY
)"
call_api profile_body POST /api/behavior/profiles "${profile_payload}"
[[ "${HTTP_CODE}" == "200" ]] || fail "S1 create profile http ${HTTP_CODE}: ${profile_body}"
json_code_true "${profile_body}" || fail "S1 profile code!=true: ${profile_body}"
PROFILE_ID="$(json_field "${profile_body}" "data.id")"
[[ -n "${PROFILE_ID}" && "${PROFILE_ID}" != "0" ]] || fail "S1 no profile id: ${profile_body}"
ok "S1 profile created id=${PROFILE_ID}"

# list must include it
call_api list_body GET /api/behavior/profiles
LB_JSON="${list_body}" LB_ID="${PROFILE_ID}" python3 - <<'PY' || fail "S1 profile not in list: ${list_body}"
import os, json, sys
data = json.loads(os.environ["LB_JSON"])
ids = [item.get("id") for item in (data.get("data") or [])]
sys.exit(0 if int(os.environ["LB_ID"]) in ids else 1)
PY
ok "S1 profile present in list endpoint"

# ---------------------------------------------------------------------------
# S2) Create instance bound to the profile -> index.json has behaviorProfileId
# ---------------------------------------------------------------------------
log "S2: creating instance bound to profile ..."
inst_payload="$(
  IP_ROOM="${ROOM_ID}" IP_BOT="${BOT_ID}" IP_PID="${PROFILE_ID}" python3 - <<'PY'
import os, json
print(json.dumps({
  "roomId": int(os.environ["IP_ROOM"]),
  "alias": "e2e-room",
  "enabled": False,
  "botAccountId": os.environ["IP_BOT"],
  "behaviorProfileId": int(os.environ["IP_PID"]),
}))
PY
)"
call_api inst_body POST /api/instances/index "${inst_payload}"
[[ "${HTTP_CODE}" == "200" ]] || fail "S2 create instance http ${HTTP_CODE}: ${inst_body}"
json_code_true "${inst_body}" || fail "S2 instance code!=true: ${inst_body}"

INDEX_JSON="${DATA_DIR}/etc/instances/index.json"
[[ -f "${INDEX_JSON}" ]] || fail "S2 index.json not written at ${INDEX_JSON}"
bound="$(
  IX_FILE="${INDEX_JSON}" IX_ROOM="${ROOM_ID}" python3 - <<'PY'
import os, json
with open(os.environ["IX_FILE"]) as f:
    data = json.load(f)
room = int(os.environ["IX_ROOM"])
for e in data.get("instances", []):
    if e.get("roomId") == room:
        print(e.get("behaviorProfileId", ""))
        break
PY
)"
[[ "${bound}" == "${PROFILE_ID}" ]] || fail "S2 index behaviorProfileId=${bound}, expected ${PROFILE_ID} (index: $(cat "${INDEX_JSON}"))"
ok "S2 index.json behaviorProfileId=${bound}"

# ---------------------------------------------------------------------------
# S3) Start the worker (dry-run) -> _runtime/<roomId>.yaml has behavior fields
# ---------------------------------------------------------------------------
log "S3: starting instance worker (dry-run) ..."
call_api start_body POST "/api/instances/${ROOM_ID}/start"
[[ "${HTTP_CODE}" == "200" ]] || fail "S3 start http ${HTTP_CODE}: ${start_body}"
json_code_true "${start_body}" || fail "S3 start code!=true: ${start_body}"

RUNTIME_YAML="${DATA_DIR}/etc/instances/_runtime/${ROOM_ID}.yaml"
for _ in $(seq 1 25); do
  [[ -f "${RUNTIME_YAML}" ]] && break
  sleep 0.2
done
[[ -f "${RUNTIME_YAML}" ]] || { cat "${DATA_DIR}/server.log" >&2; fail "S3 runtime yaml not generated at ${RUNTIME_YAML}"; }
ok "S3 runtime yaml generated"

# Assert behavior fields from the profile landed in the runtime config.
# yaml.v3 marshals config.Config field names lowercased, so grep -i on values.
assert_in_yaml() {
  local needle="$1" desc="$2"
  grep -qiF "${needle}" "${RUNTIME_YAML}" \
    || { echo "----- ${RUNTIME_YAML} -----" >&2; cat "${RUNTIME_YAML}" >&2; fail "S3 missing ${desc} (${needle})"; }
  ok "S3 runtime yaml contains ${desc}"
}
assert_in_yaml "${SENTINEL_ROBOT}"       "robotName"
assert_in_yaml "${SENTINEL_ENTRY}"       "entryMsg"
assert_in_yaml "${SENTINEL_KEYWORD_VAL}" "keywordReplyList value"
assert_in_yaml "${SENTINEL_CRON}"        "cronDanmuList entry"
assert_in_yaml "${SENTINEL_WELCOME}"     "welcomeDanmu entry"

# stop the worker (best-effort)
api POST "/api/instances/${ROOM_ID}/stop" >/dev/null 2>&1 || true

log "All scenarios S1-S3 verified."
