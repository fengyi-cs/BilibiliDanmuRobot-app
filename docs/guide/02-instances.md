# 多实例（Instances）

BDR v1 的进程模型：一个直播间一个 worker 进程。

## 实例索引（Index）

索引用于保存“有哪些房间、是否启用、别名”，以及是否允许未开播调试启动。

落盘文件：`<BDR_DATA_DIR>/etc/instances/index.json`。

JSON schema：

```json
{"roomId": 123456, "alias": "我的房间", "enabled": true, "debugMode": false}
```

## 自动启动（Auto-start）

控制面启动时会自动启动 `enabled=true` 的实例。

- 开关：`--auto-start=true|false`（默认 true）

## 直播门禁与调试模式

默认启动顺序为：worker 启动并等待 → 检测到直播间开播 → 连接弹幕 WebSocket → 启动进场消息、欢迎/答谢/关键词与定时弹幕。未开播时，worker 进程仍可显示为 `running`，但运行阶段为 `waiting_live`，不会执行定时弹幕。

实例详情中的“未开播调试启动”会把 `debugMode` 保存到索引。启用后，worker 跳过开播检测并立即启动直播间功能，可能在未开播时发送弹幕，只应用于短时测试。修改该开关后需重启实例。

状态 API 的 `runtime.phase` 用于区分：

- `waiting_live`：进程正常，功能等待开播。
- `live`：已确认开播，直播功能正在运行。
- `debug`：调试模式强制运行。

## 常用 API（curl 示例）

添加实例：

```bash
curl -X POST \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  http://127.0.0.1:9876/api/instances/index \
  -d '{"roomId":123456,"alias":"我的房间","enabled":true}'
```

启停：

```bash
curl -X POST -H "Authorization: Bearer <token>" http://127.0.0.1:9876/api/instances/123456/start
curl -X POST -H "Authorization: Bearer <token>" http://127.0.0.1:9876/api/instances/123456/stop
```

状态：

```bash
curl -H "Authorization: Bearer <token>" http://127.0.0.1:9876/api/instances/123456
```
