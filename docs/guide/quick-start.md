# 🚀 BDR 快速部署指南

本指南适用于希望快速部署 BDR（Bilibili Danmu Robot）的用户。

## 📋 前置要求

- **Docker** 和 **Docker Compose**（已安装并运行）
- **Bilibili Cookie 文件**：
  - `bili_token.txt`（原始 Cookie 字符串）
  - `bili_token.json`（结构化 Cookie 数据，可由 Core 生成）

## 🎯 一键部署（推荐）

### Ubuntu/Debian 云服务器

如果你在 Ubuntu 或 Debian 系统上，运行交互式部署脚本：

```bash
bash <(curl -fsSL https://raw.githubusercontent.com/fengyi-cs/BilibiliDanmuRobot-app/master/quick-deploy-ubuntu.sh)
```

脚本会自动：
- 检查并安装 Docker（如需要）
- 交互式生成 `.env` 配置文件
- 创建数据目录
- 启动服务

---

## 🔧 手动部署

### 步骤 1：下载部署文件

```bash
# 创建部署目录
mkdir -p ~/bdr-deploy && cd ~/bdr-deploy

# 下载 Docker Compose 配置
curl -fsSL -o docker-compose.yml \
  https://raw.githubusercontent.com/fengyi-cs/BilibiliDanmuRobot-app/master/docker-compose.yml

# 下载环境变量模板
curl -fsSL -o .env.example \
  https://raw.githubusercontent.com/fengyi-cs/BilibiliDanmuRobot-app/master/.env.example
```

### 步骤 2：配置环境变量

```bash
# 复制配置模板
cp .env.example .env

# 编辑配置（按需修改）
nano .env
```

**关键配置项说明：**

| 配置项 | 说明 | 推荐值 |
|--------|------|--------|
| `BDR_HOST_BIND` | 端口绑定地址 | `127.0.0.1`（本地）或 `0.0.0.0`（公网） |
| `BDR_DATA_DIR_HOST` | 数据目录路径 | `/srv/bdr` |
| `BDR_WORKER_DRY_RUN` | 干运行模式 | 首次测试用 `1`，正式运行改为 `0` |
| `BDR_API_TOKEN` | API 认证 Token | 公网暴露时建议设置 |

### 步骤 3：准备数据目录和 Cookie

```bash
# 创建数据目录（与 .env 中的 BDR_DATA_DIR_HOST 一致）
sudo mkdir -p /srv/bdr/token

# 将你的 Bilibili Cookie 文件复制到数据目录
sudo cp bili_token.txt /srv/bdr/token/
sudo cp bili_token.json /srv/bdr/token/
```

### 步骤 4：启动服务

```bash
# 拉取镜像并启动服务
docker compose up -d
```

### 步骤 5：访问 Web 控制台

打开浏览器访问：

```
http://服务器IP:9876
```

如果使用 `127.0.0.1` 绑定，需要通过 SSH 隧道访问：

```bash
ssh -L 9876:localhost:9876 user@服务器IP
# 然后在本地浏览器访问 http://localhost:9876
```

---

## 🛠️ 常用操作

### 查看日志

```bash
docker compose logs -f
```

### 重启服务

```bash
docker compose restart
```

### 停止服务

```bash
docker compose down
```

### 更新到最新版本

```bash
# 拉取最新镜像
docker compose pull

# 重启服务
docker compose up -d
```

---

## 🔍 故障排查

### 服务无法启动

1. 检查日志：`docker compose logs`
2. 确认数据目录权限：`ls -la /srv/bdr`
3. 验证 Cookie 文件存在：`ls -la /srv/bdr/token/`

### Web 控制台无法访问

1. 检查端口绑定：`docker compose ps`
2. 确认防火墙规则：`sudo ufw status`（Ubuntu）
3. 如果绑定到 `127.0.0.1`，确保使用 SSH 隧道

### Worker 持续重启

1. 检查 Worker 日志：`cat /srv/bdr/logs/<房间号>/latest.log`
2. 常见原因：
   - Cookie 文件缺失或无效
   - `BDR_WORKER_DRY_RUN=1` 未改为 `0`
   - 网络连接问题

---

## 📚 更多文档

- **完整部署文档**: `docs/ops/deploy.md`
- **云服务器配置**: `docs/ops/cloud.md`
- **用户手册**: `USER_GUIDE.md`

---

## 🆘 获取帮助

- **Issues**: https://github.com/fengyi-cs/BilibiliDanmuRobot-app/issues
- **讨论区**: https://github.com/fengyi-cs/BilibiliDanmuRobot-app/discussions
