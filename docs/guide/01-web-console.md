# Web 控制台（frontend-v2）

Web 控制台由控制面（`api serve`）静态托管，访问：`http://<服务器IP>:9876/`。

## 访问方式

### Docker 场景

Docker 镜像内置 Web 控制台（默认 `BDR_WEB_DIR=/app/web`），端口映射后即可访问。

### 裸机场景（自己构建）

Web 控制台源码位于 `frontend-v2/`：

```bash
npm --prefix frontend-v2 install
npm --prefix frontend-v2 run build
```

构建产物：`frontend-v2/dist`。

启动控制面时指定：

```bash
./BilibiliDanmuRobot api serve --web-dir frontend-v2/dist
```

## 登录与鉴权

这里有两件事，容易混淆：

1) **B 站扫码登录**（生成 worker 需要的 cookie 文件）

- 未登录时会跳转到 `/login`，按页面提示扫码。
- 成功后服务端会写入 `<BDR_DATA_DIR>/token/`（`bili_token.txt` / `bili_token.json`）。

2) **控制面 API Token（BDR_API_TOKEN，可选但强烈建议用于公网）**

- 设置后将保护 `/api/*`。
- 在 `/login` 输入服务器 Token 后，前端会换取会话 Token，并自动为后续 API 请求携带 Bearer 认证。
- 公网部署仍应使用 HTTPS、反向代理和访问控制，不要在明文 HTTP 上传输服务器 Token。

## 页面（路由）

- Dashboard：`/`
- Instances：`/instances`
- Configs：`/configs`
- Alerts：`/alerts`
- Logs：`/logs`
- System：`/system`

## 推荐工作流

1) `/login` 扫码登录（生成 cookie 文件）

2) `/configs` 配置 `Default Config`：先 `Validate` 再 `Save`

3) `/instances` 新增实例并启用：对启用实例执行 `start/stop/restart`
