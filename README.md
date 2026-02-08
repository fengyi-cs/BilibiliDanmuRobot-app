# BilibiliDanmuRobot (BDR)

BDR 是一个用于 B 站直播间的弹幕机器人项目。

v1 的主使用方式：通过 **Web 控制台（frontend-v2）**做“实例 + 配置”的综合管理（多直播间、多配置版本、回滚）。

注：旧版控制台 `frontend/` 已弃用（Deprecated），后续会归档并从仓库移除。

## 你会得到什么（v1）

- 控制面（Control Plane）：Web 控制台 + `/api/*` 管理接口
- 多实例：一个直播间一个 worker 进程，可单独启停/重启
- 配置综合管理：默认配置 + 实例覆盖；支持校验、历史、回滚
- 稳定性：高频弹幕/礼物场景避免 goroutine 失控

注：AI 功能已明确放到 v2，本 README 只覆盖 v1。

## 安装与启动（推荐：Docker Compose）

1) 编辑 `docker-compose.yml`：

- 对公网暴露时：建议设置 `BDR_API_TOKEN`。
- 仅内网使用且主要通过 Web 控制台访问时：可先把 `BDR_API_TOKEN` 留空，并用反向代理/安全组等方式保护端口。

2) 启动：

```bash
docker compose up -d --build
```

3) 打开：

- Web 控制台：`http://<服务器IP>:9876/`
- 控制面 API：`http://<服务器IP>:9876/api/*`

## 用 Web 控制台快速上手（配置综合管理）

1) 打开 Web 控制台：`http://<服务器IP>:9876/`

2) 先完成 B 站登录（生成 worker 需要的 cookie 文件）：

- 未登录时会自动跳转到 `/login`，按页面提示扫码登录。
- 成功后服务端会写入 `<BDR_DATA_DIR>/token/`（例如 Docker 默认是 `./data/token/`）。

3) 配置“默认配置”（作为新实例的基础配置）：

- 进入 `Configs`（路由：`/configs`），选择 `Default Config`
- 修改后先点 `Validate`，再点 `Save`

4) 添加直播间实例并启动：

- 进入 `Instances`（路由：`/instances`），新增 `roomId` / `alias` / `enabled`
- 对启用的实例执行 `start/stop/restart`

5) 观测与排障（可选）：

- Dashboard：`/`（监控概览）
- Alerts：`/alerts`（告警规则/活跃告警）
- Logs：`/logs`（日志查看）
- System：`/system`（系统信息）

## 文档入口（中文为主）

- 使用指南（从 0 到可用）：`docs/guide/README.md`
- 部署与运维：`docs/ops/deploy.md`
- 控制面 API（端点 + schema）：`docs/api/control-plane.md`
- 烟测（dry-run + smoke.sh）：`docs/ops/smoke.md`
- v1 验收测试计划：`docs/qa/test-plan-v1.md`

## 仓库结构

- 本仓库：控制面 API + Web 控制台 + CLI + Docker
- `BilibiliDanmuRobot-Core/`: 核心逻辑 + 内嵌 `blivedm-go`

## 安全提示

- 不要把任何 token/凭据提交到仓库（`token/` 目录也不应纳入版本控制）。
- 不要提交任何前端构建产物（例如 `frontend-v2/dist`）。

安全说明（重要）：当前 `frontend-v2` 默认不会自动携带 `BDR_API_TOKEN` 请求头。
如需对公网暴露，请优先用反向代理/白名单/额外鉴权保护 `:9876`，或自行实现 token 注入。
