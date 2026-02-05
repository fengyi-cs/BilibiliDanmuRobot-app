# 烟测（Smoke）

目标：不连接 B 站的情况下验证控制面 API + worker 进程管理。

适用场景：

- 新机器首次部署
- 线上升级后做回归
- 排查“实例无法启动/无法停止”等进程管理问题

## 前置

1) 构建 CLI：

```bash
go -C BilibiliDanmuRobot-app/cli build -o ./BilibiliDanmuRobot .
```

2) 选一个干净的数据目录（示例：`/tmp/bdr`）。

## 启动（dry-run）

```bash
export BDR_WORKER_DRY_RUN=1

./BilibiliDanmuRobot api serve \
  --serve-addr 127.0.0.1:9876 \
  --api-token <token> \
  --data-dir /tmp/bdr \
  --auto-start=false
```

## 跑 smoke.sh

```bash
./smoke.sh --addr http://127.0.0.1:9876 --token <token>
```

如果你想看脚本具体会测哪些端点：

```bash
./smoke.sh --help
```
