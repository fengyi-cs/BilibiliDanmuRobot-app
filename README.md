# BilibiliDanmuRobot (BDR)

BDR 是一个用于 B 站直播间的弹幕机器人项目。

v1 的主使用方式：通过 **Web 控制台**做“实例 + 配置”的综合管理（多直播间、多配置版本、回滚）。

## 你会得到什么（v1）

- 控制面（Control Plane）：Web 控制台 + `/api/*` 管理接口
- 多实例：一个直播间一个 worker 进程，可单独启停/重启
- 配置综合管理：默认配置 + 实例覆盖；支持校验、历史、回滚
- 稳定性：高频弹幕/礼物场景避免 goroutine 失控

注：AI 功能已明确放到 v2，本 README 只覆盖 v1。

## 安装与启动（推荐：Docker Compose）

1) 编辑 `BilibiliDanmuRobot-app/docker-compose.yml`，把 `BDR_API_TOKEN` 从 `change-me` 改成你自己的 token。

2) 启动：

```bash
docker compose -f BilibiliDanmuRobot-app/docker-compose.yml up -d --build
```

3) 打开：

- Web 控制台：`http://<服务器IP>:9876/`
- 控制面 API：`http://<服务器IP>:9876/api/*`

## 用 Web 控制台快速上手（配置综合管理）

1) 打开 Web 控制台后，会提示输入 `BDR_API_TOKEN`（即你在服务端配置的 token）。

2) 先配置“默认配置”（默认配置会作为新实例的基础配置）：

- 进入默认配置页面（路由：`/instances/default`）
- 修改后先点“校验（Validate）”，再点“保存（Save）”
- 如需要回滚：进入“历史（History）”，选择历史版本回滚

3) 再添加直播间实例：

- 进入实例列表（路由：`/instances/list`）
- 新增 `roomId`（房间号）、`alias`（别名）、`enabled`（是否启用）
- 启用后可以在页面直接 `start/stop/restart`

4) 单独给某个房间做配置覆盖：

- 进入实例详情（路由：`/instances/<roomId>`）
- 修改实例配置（同样先校验再保存），必要时从历史回滚

## 文档入口（中文为主）

- 使用指南（从 0 到可用）：`docs/guide/README.md`
- 部署与运维：`docs/ops/deploy.md`
- 控制面 API（端点 + schema）：`docs/api/control-plane.md`
- 烟测（dry-run + smoke.sh）：`docs/ops/smoke.md`
- v1 验收测试计划：`docs/qa/test-plan-v1.md`

## 仓库结构

- `BilibiliDanmuRobot-app/`: 控制面 API + Web 控制台 + CLI + Docker
- `BilibiliDanmuRobot-Core/`: 核心逻辑 + 内嵌 `blivedm-go`

## 安全提示

- 不要把任何 token/凭据提交到仓库（`token/` 目录也不应纳入版本控制）。
- 不要提交 `BilibiliDanmuRobot-app/frontend/dist` 或 `dist-web`（它们是构建产物）。
