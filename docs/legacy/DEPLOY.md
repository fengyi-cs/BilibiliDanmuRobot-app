# BilibiliDanmuRobot v1 部署文档

> 注意：本文档已归档，不再维护。请以新文档为准：`docs/ops/deploy.md`。

本文档提供 v1 版本的一页式部署指南，涵盖 Docker Compose（推荐）和 二进制 CLI 部署方式。

## 核心环境变量

| 变量名 | 说明 | 示例 |
| :--- | :--- | :--- |
| `BDR_API_ADDR` | 控制面 API 监听地址 | `0.0.0.0:9876` |
| `BDR_API_TOKEN` | 接口鉴权 Token (Bearer) | `your-secret-token` |
| `BDR_DATA_DIR` | 数据根目录 (存放配置/Token/日志/数据库) | `/app/data` |
| `BDR_WEB_DIR` | Web 控制台静态资源目录 | `/app/web` |
| `BDR_WORKER_DRY_RUN` | 设置为 `1` 时，Worker 进程不连接 B 站 (仅用于调试) | `0` |

---

## 方式 A: Docker Compose (推荐)

最快的部署方式，镜像内已集成 Web 控制台。

1. **准备 `docker-compose.yml`**:
   ```yaml
   services:
     bdr:
       image: bilibili-danmu-robot:v1
       restart: unless-stopped
       ports:
         - "9876:9876"
       environment:
         BDR_API_ADDR: 0.0.0.0:9876
         BDR_API_TOKEN: "your-token-here"
       volumes:
         - ./data:/app/data
   ```
2. **启动**: `docker compose up -d`
3. **访问**: 浏览器打开 `http://<server-ip>:9876`

---

## 方式 B: 二进制 CLI

适用于裸机部署。

1. **目录结构**: 确保 `BDR_DATA_DIR` 下存在以下结构：
   ```text
   data/
   ├── etc/           # 配置文件 (包含实例索引 index.json)
   ├── token/         # 登录信息 (bili_token.txt/json)
   ├── db/            # 数据库
   └── logs/          # 运行日志
   ```
2. **启动控制面**:
   ```bash
   export BDR_API_TOKEN="your-token"
   ./BilibiliDanmuRobot api serve \
     --data-dir ./data \
     --web-dir ./web \
     --serve-addr 0.0.0.0:9876
   ```

---

## 关键操作与配置

### 1. 登录与 Token
v1 Worker 进程采用非交互模式。**必须**预先在 `BDR_DATA_DIR/token/` 下放入有效的登录凭据：
- `bili_token.txt`: 原始 Cookie 字符串
- `bili_token.json`: 结构化 Cookie 数据 (由 Core 生成)

### 2. Web 控制台与 API 鉴权
- Web 控制台默认在启动 API 服务后通过根路径访问。
- 手动调用 API 接口时，需在 Header 中添加：`Authorization: Bearer <your-token>`。

---

## 故障排查

- **实例持续重启/状态显示 Backoff**: 检查 `logs/<roomId>/latest.log`。
  - 常见原因：未提供 `token/` 文件、`roomId` 配置错误、或 B 站连接受限。
- **Web 控制台访问 404**: 检查 `BDR_WEB_DIR` 是否正确指向包含 `index.html` 的目录。
- **环境隔离验证**: 设置 `BDR_WORKER_DRY_RUN=1` 可跳过 B 站登录和连接，仅验证控制面是否能成功拉起/停止 Worker 进程。

> **警告**: 
> 1. 请勿将 `data/token` 下的文件提交至 Git 仓库。
> 2. 避免在源码目录提交 `frontend/dist` 或 `frontend/dist-web` 等构建产物。
