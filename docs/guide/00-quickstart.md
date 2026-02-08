# Quickstart（5 分钟跑起来）

## 方式 A：Docker Compose（推荐）

前置：安装 Docker。

在仓库根目录下启动：

```bash
docker compose up -d --build
```

访问：

- Web 控制台：`http://<服务器IP>:9876/`
- API：`http://<服务器IP>:9876/api/*`

如配置了 `BDR_API_TOKEN`，请求 API 时需要鉴权：

```bash
curl -H "Authorization: Bearer <token>" http://127.0.0.1:9876/api/instances
```

## 方式 B：裸机（二进制）

编译 CLI：

```bash
go -C cli build -o ./BilibiliDanmuRobot .
```

准备数据目录（示例：`/srv/bdr`）：

```text
/srv/bdr/
  etc/
  etc/instances/
  token/
  db/
  logs/
```

启动控制面（control plane）：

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
- `BDR_WORKER_DRY_RUN=1` 用于不连 B 站的烟测/调试（只验证进程管理/配置下发）。
- 真正跑业务 worker 时，需要在 `/srv/bdr/token/` 下放好 `bili_token.txt` 与 `bili_token.json`。

构建 Web 控制台（可选）：

```bash
npm --prefix frontend-v2 install
npm --prefix frontend-v2 run build
```
