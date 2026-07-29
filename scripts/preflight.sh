#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
APP_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
MODE="full"
LOG_DIR="${APP_DIR}/.tmp/preflight"

usage() {
  cat <<'EOF'
Usage: ./scripts/preflight.sh [--fast|--full|--release]

  --fast     Formatting, repository hygiene, focused Go tests, frontend unit tests
  --full     Dependency integrity, vet, all tests/builds, control-plane process E2E
  --release  Full checks, Playwright E2E, and local Docker image build
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --fast) MODE="fast" ;;
    --full) MODE="full" ;;
    --release) MODE="release" ;;
    --help|-h) usage; exit 0 ;;
    *) printf '[preflight] unknown option: %s\n' "$1" >&2; usage >&2; exit 2 ;;
  esac
  shift
done

if [[ -z "${BDR_PREFLIGHT_TIMEOUT_ACTIVE:-}" ]]; then
  case "${MODE}" in
    fast) TIMEOUT_MINUTES=2 ;;
    full) TIMEOUT_MINUTES=5 ;;
    release) TIMEOUT_MINUTES=30 ;;
  esac
  exec timeout --foreground "${TIMEOUT_MINUTES}m" env BDR_PREFLIGHT_TIMEOUT_ACTIVE=1 "$0" "--${MODE}"
fi

if [[ -z "${BDR_MISE_ACTIVE:-}" ]] && { ! command -v go >/dev/null 2>&1 || ! command -v node >/dev/null 2>&1 || ! command -v pnpm >/dev/null 2>&1; }; then
  if command -v mise >/dev/null 2>&1; then
    exec env BDR_MISE_ACTIVE=1 mise exec -- "$0" "--${MODE}"
  fi
  printf '[preflight] ERROR: native Go, Node.js, or pnpm is missing; run ./scripts/bootstrap-dev.sh\n' >&2
  exit 1
fi

mkdir -p "${LOG_DIR}"
cd "${APP_DIR}"

run() {
  local label="$1"
  shift
  local slug="${label//[^a-zA-Z0-9]/-}"
  local log="${LOG_DIR}/${slug}.log"
  local started elapsed
  started="$(date +%s)"
  printf '[preflight] %-34s' "${label}"
  if "$@" >"${log}" 2>&1; then
    elapsed=$(( $(date +%s) - started ))
    printf 'OK (%ss)\n' "${elapsed}"
  else
    local code=$?
    printf 'FAILED\n' >&2
    printf '[preflight] log: %s\n' "${log}" >&2
    tail -n 100 "${log}" >&2 || true
    exit "${code}"
  fi
}

check_repository() {
  git diff --check
  [[ ! -e NUL ]] || { printf 'reserved Windows artifact NUL exists\n' >&2; return 1; }
  local status
  status="$(git status --short)"
  if [[ -n "${status}" ]]; then
    printf 'worktree has changes (allowed during preflight):\n%s\n' "${status}"
  fi
}

check_versions() {
  local expected_go expected_node expected_pnpm
  expected_go="$(<.go-version)"
  expected_node="$(<.node-version)"
  expected_pnpm="$(sed -n 's/.*"packageManager": "pnpm@\([^"]*\)".*/\1/p' frontend-v2/package.json)"
  [[ "$(go env GOOS)" != "windows" ]] || { printf 'Windows Go cannot validate a WSL checkout; install native Linux Go\n' >&2; return 1; }
  [[ "$(go version)" == *"go${expected_go}"* ]] || { printf 'expected Go %s, got %s\n' "${expected_go}" "$(go version)" >&2; return 1; }
  [[ "$(node --version)" == "v${expected_node}" ]] || { printf 'expected Node %s, got %s\n' "${expected_node}" "$(node --version)" >&2; return 1; }
  [[ "$(pnpm --version)" == "${expected_pnpm}" ]] || { printf 'expected pnpm %s, got %s\n' "${expected_pnpm}" "$(pnpm --version)" >&2; return 1; }
}

check_gofmt() {
  local files=() dirty
  mapfile -d '' files < <(git ls-files -co --exclude-standard -z -- '*.go')
  [[ ${#files[@]} -gt 0 ]] || return 0
  dirty="$(gofmt -l "${files[@]}")"
  [[ -z "${dirty}" ]] || { printf 'gofmt required:\n%s\n' "${dirty}" >&2; return 1; }
}

check_secrets() {
  local pattern='(ghp_[A-Za-z0-9]{36}|github_pat_[A-Za-z0-9_]{50,}|AKIA[0-9A-Z]{16}|-----BEGIN (RSA |EC |OPENSSH )?PRIVATE KEY-----)'
  local matches="" file
  while IFS= read -r -d '' file; do
    case "${file}" in
      go.sum|frontend-v2/pnpm-lock.yaml) continue ;;
    esac
    if grep -IqE "${pattern}" "${file}" 2>/dev/null; then
      matches+="${file}"$'\n'
    fi
  done < <(git ls-files -co --exclude-standard -z)
  [[ -z "${matches}" ]] || { printf 'possible secret material in repository files:\n%s\n' "${matches}" >&2; return 1; }
}

check_release_git_state() {
  [[ "$(git branch --show-current)" == "master" ]] || { printf 'release checks must run from master\n' >&2; return 1; }
  [[ -z "$(git status --porcelain)" ]] || { printf 'release checks require a clean worktree\n' >&2; return 1; }
  git fetch --quiet origin master
  [[ "$(git rev-parse HEAD)" == "$(git rev-parse origin/master)" ]] || { printf 'local master must exactly match origin/master\n' >&2; return 1; }
}

go_tidy_diff() {
  go mod tidy -diff
}

frontend_install() {
  pnpm -C frontend-v2 install --frozen-lockfile --prefer-offline
}

cli_build() {
  go build -trimpath -o "${LOG_DIR}/BilibiliDanmuRobot" ./cli
}

docker_build() {
  local parent dockerfile docker_bin
  parent="$(cd "${APP_DIR}/.." && pwd)"
  dockerfile="${APP_DIR}/Dockerfile"
  if command -v docker >/dev/null 2>&1; then
    docker_bin="$(command -v docker)"
  elif [[ -x "/mnt/c/Program Files/Docker/Docker/resources/bin/docker.exe" ]]; then
    docker_bin="/mnt/c/Program Files/Docker/Docker/resources/bin/docker.exe"
    parent="$(wslpath -w "${parent}")"
    dockerfile="$(wslpath -w "${dockerfile}")"
  else
    printf 'Docker CLI is required for --release\n' >&2
    return 1
  fi
  "${docker_bin}" info >/dev/null
  "${docker_bin}" build --file "${dockerfile}" --tag bdr-preflight:local "${parent}"
}

run "repository hygiene" check_repository
run "pinned tool versions" check_versions
run "App/Core revision alignment" ./scripts/check-core-ref.sh
run "Go formatting" check_gofmt
run "high-confidence secret scan" check_secrets

if [[ "${MODE}" == "release" ]]; then
  run "clean synchronized master" check_release_git_state
fi

if [[ "${MODE}" == "fast" ]]; then
  run "focused Go tests" go test ./internal/...
  run "frontend unit tests" pnpm -C frontend-v2 test:unit
  printf '[preflight] READY mode=fast logs=%s\n' "${LOG_DIR}"
  exit 0
fi

run "Go module verification" go mod verify
run "Go module tidy diff" go_tidy_diff
run "frontend frozen install" frontend_install
run "shell script lint" shellcheck scripts/*.sh .githooks/*
run "GitHub Actions lint" actionlint .github/workflows/*.yml
run "Go vet" go vet ./...
run "Go tests" go test ./...
run "CLI build" cli_build
run "frontend unit tests" pnpm -C frontend-v2 test:unit
run "frontend typecheck" pnpm -C frontend-v2 typecheck
run "frontend production build" pnpm -C frontend-v2 build
run "control-plane process E2E" ./scripts/test-behavior-profile-e2e.sh

if [[ "${MODE}" == "release" ]]; then
  run "Playwright browser E2E" pnpm -C frontend-v2 test:e2e
  run "Docker image build" docker_build
fi

printf '[preflight] READY mode=%s logs=%s\n' "${MODE}" "${LOG_DIR}"
