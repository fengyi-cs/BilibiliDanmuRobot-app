# B站直播弹幕机器人 - 用户使用手册

> 注意：本文档已归档，不再维护。请以新 Guide 为准：`docs/guide/README.md`。

面向普通用户与云服务器/VPS 场景。本手册以“上手快、步骤清晰”为目标。

如果你是云端部署用户，建议优先阅读：`CLOUD_GUIDE.md`。

## 你可以做什么

- 自动欢迎、感谢、PK 提醒、定时弹幕、签到、抽签、关键词回复
- AI 互动（ChatGPT/青云客）
- 多实例管理（多直播间）

## 快速开始（Docker 推荐）

### 1) 准备目录

```bash
mkdir -p /srv/bdr/etc
```

### 2) 准备配置文件

```bash
cp ./etc/bilidanmaku-api.yaml /srv/bdr/etc/bilidanmaku-api.yaml
```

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

### 5) 查看日志

```bash
docker logs -f bilibilidanmurobot
```

完整云端运维请查看：`CLOUD_GUIDE.md`。

## 首次配置（必看）

默认配置文件路径：

- `etc/bilidanmaku-api.yaml`（旧版默认配置）
- `etc/default.yaml`（如果存在，优先使用）

最少必填项示例：

```yaml
RoomId: 你的直播间号
DanmuLen: 20
EntryMsg: "机器人上线啦~"
GoodbyeInfo: "下播啦~ 感谢大家的陪伴~"
```

如何找到直播间号：

- 直播间地址 `https://live.bilibili.com/517861` 中的数字就是房间号

## 运行与管理

### 日志位置

- `logs/{直播间号}/access.log`
- `logs/{直播间号}/error.log`
- `logs/{直播间号}/stat.log`

### 配置修改生效

- GUI：点击保存后会自动重载
- CLI：重启程序
- Docker：重启容器

## 多实例（多直播间）

多实例使用以下目录：

- 实例索引：`etc/instances/index.json`
- 实例配置：`etc/instances/<roomId>.yaml`

v1 多实例采用“控制面 + 子进程 worker”的运行方式：

- 控制面：`./BilibiliDanmuRobot api serve --data-dir /srv/bdr`
- worker（每房间一个）：`./BilibiliDanmuRobot robot run --data-dir /srv/bdr --config <path>`

注意：worker 为非交互模式，需要提前准备 `token/bili_token.txt` 与 `token/bili_token.json`。

CLI 管理示例：

```bash
./BilibiliDanmuRobot instance list
./BilibiliDanmuRobot instance start <roomId>
./BilibiliDanmuRobot instance stop <roomId>
./BilibiliDanmuRobot instance start-all
./BilibiliDanmuRobot instance stop-all
```

配置管理：

```bash
./BilibiliDanmuRobot config get <roomId>
./BilibiliDanmuRobot config set <roomId> /path/to/config.yaml
./BilibiliDanmuRobot config validate <roomId> /path/to/config.yaml
```

## Web 控制台（远程管理）

构建 Web 前端：

```bash
cd frontend
pnpm install
pnpm build:web
```

启动控制面并提供 Web 控制台：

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

浏览器访问控制台地址，输入 `BDR_API_TOKEN` 登录。

## AI 互动（简版说明）

```yaml
RobotName: "小助手"
TalkRobotCmd: "小助手"
FuzzyMatchCmd: true
RobotMode: ChatGPT
ChatGPT:
  APIToken: "sk-xxxx"
  APIUrl: "https://api.openai.com/v1"
  Prompt: "你是一个直播间助手..."
  Limit: true
```

青云客模式：

```yaml
RobotMode: QingYunKe
```

## 常见问题

### 登录失效

```bash
rm token/bili_token.txt
rm token/bili_token.json
```

重启后重新扫码登录。

### Docker 启动失败

```bash
docker logs bilibilidanmurobot
ls -la /srv/bdr/etc/
chmod 644 /srv/bdr/etc/bilidanmaku-api.yaml
```

### 备份

```bash
tar -czf backup_$(date +%Y%m%d).tar.gz etc/ token/ db/ logs/
```

## 安全提示

- 不要共享或提交 Token 文件与 AI Token。
- 建议定期备份 `etc/`、`token/`、`db/`、`logs/`。
