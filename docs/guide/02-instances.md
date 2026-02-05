# 多实例（Instances）

BDR v1 的进程模型：一个直播间一个 worker 进程。

## 实例索引（Index）

索引用于保存“有哪些房间、是否启用、别名”。

落盘文件：`<BDR_DATA_DIR>/etc/instances/index.json`。

JSON schema：

```json
{"roomId": 123456, "alias": "我的房间", "enabled": true}
```

## 自动启动（Auto-start）

控制面启动时会自动启动 `enabled=true` 的实例。

- 开关：`--auto-start=true|false`（默认 true）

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
