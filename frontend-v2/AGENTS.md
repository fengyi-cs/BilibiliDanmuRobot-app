# FRONTEND-V2 KNOWLEDGE BASE

## OVERVIEW
Web console (Vue 3 + Vite + TypeScript + Naive UI).

It is served by the control plane (`api serve`) as static files when `BDR_WEB_DIR` / `--web-dir`
points to `frontend-v2/dist`.

Source-level conventions live in `BilibiliDanmuRobot-app/frontend-v2/src/AGENTS.md`.

## STRUCTURE
```
frontend-v2/
├── src/
│   ├── api/            # HTTP clients (axios) -> /api/*
│   ├── views/          # Dashboard/Instances/Configs/Alerts/Logs/System/Login
│   ├── router/         # routes + auth guard
│   ├── stores/         # pinia stores (auth, instances)
│   └── components/     # shared UI components
├── e2e/                # Playwright smoke tests
├── public/             # static assets
├── dist/               # build output (do not commit)
└── playwright.config.ts
```

## WHERE TO LOOK
| Task | Location | Notes |
|------|----------|-------|
| Source architecture | `BilibiliDanmuRobot-app/frontend-v2/src/AGENTS.md` | API/store/router/view boundaries |
| Routes + guard | `src/router/index.ts` | redirects to `/login` when not logged in |
| Login (QR) | `src/views/Login.vue` | calls `/api/auth/qrcode` + poll |
| Dashboard | `src/views/Dashboard.vue` | uses `/api/monitor/*` |
| Instances | `src/views/Instances.vue` | uses `/api/instances/*` |
| Configs | `src/views/Configs.vue` | uses `/api/config/*` + `/api/instances/*` |
| Alerts/Logs/System | `src/views/*` | v1.6 pages |
| API clients | `src/api/*.ts` | all responses use `Envelope<T>` |

## CONVENTIONS
- Response envelope: `{ code: boolean, msg?: string, data?: T }`.
- Bilibili login vs API token:
  - `/login` is Bilibili QR-code login and writes cookie files under `<BDR_DATA_DIR>/token/`.
  - `BDR_API_TOKEN` protects `/api/*` on the backend, but `frontend-v2` does NOT automatically
    inject `X-Auth-Token` / `Authorization` headers.
- Node.js requirement: Vite requires modern Node.js (>= 20.19 or >= 22.12).

## COMMANDS
```bash
# Dev
corepack enable
pnpm install
pnpm dev

# Build
pnpm build   # -> dist/

# Unit/type/build checks (from workspace root)
pnpm -C frontend-v2 check

# Browser E2E (from workspace root)
pnpm -C frontend-v2 test:e2e
```

## ANTI-PATTERNS
- Do not commit build outputs: `dist/`, `test-results/`.
- Do not bake real tokens into the frontend.
