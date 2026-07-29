# APP KNOWLEDGE BASE

## OVERVIEW
Go module `bili_danmaku`: Wails desktop GUI + headless CLI (control plane + per-room workers) with a Vue/Vite web console.

Web console (recommended): `frontend-v2/`.
Legacy frontend (`frontend/`) is deprecated and will be archived/removed.

This file stays high-level. See these for details:
- `BilibiliDanmuRobot-app/internal/AGENTS.md` (control plane HTTP + worker process manager)
- `BilibiliDanmuRobot-app/internal/api/AGENTS.md` (route registry, auth, static web)
- `BilibiliDanmuRobot-app/internal/runner/AGENTS.md` (instance lifecycle + runtime configs)
- `BilibiliDanmuRobot-app/cli/AGENTS.md` (CLI commands and flags)
- `BilibiliDanmuRobot-app/frontend-v2/AGENTS.md` (web console architecture + commands)
- `BilibiliDanmuRobot-app/frontend-v2/src/AGENTS.md` (source-level frontend architecture)
- `BilibiliDanmuRobot-app/frontend-v2/README.md` (web console quick start)
- `BilibiliDanmuRobot-app/frontend/AGENTS.md` (legacy frontend; deprecated)

## STRUCTURE
```
BilibiliDanmuRobot-app/
├── bilidanmaku.go      # GUI entrypoint (Wails)
├── app.go              # Wails binding API: config IO + update flow
├── program_wrapper.go  # Wails binding wrapper around internal runner
├── cli/                # CLI entrypoint (api serve / robot run)
├── internal/           # control plane HTTP + instance manager + startup/diag
├── frontend-v2/        # Web console (Vue 3 + Vite + Naive UI)
├── frontend/           # Legacy frontend (deprecated)
├── etc/                # default configs + instance templates
├── Dockerfile          # image builds CLI + web console
└── wails.json          # Wails v2 build hooks
```

## WHERE TO LOOK
| Task | Location | Notes |
|------|----------|-------|
| Wails GUI entry | `BilibiliDanmuRobot-app/bilidanmaku.go` | `wails.Run` + asset server |
| Wails API surface | `BilibiliDanmuRobot-app/app.go` | Read/Write config, update, token IO |
| Program binding wrapper | `BilibiliDanmuRobot-app/program_wrapper.go` | Exposes Start/Stop/Restart/Monitor |
| CLI entrypoint | `BilibiliDanmuRobot-app/cli/bilidanmaku.go` | `api serve` + `robot run` + utilities |
| Control plane HTTP | `BilibiliDanmuRobot-app/internal/api/control.go` | `/api/*` routes + auth + static web |
| Instance manager | `BilibiliDanmuRobot-app/internal/runner/instance_manager.go` | spawns one worker per room |
| Runner (single process) | `BilibiliDanmuRobot-app/internal/runner/program.go` | start/stop/restart, login QR |

## CONVENTIONS
- Default/legacy config path is `etc/bilidanmaku-api.yaml` (GUI embeds a copy on first run).
- Control plane + workers assume `BDR_DATA_DIR` as working directory and expect `etc/`, `token/`, `db/`, `logs/`.
- Web console build:
  - `pnpm -C frontend-v2 build` -> `frontend-v2/dist`
  - Requires modern Node.js (Vite): >= 20.19 or >= 22.12

## DEVELOPMENT AND DELIVERY WORKFLOW
- Use native WSL/Linux tools for a WSL checkout. Run `./scripts/bootstrap-dev.sh` once; tool versions are pinned in `mise.toml`.
- Before editing, inspect `git status` and preserve changes that are not part of the current task.
- Validation is progressive and executable:
  - `make check-fast` before a small commit/push.
  - `make check` before a PR is opened or updated.
  - `make release-check` before a release tag.
- Do not repeatedly rerun the whole suite after a failure. Read the named log under `.tmp/preflight/`, fix the root cause, then rerun the narrow failing command before the full gate.
- App tests use the sibling Core checkout. `scripts/check-core-ref.sh` must pass: Core must be clean and at the SHA pinned in `.release-automation.yml`.
- Branch names use `feat/*`, `fix/*`, `refactor/*`, `docs/*`, or `chore/*`; agent branches may use `codex/*`.
- Commit and PR titles use `<type>(<scope>): <specific outcome>` with a 72-character maximum. Prefer `feat`, `fix`, `refactor`, `perf`, `test`, `docs`, `build`, `ci`, `chore`, or `revert`.
- Keep one outcome per commit/PR. Avoid vague messages such as `improve configuration`, `update files`, `fix bugs`, or task-number-only descriptions.
- Do not create commits, push branches, merge PRs, or create tags unless the user explicitly requests that Git action.
- Never push directly to `master`, force-push protected branches, or move an existing release tag.
- See `CONTRIBUTING.md` for the complete branch, PR, validation, and release policy.
- For releases, follow `docs/ops/release.md`; do not improvise tag creation or retry deterministic failures.
- Monitor Actions with `make monitor-ci` or `make monitor-release`; inspect `.tmp/gha/` on failure and never retry without evidence of a transient failure.

## ANTI-PATTERNS (THIS PROJECT)
- Do not commit build outputs: `frontend-v2/dist`, `frontend/wailsjs`, `logs/`, `token/`, `db/*`.
- Do not edit generated Wails bindings in `frontend/wailsjs/`.

## NOTES
- Update flow uses GitHub Releases; private repos require `GITHUB_TOKEN`.
