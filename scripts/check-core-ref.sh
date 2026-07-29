#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
APP_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"
CONFIG="${APP_DIR}/.release-automation.yml"

fail() {
  printf '[core-ref] ERROR: %s\n' "$*" >&2
  exit 1
}

core_git() {
  env -u GIT_DIR -u GIT_WORK_TREE -u GIT_INDEX_FILE git -C "${CORE_PATH}" "$@"
}

[[ -f "${CONFIG}" ]] || fail "missing ${CONFIG}"

EXPECTED_REF="${BDR_CORE_REF:-$(awk '$1 == "ref:" { print $2; exit }' "${CONFIG}")}"
CORE_PATH="${BDR_CORE_DIR:-$(awk '$1 == "local_path:" { print $2; exit }' "${CONFIG}")}"

[[ "${EXPECTED_REF}" =~ ^[0-9a-f]{40}$ ]] || fail "core.ref must be a full 40-character commit SHA"

if [[ "${CORE_PATH}" != /* ]]; then
  CORE_PATH="${APP_DIR}/${CORE_PATH}"
fi

core_git rev-parse --git-dir >/dev/null 2>&1 || fail "Core repository not found at ${CORE_PATH}; clone it beside the App repository"

ACTUAL_REF="$(core_git rev-parse HEAD)"
[[ "${ACTUAL_REF}" == "${EXPECTED_REF}" ]] || fail "Core HEAD ${ACTUAL_REF} does not match pinned ref ${EXPECTED_REF}"

if [[ -n "$(core_git status --porcelain)" ]]; then
  fail "Core worktree is dirty; commit/stash Core changes or set BDR_CORE_DIR to a clean pinned checkout"
fi

printf '[core-ref] OK %s\n' "${EXPECTED_REF}"
