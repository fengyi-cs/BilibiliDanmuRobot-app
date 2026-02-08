# Web Console (frontend-v2)

`frontend-v2/` is the v1 Web Console (Vue 3 + Vite + TypeScript + Naive UI).

## Quick Start

```bash
npm install
npm run dev
```

Build (static assets):

```bash
npm run build
```

The output directory is `dist/`.

## How It Is Served

The control plane (`api serve`) serves the built static assets when `BDR_WEB_DIR` / `--web-dir` points to `frontend-v2/dist`.

## Auth Notes (Important)

- Web Console login page (`/login`) uses Bilibili QR-code login to generate cookie files under `<BDR_DATA_DIR>/token/`.
- If you enable `BDR_API_TOKEN`, the backend will require `Authorization: Bearer <token>` or `X-Auth-Token: <token>` on `/api/*`.
  Currently, `frontend-v2` does not automatically inject this header.
