# 配置（Config）

BDR 提供“默认配置 + 实例配置”的编辑、校验、历史与回滚。

配置保存与运行态是两层状态：默认配置、房间配置、话术档案或 AI 人设修改后会持久化，但已启动的 worker 仍使用启动时合并出的配置。Web 会显示“待重启应用”，重启实例后生效。

主播或直播间额外授权 UID 的弹幕管理开关会先由 worker 请求控制面原子写回当前绑定的机器人话术档案，成功后再更新当前 worker；持久化失败时运行态回滚。多个直播间共用档案时，发出指令的房间立即生效，其他运行中的房间标记“待重启应用”。额外授权名单 `CommandAllowedUIDs` 仍属于房间配置，不属于话术档案。

当前多实例结构优先使用 `etc/default.yaml` 作为不带房间身份的通用基线，再叠加 `etc/instances/<roomId>.yaml`。`etc/bilidanmaku-api.yaml` 仅保留给旧版单进程入口和既有数据卷兼容。Docker 首次初始化会写入当前结构；已有数据文件不会被镜像升级覆盖。

AI 配置允许完全省略或显式设置 `AI.Enabled: false`。关闭 AI 时无需填写 `PrimaryProvider`，也不会默认启用青云客或 OpenAI。旧配置中的空 Provider、未知 Provider 名称及遗留 `RobotMode` 不应造成配置文件加载失败。

保留实例 `517861` 的 YAML 现在只保存房间身份、数据库、发送和日志设置。控制面首次启动时会幂等创建 `猴屁股话术（517861）` 与 `猴屁股 AI（517861）`：已有数据卷优先从旧房间配置导入，全新安装使用内置完整话术。话术档案会自动绑定；AI 人设模板会创建但在没有已启用 AI/显式旧 `RobotMode` 时不自动绑定，需先在控制台补齐 Provider、接口和令牌。已有非零绑定不会被迁移覆盖。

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
