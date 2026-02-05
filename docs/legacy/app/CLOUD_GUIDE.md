# 云端部署与运维使用手册

> 注意：本文档已归档，不再维护。请以 `docs/ops/*` 为准（从 `docs/ops/deploy.md` 开始）。

本手册面向云服务器/VPS 使用场景，覆盖 Docker 部署、配置、运行管理、多实例运维与故障排查。

## 适用范围

- Linux 服务器（推荐使用 Docker）
- 多实例运行与运维管理（CLI/API）

## 目录与文件约定

以下路径以宿主机数据目录为基准（示例：`/srv/bdr`）。

- `etc/`：配置目录
  - `default.yaml`：默认配置（如果存在，优先于旧配置）
  - `bilidanmaku-api.yaml`：旧版默认配置
  - `instances/`：多实例配置目录
    - `index.json`：实例索引（roomId/alias/enabled）
    - `<roomId>.yaml`：单实例配置
- `token/`：登录凭证（扫码登录后自动生成）
  - `bili_token.txt`
  - `bili_token.json`
- `db/`：数据库（签到/统计等）
- `logs/`：日志目录（按直播间号分组）

## Docker 部署（推荐）

### 1) 准备目录

```bash
mkdir -p /srv/bdr/etc
```

### 2) 初始化配置

从仓库复制默认配置文件到数据目录：

```bash
cp ./etc/bilidanmaku-api.yaml /srv/bdr/etc/bilidanmaku-api.yaml
```

如果你有 `etc/default.yaml`，优先使用该文件。

### 3) 启动容器

```bash
docker pull ghcr.io/fengyi-cs/bilibili-danmu-robot:latest

docker run -itd \
  --name bilibilidanmurobot \
  --restart=always \
  -v /srv/bdr:/app/data \
  ghcr.io/fengyi-cs/bilibili-danmu-robot:latest
```

### 4) 扫码登录

```bash
docker logs bilibilidanmurobot
```

或进入容器查看二维码文件：

```bash
docker exec -it bilibilidanmurobot ls /app/token/
```

### 5) 基本运维命令

```bash
docker logs -f bilibilidanmurobot
docker stop bilibilidanmurobot
docker restart bilibilidanmurobot
docker rm -f bilibilidanmurobot
```

## 多实例运行与管理

多实例通过实例索引与实例配置实现：

- 索引文件：`etc/instances/index.json`
- 实例配置：`etc/instances/<roomId>.yaml`
- 默认配置：`etc/default.yaml` 或 `etc/bilidanmaku-api.yaml`

### v1 运行模型（每直播间一个 worker 进程）

为保证多直播间稳定性，v1 采用“控制面 + 子进程 worker”的方式：

- `./BilibiliDanmuRobot api serve` 作为控制面进程，提供 API/Web 控制台。
- 每个直播间实例启动时，会拉起一个子进程 worker 运行机器人逻辑。

worker 进程为非交互模式：需要提前准备好 `token/bili_token.txt` 与 `token/bili_token.json`。

控制面会把默认配置与实例配置合并后写到运行时配置目录：

- `etc/instances/_runtime/<roomId>.yaml`

你也可以手工运行一个 worker（调试用）：

```bash
./BilibiliDanmuRobot robot run --config etc/instances/_runtime/<roomId>.yaml
```

### CLI 管理（推荐）

CLI 内置实例管理命令，使用 API 驱动实例控制。

```bash
# 查看实例列表
./BilibiliDanmuRobot instance list

# 查看实例索引
./BilibiliDanmuRobot instance index

# 启动/停止某个实例
./BilibiliDanmuRobot instance start <roomId>
./BilibiliDanmuRobot instance stop <roomId>

# 批量启动/停止
./BilibiliDanmuRobot instance start-all
./BilibiliDanmuRobot instance stop-all

# 实例配置管理
./BilibiliDanmuRobot config get <roomId>
./BilibiliDanmuRobot config set <roomId> /path/to/config.yaml
./BilibiliDanmuRobot config validate <roomId> /path/to/config.yaml
./BilibiliDanmuRobot config history <roomId|default>
./BilibiliDanmuRobot config rollback <roomId|default> <history.yaml>
```

### API 管理（高级）

控制服务默认监听：`127.0.0.1:9876`，可通过环境变量设置：

- `BDR_API_ADDR`：监听地址
- `BDR_API_TOKEN`：API Bearer Token
- `BDR_DATA_DIR`：数据目录（工作目录），默认建议 `/srv/bdr`
- `BDR_WEB_DIR`：Web 控制台静态文件目录

核心端点：

- `GET /api/healthz`：健康检查（无需鉴权）
- `GET /api/version`：版本信息（无需鉴权）
- `GET /api/instances`：实例状态列表
- `GET /api/instances/index`：实例索引
- `POST /api/instances/index`、`PUT /api/instances/index`、`DELETE /api/instances/index?roomId=...`
- `POST /api/instances/start-all`、`POST /api/instances/stop-all`
- `GET /api/instances/{roomId}`：实例状态
- `POST /api/instances/{roomId}/start`、`POST /api/instances/{roomId}/stop`、`POST /api/instances/{roomId}/restart`
- `GET /api/instances/{roomId}/config`、`PUT /api/instances/{roomId}/config`
- `POST /api/instances/{roomId}/validate`
- `GET /api/instances/{roomId}/history`、`POST /api/instances/{roomId}/rollback`
- `GET /api/config/default`、`PUT /api/config/default`
- `POST /api/config/default/validate`
- `GET /api/config/default/history`、`POST /api/config/default/rollback`
- `GET /api/diag/export`：诊断包导出

### Web 控制台（同机部署）

构建 Web 前端（输出到 `dist-web`）：

```bash
cd frontend
pnpm install
pnpm build:web
```

启动控制面（建议监听 0.0.0.0 以便远程访问）：

```bash
BDR_API_ADDR=0.0.0.0:9876 \
BDR_API_TOKEN=your-token \
BDR_DATA_DIR=/srv/bdr \
BDR_WEB_DIR=/path/to/frontend/dist-web \
./BilibiliDanmuRobot api serve --data-dir /srv/bdr
```

默认会自动启动 index 中 `enabled=true` 的实例；如需关闭可使用：

```bash
./BilibiliDanmuRobot api serve --data-dir /srv/bdr --auto-start=false
```

### 内部联调（不连接B站，仅验证进程管理）

如果你想先验证控制面是否能正确拉起/回收 worker 子进程，可临时启用 dry-run：

- 环境变量：`BDR_WORKER_DRY_RUN=1`
- 说明：worker 将跳过登录校验与B站连接，仅用于联调

完整步骤见：`SMOKE_INTERNAL.md`。

## 日志与诊断

- 日志目录：`logs/{直播间号}/`
- 主要日志：`access.log`、`error.log`、`stat.log`

Docker 中查看文件日志：

```bash
docker exec -it bilibilidanmurobot sh
cd /app/logs
tail -f */access.log
```

诊断包导出（CLI）：

```bash
./BilibiliDanmuRobot diag export
```

## 备份与升级

### 备份

```bash
tar -czf backup_$(date +%Y%m%d).tar.gz etc/ token/ db/ logs/
```

### Docker 升级

```bash
docker stop bilibilidanmurobot
docker rm bilibilidanmurobot
docker pull ghcr.io/fengyi-cs/bilibili-danmu-robot:latest
docker run -itd \
  --name bilibilidanmurobot \
  --restart=always \
  -v /srv/bdr:/app/data \
  ghcr.io/fengyi-cs/bilibili-danmu-robot:latest
```

本仓库内置 Dockerfile 与 compose，可用于自构建：

```bash
docker compose up -d --build
```

## 常见问题

### 容器启动失败

```bash
docker logs bilibilidanmurobot
ls -la /srv/bdr/etc/
chmod 644 /srv/bdr/etc/bilidanmaku-api.yaml
```

### 配置修改不生效

- CLI：重启程序或使用 `config set` + `config validate`
- Docker：重启容器

### 登录失效

```bash
rm /srv/bdr/token/bili_token.txt
rm /srv/bdr/token/bili_token.json
```

重启后重新扫码登录。

## 安全建议

- 不要提交或共享任何 Token 文件与 AI Token。
- 建议定期备份 `etc/`、`token/`、`db/`。
