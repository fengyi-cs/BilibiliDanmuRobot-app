# APP KNOWLEDGE BASE

## OVERVIEW
Wails desktop app with Vue frontend; exposes App and Program bindings, plus a CLI entrypoint.

## STRUCTURE
```
BilibiliDanmuRobot/
├── bilidanmaku.go      # GUI entrypoint
├── cli/                # CLI main
├── internal/           # runner + startup helpers
└── frontend/           # Vue app (Vite)
```

## WHERE TO LOOK
| Task | Location | Notes |
|------|----------|-------|
| Wails entry | bilidanmaku.go | Wails Run and Bind |
| App API | app.go | config IO + update flow |
| Program wrapper | program_wrapper.go | Wails binding wrapper |
| Runner internals | internal/runner/program.go | start/stop/restart |
| Startup helpers | internal/startup/startup.go | config/log/dir helpers |
| CLI main | cli/bilidanmaku.go | CLI run path |

## CONVENTIONS
- pnpm is required for frontend builds; enforced by frontend preinstall.
- Wails bindings are generated into frontend/wailsjs.
- App reads config from etc/bilidanmaku-api.yaml.

## ANTI-PATTERNS (THIS PROJECT)
- Do not commit frontend/dist or frontend/wailsjs.
- Avoid npm/yarn for frontend (pnpm only).

## NOTES
- Updates use GitHub Releases; private repo requires GITHUB_TOKEN.
