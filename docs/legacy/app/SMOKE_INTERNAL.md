# Internal Smoke (No Bilibili)

> NOTE: This doc is archived and may be outdated. Use `docs/ops/smoke.md` and `./smoke.sh`.

This smoke checklist validates **our control plane + worker process management**.
It does NOT require connecting to Bilibili, and it does NOT validate business features.

## Goal

- `api serve` can start/stop/restart room workers reliably.
- Multi-instance runs as "one worker process per room".
- Data directory layout is consistent.

## Prerequisites

- Build binaries (from repo root):

```bash
go -C BilibiliDanmuRobot-app/cli build -o ./BilibiliDanmuRobot .
go -C BilibiliDanmuRobot-Core build ./...
```

## Data Directory Layout

We use `BDR_DATA_DIR` as the working directory for control + workers.

- `etc/`
- `etc/instances/`
- `token/` (not required in dry-run)
- `db/`
- `logs/`

## Smoke Steps (Dry Run)

1) Start control plane with dry-run workers:

```bash
export BDR_API_ADDR=127.0.0.1:9876
export BDR_API_TOKEN=dev-token
export BDR_WEB_DIR=/path/to/frontend/dist-web
export BDR_DATA_DIR=/srv/bdr
export BDR_WORKER_DRY_RUN=1

./BilibiliDanmuRobot api serve --data-dir /srv/bdr
```

2) Add a room entry (index) and start it:

```bash
curl -sS -H "X-Auth-Token: dev-token" -H "Content-Type: application/json" \
  -X POST http://127.0.0.1:9876/api/instances/index \
  -d '{"roomId":123,"alias":"smoke","enabled":true}'

curl -sS -H "X-Auth-Token: dev-token" -X POST \
  http://127.0.0.1:9876/api/instances/123/start
```

3) Check status includes a PID and `running` state:

```bash
curl -sS -H "X-Auth-Token: dev-token" \
  http://127.0.0.1:9876/api/instances/123
```

Expected:

- `state` is `running`
- `pid` is non-zero

4) Restart and stop:

```bash
curl -sS -H "X-Auth-Token: dev-token" -X POST \
  http://127.0.0.1:9876/api/instances/123/restart

curl -sS -H "X-Auth-Token: dev-token" -X POST \
  http://127.0.0.1:9876/api/instances/123/stop
```

Expected:

- Worker exits cleanly.
- Instance state transitions to `stopping` then `stopped` (may require a refresh).

## Notes

- `BDR_WORKER_DRY_RUN=1` is for smoke only. It makes workers skip login checks.
- For real usage, remove `BDR_WORKER_DRY_RUN` and ensure `token/` contains valid login files.
