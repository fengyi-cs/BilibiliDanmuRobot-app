# BilibiliDanmuRobot-app

本模块包含：

- 控制面 API（`api serve`）
- CLI（多实例管理 / 诊断）
- Web 控制台（Vite 构建 `dist-web`，由控制面静态托管）
- Docker / Compose

## 文档入口（以 v1 为准）

- Guide（从 0 到可用）：`docs/guide/README.md`
- 部署与运维：`docs/ops/deploy.md`
- 控制面 API：`docs/api/control-plane.md`

注：原 `USER_GUIDE.md` 已迁移为 Guide（见同名文件）。

## 构建环境

- Go：以 `go.mod` 为准（当前是 Go 1.24）
- Node.js：18+
- pnpm：项目强制使用 pnpm
- Wails CLI：仅 GUI 构建需要

## 常用命令

构建 CLI：

```bash
go -C BilibiliDanmuRobot-app/cli build -o ./BilibiliDanmuRobot .
```

启动控制面（裸机示例）：

```bash
export BDR_WORKER_DRY_RUN=1

./BilibiliDanmuRobot api serve \
  --serve-addr 0.0.0.0:9876 \
  --api-token <token> \
  --data-dir /srv/bdr \
  --web-dir BilibiliDanmuRobot-app/frontend/dist-web
```

构建 Web 控制台：

```bash
pnpm -C BilibiliDanmuRobot-app/frontend install
pnpm -C BilibiliDanmuRobot-app/frontend build:web
```

GUI（Wails）注意：

- 默认 Go 构建不强依赖 `frontend/dist`。
- 如需发布时内嵌前端资源，可使用 build tag：`-tags embed_frontend`（需要先构建 `frontend/dist`）。
#### linux使用musl工具链编译musl全静态可执行文件指令
##### 以下以x64为例
```bash
# 指定编译工具链，可通过https://musl.cc/下载
export CC=/home/user/下载/x86_64-linux-musl-native/bin/gcc
export CXX=/home/user/下载/x86_64-linux-musl-native/bin/g++
export CFLAGS="-I/home/user/下载/x86_64-linux-musl-native/include"
export LDFLAGS="-I/home/user/下载/x86_64-linux-musl-native/lib -Wl,-Bstatic"

# 禁用 Cgo，避免引入动态库
export CGO_ENABLED=0                                      
export GOOS=linux
# 指定编译架构
export GOARCH=amd64

 # 获取构建依赖
 go mod download
 # 构建软件
 go build cli/bilidanmaku.go
```
### 鸣谢
- github.com/k-si/bilibili_live
