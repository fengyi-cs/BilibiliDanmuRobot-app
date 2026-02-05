# 排障（Troubleshooting）

## 401 Unauthorized

当设置了 `BDR_API_TOKEN`（或启动参数 `--api-token`）后，大部分 `/api/*` 端点都需要 token。

```bash
curl -H "Authorization: Bearer <token>" http://127.0.0.1:9876/api/instances
```

## Web 控制台 404

- 检查 `--web-dir` / `BDR_WEB_DIR` 是否指向包含 `index.html` 的目录。
- Docker 部署时通常是 `/app/web`。

## enabled 实例没有自动启动

1) 确认 `<BDR_DATA_DIR>/etc/instances/index.json` 存在且 `enabled:true`。
2) 确认未禁用 `--auto-start`。
3) 看日志是否 worker 启动失败并 backoff。
