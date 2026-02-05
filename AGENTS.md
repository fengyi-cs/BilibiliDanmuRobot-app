# APP KNOWLEDGE BASE

## OVERVIEW
Go module `bili_danmaku`: Wails desktop GUI + headless CLI (control plane + per-room workers) with a Vue/Vite frontend.

This file stays high-level. See these for details:
- `BilibiliDanmuRobot-app/internal/AGENTS.md` (control plane HTTP + worker process manager)
- `BilibiliDanmuRobot-app/cli/AGENTS.md` (CLI commands and flags)
- `BilibiliDanmuRobot-app/frontend/AGENTS.md` (frontend + web console build)

## STRUCTURE
```
BilibiliDanmuRobot-app/
├── bilidanmaku.go      # GUI entrypoint (Wails)
├── app.go              # Wails binding API: config IO + update flow
├── program_wrapper.go  # Wails binding wrapper around internal runner
├── cli/                # CLI entrypoint (api serve / robot run)
├── internal/           # control plane HTTP + instance manager + startup/diag
├── frontend/           # Vue app (Vite) + web console + generated wailsjs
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
- Frontend builds:
  - `pnpm build` -> `frontend/dist` (GUI assets)
  - `pnpm build:web` -> `frontend/dist-web` (web console)

## ANTI-PATTERNS (THIS PROJECT)
- Do not commit build outputs: `frontend/dist`, `frontend/dist-web`, `frontend/wailsjs`, `logs/`, `token/`, `db/*`.
- pnpm only for frontend (`npx only-allow pnpm` in preinstall).
- Do not edit generated Wails bindings in `frontend/wailsjs/`.

## NOTES
- Update flow uses GitHub Releases; private repos require `GITHUB_TOKEN`.
