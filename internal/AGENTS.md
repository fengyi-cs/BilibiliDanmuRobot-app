# INTERNAL KNOWLEDGE BASE

## OVERVIEW
Control plane HTTP server + worker process management.

## STRUCTURE
```
internal/
├── api/             # control plane HTTP routes (/api/*) + auth + static web
├── runner/          # instance manager (one worker per room) + single-process runner
├── startup/         # config/log/dir helpers + legacy config merge
├── diag/            # export diagnostics bundles (logs/config)
├── aitemplate/      # AI persona template SQLite store
├── behaviorprofile/ # reusable bot behavior profile SQLite store
├── botaccount/      # bot account store
└── alert/           # alert rule/event store
```

Config three-group model: room-specific config stays in the flat worker YAML (`config.Config`),
reusable bot behavior lives in `behaviorprofile/`, and AI persona config lives in `aitemplate/`.
An instance binds one of each (`aiTemplateId` + `behaviorProfileId`); the runner merges all three
into `etc/instances/_runtime/<roomId>.yaml` at start. See `docs/guide/06-behavior-profiles.md`.

Related AGENTS:
- `BilibiliDanmuRobot-app/internal/api/AGENTS.md`
- `BilibiliDanmuRobot-app/internal/runner/AGENTS.md`

## WHERE TO LOOK
| Task | Location | Notes |
|------|----------|-------|
| HTTP server + routes | `BilibiliDanmuRobot-app/internal/api/control.go` | `/api/*` + static web from `BDR_WEB_DIR` |
| Auth logic | `BilibiliDanmuRobot-app/internal/api/control.go` | `BDR_API_TOKEN`, `X-Auth-Token`, `Authorization: Bearer` |
| Spawn/stop workers | `BilibiliDanmuRobot-app/internal/runner/instance_manager.go` | re-execs current binary with `robot run` |
| Single-process runner | `BilibiliDanmuRobot-app/internal/runner/program.go` | start/stop/restart + login QR |
| Config loading | `BilibiliDanmuRobot-app/internal/startup/startup.go` | go-zero `conf.MustLoad(..., conf.UseEnv())` |
| Config path rules | `BilibiliDanmuRobot-app/internal/startup/config_merge.go` | legacy vs default config path |
| Diag export | `BilibiliDanmuRobot-app/internal/diag/export.go` | zip selected dirs/files |

## CONVENTIONS
- Data directory model: `BDR_DATA_DIR` is the working directory for control + workers; expected layout:
  - `etc/` (configs)
  - `etc/instances/index.json` (instance index)
  - `etc/instances/_runtime/<roomId>.yaml` (merged runtime config per room)
  - `token/`, `db/`, `logs/`
- Web console: `frontend-v2/` (Vue 3 + Vite). Point `BDR_WEB_DIR` to `frontend-v2/dist` (or `/app/web` in Docker images).
- Legacy web console output `frontend/dist-web` is deprecated.
- Worker process model: one worker process per room; control plane owns lifecycle.
- Dry-run: `BDR_WORKER_DRY_RUN=1` makes instance manager spawn workers with `--dry-run` (skip login checks).

## ANTI-PATTERNS (THIS MODULE)
- Do not run workers interactively: workers are designed to be non-interactive and should not prompt.
- Do not rely on missing tokens: in real usage workers require `token/bili_token.txt` + `token/bili_token.json`.
- Do not hardcode `BDR_API_TOKEN` in code; set it via env and keep it out of git.

## NOTES
- If `BDR_API_TOKEN` is empty, auth is effectively disabled; keep it set in real deployments.

  Note: `frontend-v2` currently does not automatically inject `BDR_API_TOKEN` into `/api/*` requests.
  If you enable `BDR_API_TOKEN` and still want to use the web console, inject headers via a reverse proxy or keep `:9876` restricted.
