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

说明：大部分端点返回统一的 Envelope：

```json
{"code":true,"msg":"","data":{}}
```

- `GET /api/healthz`
- `GET /api/version`

### Monitor（Dashboard）

- `GET /api/monitor/overview`
- `GET /api/monitor/instances`

### Auth（Bilibili 扫码登录）

- `GET /api/auth/status`
- `GET /api/auth/qrcode`
- `GET /api/auth/qrcode/poll?key=<key>`
- `POST /api/auth/logout`

- `GET /api/instances`
- `/api/instances/index`：GET/POST/PUT/DELETE（DELETE 用 query `roomId`）

Index schema（POST/PUT body）：

```json
{"roomId":123456,"alias":"我的房间","enabled":true,"botAccountId":"","aiTemplateId":0,"behaviorProfileId":0}
```

说明：`aiTemplateId` 绑定 AI 人设模板，`behaviorProfileId` 绑定机器人话术档案（均为可选，`0` 表示不绑定）。详见 `docs/guide/06-behavior-profiles.md`。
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

### Behavior Profiles（机器人话术档案）

可复用的机器人行为档案（欢迎/关键词/礼物答谢/定时弹幕等）。一个实例可绑定一个话术档案（`behaviorProfileId`），运行时合并进 `etc/instances/_runtime/<roomId>.yaml`。

- `GET /api/behavior/profiles`：列出全部档案
- `POST /api/behavior/profiles`：创建档案（body 为档案字段，必填 `name`）
- `GET /api/behavior/profiles/{id}`：获取单个档案
- `PUT /api/behavior/profiles/{id}`：更新档案
- `DELETE /api/behavior/profiles/{id}`：删除档案（若仍被实例引用，返回 `409` 且 `data.roomIds` 列出引用方）

存储：SQLite（`db/sqliteDataBase.db`，表 `behavior_profiles`）。

### Alert（告警）

- `GET/POST /api/alert/rules`
- `PUT/DELETE /api/alert/rules/{id}`
- `GET /api/alert/alerts?limit=<n>`
- `POST /api/alert/alerts/{id}/ack`

### Logs（日志查看）

- `GET /api/logs`（列出 `.log` 文件）
- `GET /api/logs/{filename}?tail=<n>`（读取内容，`tail` 最大 1000）

### System（系统信息）

- `GET /api/system/info`
