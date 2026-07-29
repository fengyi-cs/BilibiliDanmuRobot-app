#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
APP_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

fail() {
  printf '[bootstrap] ERROR: %s\n' "$*" >&2
  exit 1
}

if ! command -v mise >/dev/null 2>&1; then
  fail "mise is required. Install it with: curl https://mise.run | sh"
fi

cd "${APP_DIR}"

printf '[bootstrap] installing pinned runtimes and validation tools\n'
mise install

printf '[bootstrap] activating pnpm 8.15.9 through Corepack\n'
mise exec -- corepack enable
mise exec -- corepack prepare pnpm@8.15.9 --activate

printf '[bootstrap] installing frontend dependencies from the lockfile\n'
mise exec -- pnpm -C frontend-v2 install --frozen-lockfile --prefer-offline

printf '[bootstrap] enabling repository Git hooks\n'
git config --local core.hooksPath .githooks
git config --local commit.template .gitmessage

printf '[bootstrap] validating App/Core alignment\n'
mise exec -- ./scripts/check-core-ref.sh

printf '[bootstrap] ready; run: mise exec -- make check-fast\n'
