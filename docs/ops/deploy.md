# 部署（Deploy）

本文面向自部署/运维，覆盖 Docker Compose（推荐）和裸机（二进制）两种方式。

## 核心概念

- 控制面（Control Plane）：`api serve`，提供 Web 控制台与 `/api/*` 管理接口。
- Worker：每个直播间一个 worker 进程（由控制面拉起/停止/重启）。
- 数据目录：通过 `BDR_DATA_DIR`（或 `--data-dir`）指定，保存配置/Token/日志/数据库。

## 核心环境变量

| 变量名 | 说明 | 示例 |
| :--- | :--- | :--- |
| `BDR_API_ADDR` | 控制面 API 监听地址 | `0.0.0.0:9876` |
| `BDR_API_TOKEN` | 接口鉴权 Token（Bearer 或 X-Auth-Token） | `your-secret-token` |
| `BDR_DATA_DIR` | 数据根目录（存放配置/Token/日志/数据库） | `/app/data` |
| `BDR_WEB_DIR` | Web 控制台静态资源目录 | `/app/web` |
| `BDR_WORKER_DRY_RUN` | `1` 时 worker 不连接 B 站（仅用于烟测/调试） | `0` |

## 方式 A：Docker Compose（推荐）

仓库已提供 `docker-compose.yml`（使用预构建镜像）。

### 快速部署（使用预构建镜像）

**适用场景**：直接使用发布版本，无需修改代码。

#### 方法 1：一键部署脚本（Ubuntu/Debian）

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/fengyi-cs/BilibiliDanmuRobot-app/master/quick-deploy-ubuntu.sh)
```

脚本会自动：
- 检查并安装 Docker（如需要）
- 交互式生成 `.env` 配置文件
- 创建数据目录
- 拉取镜像并启动服务

#### 方法 2：手动部署

```bash
# 1. 下载部署文件
curl -fsSL -o docker-compose.yml \
  https://raw.githubusercontent.com/fengyi-cs/BilibiliDanmuRobot-app/master/docker-compose.yml
curl -fsSL -o .env.example \
  https://raw.githubusercontent.com/fengyi-cs/BilibiliDanmuRobot-app/master/.env.example

# 2. 配置环境变量
cp .env.example .env
nano .env  # 编辑配置

# 3. 准备数据目录和 Cookie
sudo mkdir -p /srv/bdr/token
sudo cp bili_token.txt /srv/bdr/token/
sudo cp bili_token.json /srv/bdr/token/

# 4. 启动服务
docker compose up -d
```

**详细步骤**：查看 [QUICK_START.md](../../QUICK_START.md)

---

### 开发环境部署（本地构建）

**适用场景**：需要修改代码并测试。

注意：Docker 构建会使用 Go module 的本地 `replace`（指向 `../BilibiliDanmuRobot-Core`），因此需要保证：
- `BilibiliDanmuRobot-app/` 和 `BilibiliDanmuRobot-Core/` 在同一个父目录下（兄弟目录结构）

```bash
# 使用 docker-compose.dev.yml（本地构建）
docker compose -f docker-compose.dev.yml up -d --build
```

默认端口：`9876`。

### 必改项

编辑 `docker-compose.yml`：

- 如果要对公网暴露 `:9876`，建议设置 `BDR_API_TOKEN`。
- 注意：当前 `frontend-v2` 默认不会自动携带 `BDR_API_TOKEN` 请求头；启用 token 后需要通过反向代理注入 Header，或用其它方式保护端口。

### 数据目录

compose 默认把 `./data` 挂载到容器内 `/app/data`。

你需要在宿主机的 `./data/token/` 下准备 worker 登录凭据（见“必要文件”）。

## 方式 B：裸机（二进制）

适用于直接在服务器跑二进制（或自己做 systemd）。

### 1）构建 CLI

```bash
go -C cli build -o ./BilibiliDanmuRobot .
```

### 2）准备数据目录

建议目录（示例：`/srv/bdr`）：

```text
/srv/bdr/
  etc/
  etc/instances/
  token/
  db/
  logs/
```

### 3）启动控制面

```bash
export BDR_WORKER_DRY_RUN=1

./BilibiliDanmuRobot api serve \
  --serve-addr 0.0.0.0:9876 \
  --api-token <token> \
  --data-dir /srv/bdr \
  --web-dir /path/to/frontend-v2/dist \
  --auto-start=true
```

说明：

- `--auto-start` 默认是 `true`，会自动拉起 `enabled=true` 的实例。
- `BDR_WORKER_DRY_RUN=1` 只验证“控制面 + 进程管理 + 配置下发”，不连接 B 站。

## Web 控制台（裸机模式）

Web 控制台来自 `frontend-v2/`：

```bash
npm --prefix frontend-v2 install
npm --prefix frontend-v2 run build
```

构建产物：`frontend-v2/dist`。

启动控制面时：

- `--web-dir frontend-v2/dist`

注意：不要提交任何前端构建产物（例如 `frontend-v2/dist`）。

## 必要文件（Worker 登录凭据）

v1 Worker 进程采用非交互模式：必须预先在 `<BDR_DATA_DIR>/token/` 下放入有效凭据：

- `bili_token.txt`：原始 Cookie 字符串
- `bili_token.json`：结构化 Cookie 数据（由 Core 生成）

## 常见问题

- 实例持续重启/状态 Backoff：查看 `logs/<roomId>/latest.log`，通常是 token 缺失或连接问题。
- Web 控制台 404：检查 `BDR_WEB_DIR` 是否指向包含 `index.html` 的目录。
- 烟测/调试：设置 `BDR_WORKER_DRY_RUN=1`，并参考 `docs/ops/smoke.md`。
