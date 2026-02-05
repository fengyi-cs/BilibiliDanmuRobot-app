# 配置（Config）

BDR 提供“默认配置 + 实例配置”的编辑、校验、历史与回滚。

## 实例配置端点

- `GET /api/instances/{roomId}/config`
- `PUT /api/instances/{roomId}/config`
- `POST /api/instances/{roomId}/validate`
- `GET /api/instances/{roomId}/history`
- `POST /api/instances/{roomId}/rollback`（body `{name}`）

## 默认配置端点

- `GET/PUT /api/config/default`
- `POST /api/config/default/validate`
- `GET /api/config/default/history`
- `POST /api/config/default/rollback`

## 礼物感谢文案模板（可配置）

字段：

- `ThanksGiftTemplate`
- `ThanksGiftAtTemplate`
- `ThanksGiftBossTemplate`

变量：

- `{{.Username}}`
- `{{.GiftSummary}}`
- `{{.TotalCost}}`

示例：

```text
ThanksGiftTemplate: "感谢{{.Username}}的{{.GiftSummary}}"
ThanksGiftAtTemplate: "感谢{{.GiftSummary}}"
ThanksGiftBossTemplate: "{{.Username}}老板大气大气"
```
