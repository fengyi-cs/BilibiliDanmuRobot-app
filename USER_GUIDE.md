# 🎯 BilibiliDanmuRobot 应用指南

> **B站直播弹幕机器人 - 完整使用手册**  
> 作者: 小码酱 | 最后更新: 2026-01-08

---

## 📋 目录

- [项目简介](#项目简介)
- [快速开始](#快速开始)
  - [方式一: GUI桌面版 (推荐)](#方式一-gui桌面版-推荐)
  - [方式二: CLI命令行版](#方式二-cli命令行版)
  - [方式三: Docker容器版](#方式三-docker容器版)
- [初次使用配置](#初次使用配置)
- [功能详解](#功能详解)
- [更新升级](#更新升级)
- [开发调试](#开发调试)
- [常见问题](#常见问题)

---

## 🎈 项目简介

**BilibiliDanmuRobot** 是一款功能强大的B站直播弹幕自动化工具，支持：

### ✨ 核心功能
- ✅ **智能欢迎** - 普通用户/舰长/荣耀等级/分时段/指定用户/黑名单
- ✅ **AI机器人** - ChatGPT/青云客API，智能对话
- ✅ **礼物感谢** - 延迟统计/盲盒盈亏计算
- ✅ **定时弹幕** - 秒级精度Cron任务
- ✅ **关注/分享感谢** - 自动答谢互动
- ✅ **PK提醒** - 输出对手信息/串门识别
- ✅ **签到统计** - 用户签到数据记录
- ✅ **关键词回复** - 自定义关键词自动回复
- ✅ **抽签功能** - 自定义签文随机抽取

### 🏗️ 架构特点
- **双仓库分层** - 核心库(Go) + GUI应用(Wails + Vue3)
- **跨平台支持** - Windows/Linux/macOS
- **热重载配置** - 修改配置立即生效
- **自动监测开播** - 无需手动启动

---

## 🚀 快速开始

### 方式一: GUI桌面版 (推荐)

#### 1️⃣ 下载安装

**获取最新版本：**
```bash
# 访问 GitHub Releases 页面
https://github.com/fengyi-cs/BilibiliDanmuRobot-app/releases

# 根据系统选择对应版本下载：
# Windows: GUI-BilibiliDanmuRobot_Windows_x86_64_v*.zip
# macOS Intel: GUI-BilibiliDanmuRobot_Darwin_x86_64_v*.tar.gz
# macOS ARM: GUI-BilibiliDanmuRobot_Darwin_arm64_v*.tar.gz
# Linux: GUI-BilibiliDanmuRobot_Linux_x86_64_v*.tar.gz
```

**解压并运行：**
```bash
# Windows
解压后双击 GUI-BilibiliDanmuRobot.exe

# macOS/Linux
tar -xzf GUI-BilibiliDanmuRobot_*.tar.gz
./GUI-BilibiliDanmuRobot

# macOS可能需要授权
chmod +x GUI-BilibiliDanmuRobot
```

#### 2️⃣ 登录账号

1. **启动应用**，自动打开登录页面
2. **扫描二维码**，使用哔哩哔哩APP扫码登录
3. **等待验证**，前端每5秒自动轮询登录状态
4. **登录成功**，自动跳转到配置主页

> 💡 **提示**：Cookie会保存到 `token/bili_token.txt` 和 `token/bili_token.json`，下次启动自动登录

#### 3️⃣ 基础配置

进入配置主页后，需要填写以下必填项：

```yaml
直播间号: 你的直播间房间号 (必填，不是UID)
可发送弹幕长度: 20 (默认值，B站限制)
进入直播间消息: 自定义机器人上线提示
下播感谢: 自定义下播感谢语
```

**如何获取直播间号：**
```
方法1: 打开直播间，地址栏 https://live.bilibili.com/517861 
       其中 517861 就是房间号

方法2: 点击主页"我要开播"，显示的房间号
```

#### 4️⃣ 启动机器人

1. **保存配置** → 点击配置页底部"保存"按钮
2. **等待重载** → 程序自动重载配置
3. **自动监测** → 机器人每10秒检测直播间状态
4. **开播自动启动** → 检测到开播后自动连接WebSocket

> ✅ **状态指示**：前端会显示"运行中"/"已停止"状态

---

### 方式二: CLI命令行版

#### 1️⃣ 下载安装

```bash
# 下载CLI版本
# Windows: BilibiliDanmuRobot_Windows_x86_64_v*.zip
# Linux: BilibiliDanmuRobot_Linux_x86_64_v*.tar.gz
# macOS: BilibiliDanmuRobot_Darwin_x86_64_v*.tar.gz

# 解压
# Windows
unzip BilibiliDanmuRobot_Windows_x86_64_v*.zip

# Linux/macOS
tar -xzf BilibiliDanmuRobot_*.tar.gz
```

#### 2️⃣ 配置文件

```bash
# 编辑配置文件
vim etc/bilidanmaku-api.yaml

# 必填项
RoomId: 你的直播间号
DanmuLen: 20
TalkRobotCmd: "机器人触发词"
```

#### 3️⃣ 首次登录

```bash
# 运行程序
./BilibiliDanmuRobot  # Linux/macOS
BilibiliDanmuRobot.exe  # Windows

# 会自动生成二维码图片: login.jpg
# 使用B站APP扫码登录

# 登录成功后，Cookie保存到 token/ 目录
```

#### 4️⃣ 后台运行

**Linux/macOS:**
```bash
# 使用 nohup 后台运行
nohup ./BilibiliDanmuRobot > output.log 2>&1 &

# 查看日志
tail -f output.log
```

**Windows:**
```powershell
# 使用Windows服务或任务计划程序
# 或者直接使用GUI版本
```

---

### 方式三: Docker容器版

#### 1️⃣ 拉取镜像

```bash
docker pull ghcr.io/fengyi-cs/bilibili-danmu-robot:latest
```

#### 2️⃣ 准备配置

```bash
# 创建配置目录
mkdir -p /path/to/your/config/etc

# 下载默认配置文件
cp ./etc/bilidanmaku-api.yaml /path/to/your/config/etc/bilidanmaku-api.yaml

# 编辑配置文件
vim /path/to/your/config/etc/bilidanmaku-api.yaml
```

#### 3️⃣ 启动容器

```bash
docker run -itd \
  --name bilibilidanmurobot \
  --restart=always \
  -v /path/to/your/config:/app/data \
ghcr.io/fengyi-cs/bilibili-danmu-robot:latest
```

#### 4️⃣ 扫码登录

```bash
# 查看容器日志，找到二维码链接
docker logs bilibilidanmurobot

# 或者进入容器查看二维码图片
docker exec -it bilibilidanmurobot ls /app/token/
```

#### 5️⃣ 容器管理

```bash
# 查看日志
docker logs -f bilibilidanmurobot

# 停止容器
docker stop bilibilidanmurobot

# 重启容器
docker restart bilibilidanmurobot

# 删除容器
docker rm -f bilibilidanmurobot
```

---

## ⚙️ 初次使用配置

### 📝 配置文件说明

配置文件位置：`etc/bilidanmaku-api.yaml`

#### 基础配置

```yaml
# 直播间号 (必填)
RoomId: 517861

# 弹幕长度限制
DanmuLen: 20

# 进入直播间消息
EntryMsg: "机器人上线啦~"

# 下播公告
GoodbyeInfo: "下播啦~ 感谢大家的陪伴~ 下次见哦~"
```

#### 欢迎弹幕配置

```yaml
# 欢迎弹幕开关
InteractWord: true

# 普通欢迎语列表 (随机发送)
WelcomeDanmu:
  - "欢迎 {user}, 你来啦~"
  - "{user}轻飘飘进来了，我看见啦~"

# 分时段欢迎 (凌晨/早晨/上午/中午/下午/晚上/午夜)
InteractWordByTime: true
WelcomeDanmuByTime:
  - Enabled: true
    Key: "morning"
    Random: true
    Danmu:
      - "{user}早呀~今天也要开心哦"
      - "早安 {user}, 起床啦~"

# 指定用户欢迎
WelcomeString:
  123456: "欢迎大佬 xxx 驾到~"
  789012: "欢迎老板回来~"

# 黑名单 (不欢迎)
WelcomeBlacklist:
  - "机器人"
  - "测试"

# 模糊匹配黑名单
WelcomeBlacklistWide:
  - "朲芞"
  - "朲気"
```

#### AI机器人配置

```yaml
# 机器人昵称
RobotName: "小助手"

# 触发关键词
TalkRobotCmd: "小助手"

# 模糊匹配 (true: "小助手你好"也能触发)
FuzzyMatchCmd: true

# 机器人模式 (QingYunKe 或 ChatGPT)
RobotMode: ChatGPT

# ChatGPT配置
ChatGPT:
  APIToken: "sk-xxxxxxxxxxxxxxx"
  APIUrl: "https://api.openai.com/v1"
  Prompt: "你是一个直播间助手..."
  Limit: true  # 限制回复长度在20字符内
```

**青云客模式 (免费)：**
```yaml
RobotMode: QingYunKe
# 无需额外配置
```

#### 礼物感谢配置

```yaml
# 礼物感谢开关
ThanksGift: true

# 感谢延迟 (秒) - 避免刷屏
ThanksGiftTimeout: 3

# 盲盒统计
BlindBoxStat: true
```

#### 定时弹幕配置

```yaml
# 定时弹幕开关
CronDanmu: true

# 定时任务列表
CronDanmuList:
  # 每2分钟发送一次
  - Cron: "*/2 * * * *"
    Random: true  # 随机发送列表中的一条
    Danmu:
      - "喜欢主播请关注~"
      - "点点关注不迷路~"
  
  # 每30秒发送一次
  - Cron: "30 * * * * *"
    Random: false  # 顺序发送
    Danmu:
      - "定时提醒消息1"
      - "定时提醒消息2"
```

**Cron表达式说明：**
```
格式: 分 时 日 月 星期 (5项)
或: 秒 分 时 日 月 星期 (6项，支持秒级)

示例:
*/1 * * * *     每1分钟
0 */2 * * *     每2小时整点
30 10 * * *     每天10:30
*/30 * * * * *  每30秒 (6项格式)
```

#### 其他功能配置

```yaml
# 关注感谢
ThanksFocus: true
FocusDanmu:
  - "感谢关注~"
  - "谢谢支持~"

# 分享感谢
ThanksShare: true

# PK提醒
PKNotice: true

# 签到功能
SignInEnable: true

# 抽签功能
DrawByLot: true
DrawLotsList:
  - "🍀大吉：今天运气爆棚！"
  - "💀大凶：今天低调点好..."

# 关键词回复
KeywordReply: true
KeywordReplyList:
  "主播几岁": "主播今年18岁~"
  "直播时间": "每晚8点准时开播哦~"

# 数据库配置
DBPath: "./db"
DBName: "sqliteDataBase.db"
```

---

## 🎮 功能详解

### 1️⃣ 欢迎弹幕系统

**支持多种欢迎模式：**

```yaml
# 普通模式：随机欢迎
WelcomeDanmu:
  - "欢迎 {user}~"

# 分时段模式：根据时间段自动切换
InteractWordByTime: true
凌晨 (2:00-5:00)   → earlymorning
早晨 (5:00-9:00)   → morning
上午 (9:00-11:00)  → latemorning
中午 (11:00-14:00) → noon
下午 (14:00-20:00) → afternoon
晚上 (20:00-00:00) → night
午夜 (00:00-2:00)  → midnight

# 指定用户模式：VIP专属欢迎
WelcomeString:
  123456: "欢迎大佬~"

# 荣耀等级模式：高等级用户特殊欢迎
WelcomeHighWealthy: true
WelcomeHighWealthyLevel: 20  # 等级≥20触发

# 黑名单模式：过滤不欢迎用户
WelcomeBlacklist:        # 完全匹配
  - "某用户"
WelcomeBlacklistWide:    # 模糊匹配
  - "关键词"
```

### 2️⃣ AI机器人系统

**支持两种AI接口：**

#### 🤖 青云客 (免费)
```yaml
RobotMode: QingYunKe
TalkRobotCmd: "小助手"
```

**触发方式：**
```
观众: @小助手 今天天气怎么样
机器人: 今天天气晴朗，适合出门哦~
```

#### 🧠 ChatGPT (强大)
```yaml
RobotMode: ChatGPT
ChatGPT:
  APIToken: "sk-xxxxxx"
  APIUrl: "https://api.openai.com/v1"
  Prompt: |
    你是一个直播间弹幕助手，名字叫【猴屁股】。
    你的职责是：
    - 回答观众问题
    - 活跃直播间气氛
    - 偶尔吐槽主播
    回复风格要简短活泼，单句不超过20字。
  Limit: true  # 强制限制回复长度
```

**Prompt设计技巧：**
- 明确角色定位（助手/吐槽/卖萌）
- 限制回复长度（弹幕限制20字符）
- 设置禁止话题（避免敏感内容）
- 增加互动性（提问/颜文字/表情）

### 3️⃣ 礼物感谢系统

**延迟统计机制：**

```yaml
ThanksGift: true
ThanksGiftTimeout: 3  # 3秒内的礼物合并感谢
```

**工作流程：**
```
时间0秒: 用户A送礼物 x1 → 加入队列
时间1秒: 用户A送礼物 x2 → 累加数量
时间2秒: 用户B送礼物 x1 → 加入队列
时间3秒: 触发感谢 → "感谢用户A的礼物x3, 感谢用户B的礼物x1"
```

**盲盒统计：**
```yaml
BlindBoxStat: true
# 自动记录盲盒开箱结果，统计盈亏
```

### 4️⃣ 定时弹幕系统

**支持秒级精度：**

```yaml
CronDanmuList:
  # 普通定时 (每2分钟)
  - Cron: "*/2 * * * *"
    Random: true
    Danmu:
      - "消息1"
      - "消息2"
  
  # 秒级定时 (每30秒)
  - Cron: "30 * * * * *"  # 注意是6项格式
    Random: false
    Danmu:
      - "30秒提醒"
```

**常用Cron表达式：**
```bash
# 每分钟
*/1 * * * *

# 每5分钟
*/5 * * * *

# 每小时整点
0 * * * *

# 每天早上10点
0 10 * * *

# 每30秒 (6项格式)
*/30 * * * * *

# 每分钟的第15秒 (6项格式)
15 * * * * *
```

### 5️⃣ 签到 & 抽签系统

**签到功能：**
```yaml
SignInEnable: true
DBPath: "./db"
DBName: "sqliteDataBase.db"
```

**触发方式：**
```
观众发送: 签到
机器人回复: xxx 今日签到成功！已连续签到X天
```

**抽签功能：**
```yaml
DrawByLot: true
DrawLotsList:
  - "🍀大吉：运气爆棚！"
  - "📉小凶：今天低调点..."
```

**触发方式：**
```
观众发送: 抽签 / 抽奖 / 运势
机器人回复: (随机返回签文)
```

### 6️⃣ 关键词回复

**配置示例：**
```yaml
KeywordReply: true
KeywordReplyList:
  "主播几岁": "主播今年18岁~"
  "直播时间": "每晚8点准时开播"
  "联系方式": "关注主页查看哦~"
  "点歌": "暂不支持点歌功能"
```

**匹配逻辑：**
- 精确匹配关键词
- 区分大小写
- 支持中英文

---

## 🔄 更新升级

### GUI版本 (自动更新)

```
1. 应用内会自动检测更新
2. 点击"检查更新"按钮
3. 如有新版本，下载 upgrader.exe
4. 自动重启并完成升级
```

**更新来源：**
```
https://github.com/fengyi-cs/BilibiliDanmuRobot-app/releases
```

**私有仓库提示：**
如果仓库为私有，请在运行环境中设置 `GITHUB_TOKEN`，否则无法检查或下载更新。

### CLI版本 (手动更新)

```bash
# 1. 下载最新版本
wget https://github.com/fengyi-cs/BilibiliDanmuRobot-app/releases/download/v1.x.x/xxx.tar.gz

# 2. 备份配置文件
cp -r etc/ etc.backup/
cp -r token/ token.backup/
cp -r db/ db.backup/

# 3. 解压新版本
tar -xzf xxx.tar.gz

# 4. 恢复配置文件
cp -r etc.backup/* etc/
cp -r token.backup/* token/
cp -r db.backup/* db/

# 5. 重新启动
./BilibiliDanmuRobot
```

### Docker版本

```bash
# 1. 停止容器
docker stop bilibilidanmurobot

# 2. 删除旧容器
docker rm bilibilidanmurobot

# 3. 拉取最新镜像
docker pull ghcr.io/fengyi-cs/bilibili-danmu-robot:latest

# 4. 重新启动 (配置文件自动保留)
docker run -itd \
  --name bilibilidanmurobot \
  --restart=always \
  -v /path/to/your/config:/app/data \
ghcr.io/fengyi-cs/bilibili-danmu-robot:latest
```

---

## 🛠️ 开发调试

### 环境要求

```yaml
Go版本: 1.24+
Node.js版本: 18+
包管理器: pnpm
Wails CLI: 2.11.0+
```

### 核心库开发

```bash
# 进入核心库目录
cd BilibiliDanmuRobot-Core

# 安装依赖
go mod tidy

# 运行测试
go run test/test.go

# 编译
go build -o core.so
```

### GUI应用开发

```bash
# 进入应用目录
cd BilibiliDanmuRobot

# 安装Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest

# 安装前端依赖
cd frontend
pnpm install
cd ..

# 构建前端（生成 dist）
cd frontend
pnpm build
cd ..

# 开发模式 (热重载)
wails dev

# 构建生产版本
wails build
```

### CLI应用开发

```bash
cd BilibiliDanmuRobot/cli

# 安装依赖
go mod download

# 运行
go run bilidanmaku.go

# 编译
go build -o BilibiliDanmuRobot bilidanmaku.go
```

### 跨平台编译

**Windows (在Linux/macOS上):**
```bash
GOOS=windows GOARCH=amd64 go build -o BilibiliDanmuRobot.exe
```

**Linux (在Windows/macOS上):**
```bash
GOOS=linux GOARCH=amd64 go build -o BilibiliDanmuRobot
```

**macOS (在其他系统上):**
```bash
GOOS=darwin GOARCH=amd64 go build -o BilibiliDanmuRobot
GOOS=darwin GOARCH=arm64 go build -o BilibiliDanmuRobot  # M1/M2芯片
```

### 静态编译 (Linux)

```bash
# 使用musl工具链
export CC=/path/to/x86_64-linux-musl-native/bin/gcc
export CXX=/path/to/x86_64-linux-musl-native/bin/g++
export CGO_ENABLED=0
export GOOS=linux
export GOARCH=amd64

go build -ldflags "-s -w" -o BilibiliDanmuRobot
```

---

## ❓ 常见问题

### Q1: 登录二维码过期怎么办？

**A:** 
- GUI版: 点击"点击刷新验证码"按钮
- CLI版: 重新运行程序生成新二维码

### Q2: Cookie失效了怎么办？

**A:**
```bash
# 删除旧Cookie
rm token/bili_token.txt
rm token/bili_token.json

# 重新启动程序，扫码登录
```

### Q3: 配置修改后不生效？

**A:**
- GUI版: 点击"保存"按钮后会自动重载
- CLI版: 重启程序
- Docker版: 重启容器

### Q4: 为什么弹幕没有发送？

**检查清单：**
1. 确认直播间已开播
2. 确认对应功能开关已开启
3. 查看日志是否有错误信息
4. 确认Cookie是否有效

### Q5: ChatGPT配置后不工作？

**排查步骤：**
1. 检查 `APIToken` 是否正确
2. 检查 `APIUrl` 是否可访问
3. 查看日志中的API错误信息
4. 尝试切换为青云客模式测试

### Q6: 定时弹幕不执行？

**检查：**
1. `CronDanmu` 开关是否为 `true`
2. Cron表达式是否正确
3. 是否已开播 (部分功能仅开播时执行)

### Q7: GUI版本无法启动？

**Windows:**
```powershell
# 检查是否缺少运行库
# 下载安装 VC++ Redistributable
https://aka.ms/vs/17/release/vc_redist.x64.exe
```

**macOS:**
```bash
# 如果提示"已损坏"
sudo spctl --master-disable
xattr -cr GUI-BilibiliDanmuRobot.app
```

**Linux:**
```bash
# 确认可执行权限
chmod +x GUI-BilibiliDanmuRobot

# 检查依赖
ldd GUI-BilibiliDanmuRobot
```

### Q8: Docker容器启动失败？

**检查：**
```bash
# 查看详细日志
docker logs bilibilidanmurobot

# 检查配置文件路径
ls -la /path/to/your/config/etc/

# 检查配置文件权限
chmod 644 /path/to/your/config/etc/bilidanmaku-api.yaml
```

### Q9: 如何备份数据？

**需要备份的文件：**
```bash
# 配置文件
etc/bilidanmaku-api.yaml

# 登录凭证
token/bili_token.txt
token/bili_token.json

# 数据库 (签到/统计数据)
db/sqliteDataBase.db

# 日志 (可选)
logs/
```

**备份命令：**
```bash
# 打包备份
tar -czf backup_$(date +%Y%m%d).tar.gz etc/ token/ db/

# 恢复备份
tar -xzf backup_20260108.tar.gz
```

### Q10: 如何查看日志？

**GUI版本：**
```
日志位置: logs/{直播间号}/
日志文件: access.log, error.log, stat.log
```

**CLI版本：**
```bash
# 实时查看
tail -f logs/{直播间号}/access.log

# 查看错误日志
tail -f logs/{直播间号}/error.log
```

**Docker版本：**
```bash
# 容器日志
docker logs -f bilibilidanmurobot

# 进入容器查看文件日志
docker exec -it bilibilidanmurobot sh
cd /app/logs
tail -f */access.log
```

---

## 📞 技术支持

- **GitHub Issues**: https://github.com/fengyi-cs/BilibiliDanmuRobot-app/issues
- **官方文档**: https://www.yuque.com/yuqueyonghu3xsgin/igligh/rpr4oslh4nwt2pwv
- **项目地址**: https://github.com/fengyi-cs/BilibiliDanmuRobot-app

---

## 🙏 鸣谢

- 核心项目: [k-si/bilibili_live](https://github.com/k-si/bilibili_live)
- 弹幕协议: [Akegarasu/blivedm-go](https://github.com/Akegarasu/blivedm-go)
- GUI框架: [Wails](https://wails.io/)
- 前端模板: [pure-admin-thin](https://github.com/pure-admin/pure-admin-thin)

---

## 📜 开源协议

本项目采用 **MIT License** 开源协议

**本项目永久免费！**

---

**祝使用愉快！** 🎉

*最后更新: 2026-01-08 by 小码酱 ✨*
