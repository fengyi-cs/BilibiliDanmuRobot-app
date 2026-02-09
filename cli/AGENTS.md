# CLI KNOWLEDGE BASE

## OVERVIEW
Single binary with multiple command modes:
- `api serve`: control plane (HTTP API + optional web console)
- `robot run`: per-room worker process

This module is designed to be non-interactive in worker mode.

## WHERE TO LOOK
| Task | Location | Notes |
|------|----------|-------|
| CLI main | `BilibiliDanmuRobot-app/cli/bilidanmaku.go` | command parsing + help text |
| Control HTTP | `BilibiliDanmuRobot-app/internal/api/control.go` | `/api/*` routes |
| Worker spawn logic | `BilibiliDanmuRobot-app/internal/runner/instance_manager.go` | re-exec `robot run` |

## COMMAND SHAPES
The CLI is intentionally simple: first arg selects a mode.

 ```bash
 # Control plane
 ./BilibiliDanmuRobot api serve \
   --data-dir /srv/bdr \
   --serve-addr 0.0.0.0:9876 \
   --web-dir /path/to/frontend-v2/dist \
   --api-token your-token \
   --auto-start=true

# Worker (one per room)
./BilibiliDanmuRobot robot run \
  --data-dir /srv/bdr \
  --config etc/instances/_runtime/<roomId>.yaml
```

## FLAGS & ENV
- Config file flag: `-f` defaults to `etc/bilidanmaku-api.yaml`.
- Control plane env/flags (either works):
  - `BDR_API_ADDR` / `--serve-addr`
  - `BDR_WEB_DIR` / `--web-dir`
  - `BDR_DATA_DIR` / `--data-dir`
  - `BDR_API_TOKEN` / `--api-token`
- Worker dry-run:
  - Env: `BDR_WORKER_DRY_RUN=1` (used by instance manager)
  - Flag: `--dry-run` (worker skips login checks)

## ANTI-PATTERNS (THIS MODULE)
- Do not make worker mode interactive: it should never prompt.
- Do not run workers without tokens in real usage: requires `token/bili_token.txt` + `token/bili_token.json` unless dry-run.
- Do not commit `--api-token` values or `BDR_API_TOKEN` examples with real tokens.
