# INTERNAL RUNNER KNOWLEDGE BASE

## OVERVIEW
Worker orchestration layer: one process per room, index persistence, runtime config materialization.

## STRUCTURE
```
internal/runner/
├── instance_manager.go   # room instance lifecycle + process supervision/backoff
├── index_store.go        # etc/instances/index.json persistence helpers
└── program.go            # single-process start/stop/restart wrapper
```

## WHERE TO LOOK
| Task | Location | Notes |
|------|----------|-------|
| Manager construction | `instance_manager.go` | resolves `BDR_DATA_DIR`, paths, retry policy |
| Runtime config write | `instance_manager.go` | writes merged files into `etc/instances/_runtime/` |
| Profile/template merge | `instance_manager.go` | `startWorker` injects bound AI template + behavior profile into `cfg` before writing runtime YAML |
| Process spawn/restart | `instance_manager.go` | re-exec binary with `robot run` |
| Dry-run behavior | `instance_manager.go` | env `BDR_WORKER_DRY_RUN=1` appends `--dry-run` |
| Index format & storage | `index_store.go` | room instance metadata in `index.json` |
| Single-process program mode | `program.go` | in-process lifecycle APIs |

## CONVENTIONS
- Runtime workdir is `BDR_DATA_DIR` when set; otherwise current working directory.
- Worker token expectation is strict in normal mode (bot-account cookie files under `token/bot_accounts/<id>/`).
- Runtime merged configs are ephemeral operational artifacts under `_runtime/`; source templates stay in `etc/instances/`.
- Supervision state machine and retry/backoff must stay deterministic.

## ANTI-PATTERNS
- Do not run worker flows interactively.
- Do not bypass bot-account token checks unless explicitly in dry-run mode.
- Do not write runtime files outside `etc/instances/_runtime/`.

## COMMANDS
```bash
go -C BilibiliDanmuRobot-app build ./internal/runner
go -C BilibiliDanmuRobot-app build ./...
```
