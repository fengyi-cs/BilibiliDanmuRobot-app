#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
APP_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
WORKFLOW=""
BRANCH=""
RUN_ID=""
TIMEOUT_MINUTES=30
LOG_DIR="${APP_DIR}/.tmp/gha"

usage() {
  cat <<'EOF'
Usage: ./scripts/monitor-actions.sh --workflow <CI|Release> [options]

Options:
  --branch <name>   Select the latest run for this branch/tag
  --run-id <id>     Watch a specific Actions run
  --timeout <min>   Watch timeout in minutes (default: 30)

The script is read-only. It never reruns jobs automatically.
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --workflow) WORKFLOW="${2:-}"; shift 2 ;;
    --branch) BRANCH="${2:-}"; shift 2 ;;
    --run-id) RUN_ID="${2:-}"; shift 2 ;;
    --timeout) TIMEOUT_MINUTES="${2:-}"; shift 2 ;;
    --help|-h) usage; exit 0 ;;
    *) printf '[actions] unknown option: %s\n' "$1" >&2; usage >&2; exit 2 ;;
  esac
done

[[ -n "${WORKFLOW}" || -n "${RUN_ID}" ]] || { printf '[actions] --workflow or --run-id is required\n' >&2; exit 2; }
[[ "${TIMEOUT_MINUTES}" =~ ^[1-9][0-9]*$ ]] || { printf '[actions] timeout must be a positive integer\n' >&2; exit 2; }

if command -v gh >/dev/null 2>&1; then
  GH_BIN="$(command -v gh)"
elif [[ -x "/mnt/c/Program Files/GitHub CLI/gh.exe" ]]; then
  GH_BIN="/mnt/c/Program Files/GitHub CLI/gh.exe"
else
  printf '[actions] GitHub CLI not found; install gh and authenticate with gh auth login\n' >&2
  exit 1
fi

cd "${APP_DIR}"
REMOTE_URL="$(git remote get-url origin)"
REPO="${REMOTE_URL#*github.com[:/]}"
REPO="${REPO%.git}"
[[ "${REPO}" == */* ]] || { printf '[actions] cannot derive GitHub repository from %s\n' "${REMOTE_URL}" >&2; exit 1; }

"${GH_BIN}" auth status >/dev/null
mkdir -p "${LOG_DIR}"

if [[ -z "${RUN_ID}" ]]; then
  args=(run list --repo "${REPO}" --workflow "${WORKFLOW}" --limit 1 --json databaseId --jq '.[0].databaseId')
  if [[ -n "${BRANCH}" ]]; then
    args+=(--branch "${BRANCH}")
  fi
  RUN_ID="$("${GH_BIN}" "${args[@]}")"
fi

[[ "${RUN_ID}" =~ ^[0-9]+$ ]] || { printf '[actions] no matching workflow run found\n' >&2; exit 1; }

printf '[actions] watching run %s (%s)\n' "${RUN_ID}" "https://github.com/${REPO}/actions/runs/${RUN_ID}"
set +e
timeout --foreground "${TIMEOUT_MINUTES}m" "${GH_BIN}" run watch "${RUN_ID}" --repo "${REPO}" --exit-status
code=$?
set -e
if [[ ${code} -eq 0 ]]; then
  printf '[actions] run %s succeeded\n' "${RUN_ID}"
  exit 0
fi

log="${LOG_DIR}/${RUN_ID}-failed.log"
"${GH_BIN}" run view "${RUN_ID}" --repo "${REPO}" --log-failed >"${log}" 2>&1 || true
printf '[actions] run %s failed or timed out; log: %s\n' "${RUN_ID}" "${log}" >&2
tail -n 100 "${log}" >&2 || true
exit "${code}"
