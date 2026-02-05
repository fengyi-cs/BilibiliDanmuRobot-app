# FRONTEND KNOWLEDGE BASE

## OVERVIEW
Vue 3 + Vite frontend based on pure-admin-thin; runs inside Wails and can also be built as a standalone web console.

## STRUCTURE
```
frontend/
├── src/                # app source
├── build/              # Vite build helpers
├── mock/               # mock API
├── dist/               # GUI assets output (do not commit)
├── dist-web/           # web console output (do not commit)
└── wailsjs/            # generated Wails bindings (do not edit)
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
| Wails bindings usage | src/views/* | `import ... from ../../../wailsjs/go/main/App|Program` |

## CONVENTIONS
- pnpm only; scripts in `package.json` (enforced by `npx only-allow pnpm`).
- ESLint/Prettier/Stylelint configs live at frontend root.
- TypeScript config is intentionally non-strict (`strict: false`).
- Aliases: `@ -> src`, `@build -> build` (`vite.config.ts`).
- Web console build toggled by `VITE_WEB_MODE=true`:
  - `pnpm build` -> `dist/`
  - `pnpm build:web` -> `dist-web/`

## ANTI-PATTERNS (THIS PROJECT)
- Do not edit generated bindings in `wailsjs/`.
- Do not commit build outputs: `dist/` and `dist-web/`.
