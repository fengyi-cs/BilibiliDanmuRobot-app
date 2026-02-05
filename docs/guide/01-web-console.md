# Web 控制台（以配置综合管理为中心）

Web 控制台是 BDR v1 的主要使用入口：

- 管理实例（新增/启用/启动/停止/重启）
- 管理配置（默认配置 + 实例覆盖）
- 校验、历史与回滚

## 访问方式

### Docker 场景

Docker 镜像内置 Web 控制台，端口映射后即可访问：

- `http://<服务器IP>:9876/`

### 裸机场景（自己构建 dist-web）

Web 控制台来自 `BilibiliDanmuRobot-app/frontend/`：

```bash
pnpm -C BilibiliDanmuRobot-app/frontend install
pnpm -C BilibiliDanmuRobot-app/frontend build:web
```

构建产物：`BilibiliDanmuRobot-app/frontend/dist-web`。

启动控制面时指定：

```bash
./BilibiliDanmuRobot api serve --web-dir BilibiliDanmuRobot-app/frontend/dist-web
```

注意：不要提交 `frontend/dist`、`frontend/dist-web`（构建产物）。

## 登录与鉴权（BDR_API_TOKEN）

控制面服务端通常会设置 `BDR_API_TOKEN`（或启动参数 `--api-token`）。

Web 控制台首次打开会提示输入这个 token。

实现细节（方便排查问题）：

- Web 控制台把 token 存在浏览器本地（localStorage，key：`bdrApiToken`）
- 调用控制面 API 时会携带 Header：`X-Auth-Token: <token>`

如果你输错 token，典型表现是页面操作失败或接口返回 401。

## 页面导航（路由）

Web 控制台当前与“实例/配置”相关的核心页面：

- 实例列表：`/instances/list`
- 实例详情：`/instances/<roomId>`
- 默认配置：`/instances/default`

## 推荐工作流：先默认配置，再实例

### 1）先配置默认配置（Default Config）

默认配置建议先定好，再创建/启用实例。

步骤：

1. 打开默认配置页面：`/instances/default`
2. 修改配置后，先点“校验（Validate）”确保服务端通过
3. 再点“保存（Save）”落盘
4. 如配置出问题：在“历史（History）”里选择版本回滚

### 2）新增并启用实例（Instance Index）

在实例列表里维护 index（有哪些房间、别名、是否启用）。

建议流程：

1. 进入实例列表：`/instances/list`
2. 新增房间：填写 `roomId`（房间号）、`alias`（别名）、`enabled`
3. 对 enabled 的实例执行 `start`，观察状态是否进入 Running/Starting

### 3）给单个实例做配置覆盖（Instance Config Override）

当某个房间需要不同配置（比如欢迎/关键词/礼物感谢节奏不同）：

1. 进入实例详情：`/instances/<roomId>`
2. 修改实例配置
3. 先 Validate，再 Save
4. 必要时从 History 里回滚

## 常见功能点（v1）

### 主播弹幕命令（运行时开关）

主播可以用弹幕发命令切换开关（仅主播 UID 生效；不持久化，重启后恢复配置文件值）：

- `关闭欢迎弹幕` / `开启欢迎弹幕`
- `关闭礼物感谢` / `开启礼物感谢`
- `关闭关键词回复` / `开启关键词回复`

### 礼物感谢文案模板（可配置）

对应配置字段：

- `ThanksGiftTemplate`
- `ThanksGiftAtTemplate`
- `ThanksGiftBossTemplate`

变量：`{{.Username}}`、`{{.GiftSummary}}`、`{{.TotalCost}}`。

## 排障提示

- 401：确认服务端 `BDR_API_TOKEN` 与控制台输入一致；或清除浏览器 localStorage 里 `bdrApiToken` 重新输入。
- 页面 404：确认 `BDR_WEB_DIR` / `--web-dir` 指向包含 `index.html` 的目录。
