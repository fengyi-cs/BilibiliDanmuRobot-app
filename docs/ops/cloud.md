# 云服务器部署建议（Cloud）

建议数据目录：`/srv/bdr`。

## systemd 示例

```ini
[Unit]
Description=BDR Control Plane
After=network.target

[Service]
WorkingDirectory=/srv/bdr
Environment=BDR_WORKER_DRY_RUN=0
ExecStart=/opt/bdr/BilibiliDanmuRobot api serve --serve-addr 0.0.0.0:9876 --api-token <token> --data-dir /srv/bdr --web-dir /opt/bdr/frontend-v2/dist --auto-start=true
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
```
