# 三组分离配置：机器人话术档案（Behavior Profiles）

BDR 把配置拆成三组，按"引用组装"的方式协作：

| 组 | 含义 | 复用性 | 存储 |
|----|------|--------|------|
| 直播间配置（Room） | 房间身份与连接：`RoomId` / `WsServerUrl` / `DBPath` / `DBName` / 房间级覆盖 | 1:1，不复用 | 实例 YAML（`etc/instances/<roomId>.yaml`）+ 默认 `etc/` 配置 |
| 机器人话术档案（Behavior Profile） | 欢迎/互动、关键词回复、礼物答谢、定时弹幕、抽签签到等行为话术 | 高度可复用，多房间共享 | SQLite（`db/sqliteDataBase.db`，表 `behavior_profiles`） |
| AI 人设模板（AI Template） | AI 大脑：模型 / Key / 性格 prompt / 温度 / 记忆 / 限流 / fallback | 可复用 | SQLite（表 `ai_templates`） |

核心思路：直播间是"绑定中心"，一个房间引用一个话术档案 + 一个 AI 人设。话术与 AI 各自独立管理、跨房间复用，避免在每个房间里重复抄一遍行为配置。

## 运行时合并

worker 仍然消费一份扁平的 YAML（Core 的 `config.Config`），它是运行时编译产物，不是编辑入口。

启动实例时（`internal/runner/instance_manager.go` 的 `startWorker`）按顺序合并：

1. 默认配置 + 实例房间配置 → 得到基础 `cfg`（房间身份/连接/DB 等保留在这里）。
2. 若绑定了 AI 人设（`aiTemplateId != 0`），注入 `cfg.AI.*`。
3. 若绑定了话术档案（`behaviorProfileId != 0`），用档案字段覆盖 `cfg` 的全部行为字段（欢迎/关键词/礼物/定时等）。
4. 写出 `etc/instances/_runtime/<roomId>.yaml`，再由 worker 进程加载。

`_runtime/` 下的文件是临时产物，请勿手工编辑。

AI 是可选能力，不是 worker 的启动前置条件。未绑定模板或 `AI.Enabled: false` 时，欢迎、定时弹幕、礼物答谢等非 AI 功能照常运行。若历史索引引用的 AI 模板缺失、读取失败或主 Provider 为空，runner 会记录错误并仅禁用该 worker 的 AI，不会因此终止整个实例。Provider 名称由运行时注册表解析，不再由 YAML 解码器用固定枚举拦截；未知 Provider 会使 AI 子系统禁用，但不会阻断 worker 启动。

升级时，控制面会对保留房间 `517861` 执行一次幂等资源迁移。未绑定话术时，旧 YAML 中的欢迎、定时弹幕、礼物答谢、抽签等字段会完整复制到 `猴屁股话术（517861）` 并绑定；未绑定 AI 时，已启用的 AI v2 或显式 `RobotMode: ChatGPT/QingYunKe` 会迁移并绑定，否则只创建可编辑的 `猴屁股 AI（517861）` 人设模板。迁移只填补空绑定，不替换用户已经选择的模板。

## 在 Web 控制台操作

### 1. 创建话术档案

侧边栏「机器人话术档案 / Behavior Profiles」→「Create」。按分组（常规 / 关键词 / 机器人 / 欢迎 / 礼物答谢 / 定时 / 抽签签到）填写，保存后即生成一条可复用档案。

### 2. 绑定到直播间

进入「实例详情（InstanceDetail）」的「绑定关系（Bindings）」卡片，分别选择话术档案与 AI 人设，点击「保存绑定」。也可以在「新建实例向导」第 2 步「绑定」中一次选好。

绑定模型：一个房间实例 **最多** 绑定一个话术档案 + 一个 AI 人设（1:1，不支持多档叠加 / 覆盖层）。

不绑定（值为 `0` / "不使用话术档案"）是被允许的：房间沿用默认配置里的行为字段。这是有意为之，用于兼容仍使用内联配置的既有实例，而非疏漏。换言之，1:1 是“基数上限”，不是“必填约束”。

绑定时会做存在性校验：若 `aiTemplateId` / `behaviorProfileId` 非 0 但指向不存在的记录，创建 / 更新实例的接口会在绑定时直接返回 `400`（而非等到 worker 启动才失败）。值为 `0` 表示不绑定，跳过校验。

### 3. 删除限制

若某话术档案仍被实例引用，`DELETE /api/behavior/profiles/{id}` 返回 `409`，响应 `data.roomIds` 会列出引用它的房间。先解除绑定再删除。

## API

详见 `docs/api/control-plane.md` 的「Behavior Profiles」小节：

- `GET /api/behavior/profiles`
- `POST /api/behavior/profiles`
- `GET /api/behavior/profiles/{id}`
- `PUT /api/behavior/profiles/{id}`
- `DELETE /api/behavior/profiles/{id}`（被引用时 409）

实例索引（`etc/instances/index.json`）中每条记录新增 `behaviorProfileId` 字段，与既有 `aiTemplateId` 并列。
