# FRONTEND KNOWLEDGE BASE

## OVERVIEW
Vue 3 + Vite frontend based on pure-admin-thin; runs inside Wails.

## STRUCTURE
```
frontend/
├── src/                # app source
├── build/              # Vite build helpers
├── mock/               # mock API
└── wailsjs/            # generated bindings (do not edit)
```

## WHERE TO LOOK
| Task | Location | Notes |
|------|----------|-------|
| App entry | src/main.ts | createApp + mount |
| Routes | src/router | modules + guards |
| Stores | src/store | Pinia modules |
| API calls | src/api | http wrapper usage |
| HTTP wrapper | src/utils/http | axios wrapper |
| Layout | src/layout | shell and frame |

## CONVENTIONS
- pnpm only; scripts in package.json.
- ESLint/Prettier/Stylelint configs live at frontend root.
- Aliases: @ -> src, @build -> build (vite.config.ts).

## ANTI-PATTERNS (THIS PROJECT)
- Do not edit generated bindings in wailsjs.
- Do not commit dist output.
