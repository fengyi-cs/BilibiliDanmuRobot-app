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
- AI 模板：`/ai-templates`

## AI 模板与协议测试

AI 模板把服务地址与请求协议分开保存。自定义 API / 网关支持以下模式：

- 自动检测：依次验证真实对话端点，并在运行期缓存成功协议。
- OpenAI Compatible：`POST /v1/chat/completions`。
- Codex：`POST /v1/responses`。
- Claude：`POST /v1/messages`。
- Google / Gemini：`POST /v1beta/models/{model}:generateContent`。

显式选择协议时不会静默切换到其他协议。模型列表成功只代表鉴权与模型发现可用；“测试连接”还会发送一次真实对话请求，“对话测试”页签可在保存前模拟多轮观众弹幕。对于 `claude-code-hub` 这类按协议隔离 Provider 池的网关，应选择模型实际所属的协议；例如 Codex 池需选择 `Codex / Responses`，不能仅凭聚合 `/v1/models` 的结果判断 `/chat/completions` 可用。

列表和编辑接口只返回脱敏 Token。密码框的小眼睛也只会显示脱敏值；测试请求会在服务端按模板 ID 取回已保存原值，除非用户输入新 Token 进行替换。

## 推荐工作流

1) `/login` 扫码登录（生成 cookie 文件）

2) `/configs` 配置 `Default Config`：先 `Validate` 再 `Save`

3) `/instances` 新增实例并启用：对启用实例执行 `start/stop/restart`
