# BilibiliDanmuRobot (BDR)

**LLM-powered Bilibili live-stream bot with provider fallback, rate limiting, per-viewer memory, and a multi-room control plane.**

BDR 是一个用于 B 站直播间的弹幕机器人。它在开源项目 [xbclub/BilibiliDanmuRobot](https://github.com/xbclub/BilibiliDanmuRobot) 的基础上，加入了 LLM 对话层和多直播间控制面：欢迎、礼物答谢等固定事件走模板，观众 @ 机器人的弹幕交给 LLM 回复，并在供应商故障、限流和长对话下保持直播间可用。

## ✨ 核心特性

- **LLM 调用链路**：主供应商重试 → 备用供应商 → 兜底文案，任何供应商故障都不会让直播间报错或沉默
- **双层限流**：直播间级令牌桶（QPS）+ 观众级冷却时间，高频弹幕下控制调用量和成本
- **观众级记忆**：每个直播间一个 SQLite 库，按观众隔离上下文；滑动窗口满后把较早一半压缩成 LLM 摘要，闲置 48 小时自动清理
- **调用统计**：记录每次调用的结果、耗时和 token 用量，控制台可查看
- **多供应商协议**：OpenAI Chat Completions / Responses 协议可选，支持 OpenAI 兼容网关的模型自动发现
- **控制面**：Web 控制台 + REST API 管理多个直播间实例，配置带校验、版本历史和回滚；worker 异常退出后按退避策略自动重启
- **交付**：CI 校验门禁，发布时构建六个平台的 CLI 包和 amd64/arm64 GHCR 镜像

## 🏗️ 系统架构

```
┌──────────────────────────────────────────────────────────────┐
│  Control Plane (Go REST API /api/* + Vue 3 console)          │
│  instances · validated config + history/rollback · AI        │
│  templates · alerts · logs · stats                           │
└──────────────────────────────┬───────────────────────────────┘
                               │ spawns & supervises
                               │ (one worker process per room,
                               │  backoff restart on crash)
                               ▼
┌──────────────────────────────────────────────────────────────┐
│  Room Worker                                                 │
│                                                              │
│  Bilibili live WebSocket events                              │
│     │                                                        │
│     ├─ enter / gift / blind box ──► template handlers        │
│     │                                (welcome, thanks, stats)│
│     │                                                        │
│     └─ danmu @bot ──► AI subsystem                           │
│                        │                                     │
│                        ├─ Limiter: room token bucket         │
│                        │           + per-viewer cooldown     │
│                        ├─ Memory:  per-viewer window,        │
│                        │           oldest half → summary     │
│                        ├─ Router:  primary → retry →         │
│                        │           fallback → canned text    │
│                        └─ Stats:   outcome, latency, tokens  │
│                                                              │
│  per-room SQLite (memory + stats)                            │
└──────────────────────────────────────────────────────────────┘
```

## 📊 项目现状

- **长期运行**：2025 年 6 月起在一个直播间持续运行
- **测试**：AI 子系统的 provider、router、memory、stats 均有单元测试；App 端有 runner、配置迁移等测试
- **隔离**：一个直播间一个 worker 进程，可独立启停、重启和监控
- **故障处理**：供应商失败时按链路降级，worker 崩溃时由控制面退避重启

## 你会得到什么（v1）

- 控制面（Control Plane）：Web 控制台 + `/api/*` 管理接口
- 多实例：一个直播间一个 worker 进程，可单独启停/重启
- 配置综合管理：默认配置 + 实例覆盖；支持校验、历史、回滚
- 稳定性：高频弹幕/礼物场景避免 goroutine 失控

AI v2 已作为可选能力接入，包含 AI 模板、Provider 路由、限流、会话记忆与统计；不开启 AI 时仍保留传统回复路径。

## 🚀 快速开始

### 使用发布镜像部署（推荐）

GitHub Actions 会在 App 发布标签上构建并推送 GHCR 镜像。部署端只需下载 Compose 和环境变量模板：

**详细步骤请查看**: [docs/guide/quick-start.md](./docs/guide/quick-start.md)

```bash
# 下载部署文件
curl -fsSL -o docker-compose.yml https://raw.githubusercontent.com/fengyi-cs/BilibiliDanmuRobot-app/master/docker-compose.yml
curl -fsSL -o .env.example https://raw.githubusercontent.com/fengyi-cs/BilibiliDanmuRobot-app/master/.env.example

# 配置并启动
cp .env.example .env
nano .env  # 编辑配置
docker compose up -d
```

默认拉取 `ghcr.io/fengyi-cs/bilibili-danmu-robot:latest`。如 GHCR 包为私有，先使用有 `read:packages` 权限的 GitHub Token 执行 `docker login ghcr.io`。

### 开发环境部署

如需本地构建（修改代码后测试）：

```bash
docker compose -f docker-compose.dev.yml up -d --build
```

### 访问控制台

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

## 开发指南

### 构建环境

- **Go**: 1.24+（以 `go.mod` 为准）
- **Node.js**: 20.19+ 或 22.12+（Vite 要求）
- **包管理器**: pnpm 8.15.9（前端）
- **Wails CLI**: 仅 GUI 构建需要

### 构建命令

**构建 CLI**:
```bash
cd cli
go build -o ./BilibiliDanmuRobot .
```

**启动控制面（本地测试）**:
```bash
export BDR_WORKER_DRY_RUN=1

./BilibiliDanmuRobot api serve \
  --serve-addr 0.0.0.0:9876 \
  --api-token <token> \
  --data-dir /srv/bdr \
  --web-dir frontend-v2/dist
```

**构建 Web 控制台**:
```bash
cd frontend-v2
pnpm install
pnpm build  # 输出到 dist/
```

### 发布

- App 的 `v*` 标签触发 `.github/workflows/release.yml`。
- 发布前先把 `.release-automation.yml` 中的 `core.ref` 更新为已验证的 Core 完整提交 SHA；不要指向浮动分支。
- 提交/PR 前运行 `make check`，创建标签前运行 `make release-check`。
- 工作流构建六个平台的 CLI 包，并推送 `linux/amd64`、`linux/arm64` GHCR 镜像。
- 完整的分支、提交和发布流程见 `CONTRIBUTING.md` 与 `docs/ops/release.md`。

**静态编译（musl，可选）**:
```bash
# 下载 musl 工具链: https://musl.cc/
export CC=/path/to/x86_64-linux-musl-native/bin/gcc
export CXX=/path/to/x86_64-linux-musl-native/bin/g++
export CGO_ENABLED=0
export GOOS=linux
export GOARCH=amd64

go mod download
go build cli/bilidanmaku.go
```

### 鸣谢

- [github.com/k-si/bilibili_live](https://github.com/k-si/bilibili_live)

## 安全提示

- 不要把任何 token/凭据提交到仓库（`token/` 目录也不应纳入版本控制）。
- 不要提交任何前端构建产物（例如 `frontend-v2/dist`）。

启用 `BDR_API_TOKEN` 后，可在 Web 登录页输入服务器 Token；前端会换取会话 Token，并自动为后续 API 请求携带 Bearer 认证。公网部署仍建议配合 HTTPS、反向代理和访问控制。
