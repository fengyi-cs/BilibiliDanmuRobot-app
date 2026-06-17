// Frontend fallback defaults for instance config.
//
// Source of truth at runtime: Core's `config.Config` defaults (loaded via
// `getDefaultConfig()` from `/api/config/default`). The values below are only
// used before that response arrives, or when a field is missing from a
// loaded JSON config.
//
// Keep this file in sync with the Go `default=...` tags in
// `BilibiliDanmuRobot-Core/config/config.go`.

/**
 * Default upper bound for a single outgoing danmu (in runes/characters).
 *
 * B 站普通账号 web 弹幕输入框现在默认 40 字（早期是 20）。`/msg/send` 客户端
 * 不做长度校验，超长由服务端拒掉。Core 会按此值把超长消息切成多条发出。
 *
 * Mirrors `Config.DanmuLen` in `BilibiliDanmuRobot-Core/config/config.go`.
 */
export const DEFAULT_DANMU_LEN = 40;
