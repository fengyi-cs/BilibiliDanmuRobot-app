# FRONTEND-V2 SOURCE KNOWLEDGE BASE

## OVERVIEW
`src/` is the active web-console source tree (routing, state, API clients, page views, shared config editors).

## STRUCTURE
```
frontend-v2/src/
├── api/                # typed API wrappers + envelope types
├── views/              # page-level views (dashboard/instances/configs/alerts/logs/system/login)
├── stores/             # pinia state (auth/instances/botAccounts/aiTemplates/behaviorProfiles)
├── router/             # routes + auth guard
├── components/config/  # reusable config-editing widgets
├── layouts/            # shell layout
├── composables/        # shared composition utilities
├── utils/              # formatting/helpers
├── main.ts             # app bootstrap
└── App.vue             # root component
```

## WHERE TO LOOK
| Task | Location | Notes |
|------|----------|-------|
| App bootstrap | `main.ts` | app/plugin mount path |
| Routing + guard | `router/index.ts` | login gating and route setup |
| Auth/session state | `stores/auth.ts` | login status and auth-bound UI behavior |
| Instance management UI | `views/Instances.vue`, `views/InstanceDetail.vue` | instance lifecycle/inspect screens; `InstanceDetail` is reference-assembly (binds AI template + behavior profile, edits room-only config) |
| Behavior profiles UI | `views/BehaviorProfiles.vue` | CRUD for reusable bot behavior archives (`/behavior-profiles`) |
| AI templates UI | `views/AITemplates.vue` | CRUD for reusable AI persona templates |
| Config editors | `components/config/*` | reusable editors used by config pages |
| Backend API bindings | `api/*.ts`, `api/types.ts` | `/api/*` wrappers with envelope typing |

## CONVENTIONS
- API response envelope is `Envelope<T>` (`{ code, msg, data }`) and should stay consistent across clients.
- Keep backend calls inside `src/api/*`; pages/stores should consume wrappers, not ad-hoc endpoints.
- Login page handles Bilibili QR login; do not confuse it with backend `BDR_API_TOKEN` transport.
- New pages should map cleanly to existing route/store/api layering.

## ANTI-PATTERNS
- Do not add new feature work under deprecated `BilibiliDanmuRobot-app/frontend/`.
- Do not hardcode secrets/tokens in source or mock payloads.
- Do not bypass shared API typing by sprinkling raw `any` payload access.

## COMMANDS
```bash
pnpm -C BilibiliDanmuRobot-app/frontend-v2 dev
pnpm -C BilibiliDanmuRobot-app/frontend-v2 build
```
