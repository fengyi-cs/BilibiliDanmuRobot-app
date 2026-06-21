# INTERNAL API KNOWLEDGE BASE

## OVERVIEW
Control-plane HTTP surface: `/api/*` routes, auth checks, and optional static web serving.

## STRUCTURE
```
internal/api/
├── control.go       # route registration, server lifecycle, static web wiring
├── auth.go          # QR login + auth/session related handlers
├── monitor.go       # overview + per-instance monitor endpoints
├── alert.go         # alert rule and alert list endpoints
├── log.go           # log listing/content endpoints
├── botaccount.go    # bot account CRUD/bind operations
├── behavior_profile.go # behavior profile CRUD (/api/behavior/profiles)
├── system.go        # host/system runtime info
├── session.go       # session helpers
└── control_test.go  # HTTP endpoint tests
```

## WHERE TO LOOK
| Task | Location | Notes |
|------|----------|-------|
| Route registry | `control.go` | Single place for `/api/*` endpoint mapping |
| API auth gate | `control.go` | `BDR_API_TOKEN`, header checks, method checks |
| Login + QR flow | `auth.go` | qrcode issue/poll and token-file lifecycle |
| Instance monitor API | `monitor.go` | overview + instance-level monitor payloads |
| Behavior profile CRUD | `behavior_profile.go` | `/api/behavior/profiles` reusable behavior archives; DELETE returns 409 if referenced |
| Alerts/logs/system | `alert.go`, `log.go`, `system.go` | operational observability surface |
| Endpoint behavior tests | `control_test.go` | route-level regression coverage |

## CONVENTIONS
- Keep route namespace under `/api/` and register in `control.go` only.
- Env contract is stable: `BDR_API_ADDR`, `BDR_API_TOKEN`, `BDR_WEB_DIR`, `BDR_DATA_DIR`.
- Static web serving is optional; API paths must stay isolated from static file routing.
- Prefer module handlers (`auth.go`, `monitor.go`, `alert.go`, ...) over growing `control.go` logic.

## ANTI-PATTERNS
- Do not bypass token checks for non-health endpoints.
- Do not move business logic from `internal/runner` or Core into API handlers.
- Do not hardcode deployment tokens or machine-specific paths.

## COMMANDS
```bash
go -C BilibiliDanmuRobot-app test ./internal/api
go -C BilibiliDanmuRobot-app build ./internal/api
```
