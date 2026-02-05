# BilibiliDanmuRobot v1 验收测试计划

本计划用于 BDR v1 版本的正式验收测试。所有测试均可通过 `curl` 命令行完成（无需浏览器）。

建议先跑：

- `docs/ops/smoke.md`
- `./smoke.sh`

## 0. 测试准备（Preflight）

- [ ] 准备 token：`export BDR_API_TOKEN="test-token"`
- [ ] （可选）开启 dry-run：`export BDR_WORKER_DRY_RUN=1`
- [ ] 确保 `BDR_DATA_DIR` 路径存在且具有写权限
- [ ] 启动服务：`./BilibiliDanmuRobot api serve --serve-addr 127.0.0.1:9876 --api-token test-token --data-dir ./data`

## 1. 基础健康与鉴权（Health & Auth）

鉴权支持两种 Header 格式：

1. `Authorization: Bearer <token>`
2. `X-Auth-Token: <token>`

- [ ] **1.1 健康检查（无需 Token）**：`curl -i http://127.0.0.1:9876/api/healthz`
  - 预期：`HTTP 200 OK`，Body 包含 `status: ok`
- [ ] **1.2 健康检查（带 Token）**：`curl -i -H "X-Auth-Token: test-token" http://127.0.0.1:9876/api/healthz`
  - 预期：`HTTP 200 OK`
- [ ] **1.3 版本信息（无需 Token）**：`curl -i http://127.0.0.1:9876/api/version`
  - 预期：`HTTP 200 OK`，Body 包含 `version` 字段
- [ ] **1.4 鉴权隔离测试**：`curl -i http://127.0.0.1:9876/api/instances`（不带 Token）
  - 预期：当 `BDR_API_TOKEN` 已设置时，返回 `HTTP 401 Unauthorized`

## 2. 实例索引管理（Instance Index CRUD）

索引 schema（注意字段名）：

```json
{"roomId":123456,"enabled":true,"alias":"测试房间"}
```

- [ ] **2.1 获取初始索引**：`curl -H "X-Auth-Token: test-token" http://127.0.0.1:9876/api/instances/index`
  - 预期：`HTTP 200`，返回数组（初次可能为空）
- [ ] **2.2 添加实例**：

  ```bash
  curl -X POST \
    -H "X-Auth-Token: test-token" \
    -H "Content-Type: application/json" \
    http://127.0.0.1:9876/api/instances/index \
    -d '{"roomId":123456,"enabled":false,"alias":"测试房间"}'
  ```

  - 预期：`HTTP 200`，`{"code":true}`
- [ ] **2.3 验证添加结果**：再次调用 2.1
  - 预期：返回数组包含 `roomId: 123456`
- [ ] **2.4 更新/启用实例**：

  ```bash
  curl -X PUT \
    -H "X-Auth-Token: test-token" \
    -H "Content-Type: application/json" \
    http://127.0.0.1:9876/api/instances/index \
    -d '{"roomId":123456,"enabled":true,"alias":"生产房间"}'
  ```

  - 预期：`HTTP 200`
- [ ] **2.5 删除实例**：

  ```bash
  curl -X DELETE \
    -H "X-Auth-Token: test-token" \
    "http://127.0.0.1:9876/api/instances/index?roomId=123456"
  ```

  - 预期：`HTTP 200`

## 3. 实例生命周期控制（Lifecycle）

测试前请重新添加并启用 `roomId: 123456`。

- [ ] **3.1 启动实例**：`curl -X POST -H "X-Auth-Token: test-token" http://127.0.0.1:9876/api/instances/123456/start`
  - 预期：`HTTP 200`
- [ ] **3.2 检查运行时状态**：`curl -H "X-Auth-Token: test-token" http://127.0.0.1:9876/api/instances`
  - 预期：列表中该房间 `state` 为 `Running`（或短暂出现 Starting/Backoff）
- [ ] **3.3 重启实例**：`curl -X POST -H "X-Auth-Token: test-token" http://127.0.0.1:9876/api/instances/123456/restart`
  - 预期：`HTTP 200`
- [ ] **3.4 停止实例**：`curl -X POST -H "X-Auth-Token: test-token" http://127.0.0.1:9876/api/instances/123456/stop`
  - 预期：`HTTP 200`
- [ ] **3.5 验证停止状态**：再次调用 3.2
  - 预期：`state` 为 `Stopped`

## 4. 配置管理（Config Management）

- [ ] **4.1 获取实例配置**：`curl -H "X-Auth-Token: test-token" http://127.0.0.1:9876/api/instances/123456/config`
- [ ] **4.2 校验配置（Validate）**：

  ```bash
  curl -X POST \
    -H "X-Auth-Token: test-token" \
    -H "Content-Type: application/json" \
    http://127.0.0.1:9876/api/instances/123456/validate \
    -d '{"roomId":123456,"InteractWord":true}'
  ```

  - 预期：`HTTP 200`，`{"code":true}`
- [ ] **4.3 保存配置**：

  ```bash
  curl -X PUT \
    -H "X-Auth-Token: test-token" \
    -H "Content-Type: application/json" \
    http://127.0.0.1:9876/api/instances/123456/config \
    -d '{"roomId":123456,"InteractWord":true}'
  ```

  - 预期：`HTTP 200`
- [ ] **4.4 查看配置历史**：`curl -H "X-Auth-Token: test-token" http://127.0.0.1:9876/api/instances/123456/history`
- [ ] **4.5 回滚配置**：

  ```bash
  curl -X POST \
    -H "X-Auth-Token: test-token" \
    -H "Content-Type: application/json" \
    http://127.0.0.1:9876/api/instances/123456/rollback \
    -d '{"name":"history-item-name"}'
  ```

- [ ] **4.6 获取默认配置**：`curl -H "X-Auth-Token: test-token" http://127.0.0.1:9876/api/config/default`
- [ ] **4.7 默认配置校验/保存/历史/回滚**：端点为：
  - `/api/config/default`（GET/PUT）
  - `/api/config/default/validate`（POST）
  - `/api/config/default/history`（GET）
  - `/api/config/default/rollback`（POST）

## 5. 诊断与导出（Diagnostics）

- [ ] **5.1 导出诊断包**：`curl -o diag.zip -H "X-Auth-Token: test-token" http://127.0.0.1:9876/api/diag/export`
  - 预期：下载成功，解压后包含 `version.json`, `index.json`, `config/` 等。

## 6. 业务功能验证（Business Features）

当 `BDR_WORKER_DRY_RUN=1` 时不连接 B 站，此处主要验证配置/逻辑不会导致异常或崩溃：

- [ ] **6.1 自动启动验证**：重启 `api serve`，观察已启用实例是否自动进入非 Stopped 状态。
- [ ] **6.2 礼物感谢模板字段存在**：在配置中设置 `ThanksGiftTemplate` / `ThanksGiftAtTemplate` / `ThanksGiftBossTemplate`，保存并重启实例，确认日志无模板解析错误。
- [ ] **6.3 权限隔离**：使用错误 token 访问管理接口，确保返回 401。

## 7. 稳定性检查（Stability）

- [ ] **7.1 资源泄露检查**：启动 3 个以上实例，运行 10 分钟，观察 `api serve` 内存占用是否平稳。
- [ ] **7.2 进程管理**：强制 `kill` 一个 worker 进程，观察控制面是否记录错误并按策略重启（Backoff）。
- [ ] **7.3 优雅停机**：对 `api serve` 发送 `SIGINT`，观察是否所有 worker 都能先于主进程退出。

---

## 已知限制（Known Limitations）

- 真实礼物/弹幕业务端到端测试需要连接真实直播间；dry-run 只验证进程管理与配置下发。
- 本文档以 API 为主；Web 控制台 UI 仍建议人工点一遍关键路径。
