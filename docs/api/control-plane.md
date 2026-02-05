# 控制面 API（Control Plane）

控制面 API 默认挂载在 `/api/*`。

## 鉴权

当设置了 `BDR_API_TOKEN`（或 `--api-token`）后，大部分端点需要 token。

支持 Header：

- `Authorization: Bearer <token>`
- `X-Auth-Token: <token>`

注：`/api/healthz` 与 `/api/version` 可用于健康检查（允许无 token）。

示例：

```bash
curl -H "Authorization: Bearer <token>" http://127.0.0.1:9876/api/instances
```

## 端点

- `GET /api/healthz`
- `GET /api/version`

- `GET /api/instances`
- `/api/instances/index`：GET/POST/PUT/DELETE（DELETE 用 query `roomId`）

Index schema（POST/PUT body）：

```json
{"roomId":123456,"alias":"我的房间","enabled":true}
```
- `POST /api/instances/start-all`
- `POST /api/instances/stop-all`
- `GET /api/instances/{roomId}`
- `POST /api/instances/{roomId}/start|stop|restart`
- `GET/PUT /api/instances/{roomId}/config`
- `POST /api/instances/{roomId}/validate`
- `GET /api/instances/{roomId}/history`
- `POST /api/instances/{roomId}/rollback`

- `GET/PUT /api/config/default`
- `POST /api/config/default/validate`
- `GET /api/config/default/history`
- `POST /api/config/default/rollback`

- `GET /api/diag/export`
