package behaviorprofile

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/template"

	"github.com/robfig/cron/v3"
)

var welcomeTimeKeys = map[string]struct{}{
	"midnight": {}, "earlymorning": {}, "morning": {}, "latemorning": {},
	"noon": {}, "afternoon": {}, "night": {},
}

// ValidateForRuntime rejects profiles that can be persisted but cannot work in
// the worker. The Store remains permissive so legacy profiles can still load.
func ValidateForRuntime(p *BehaviorProfile) error {
	if p == nil {
		return fmt.Errorf("话术档案不能为空")
	}
	if strings.TrimSpace(p.Name) == "" {
		return fmt.Errorf("档案名称不能为空")
	}
	if p.DanmuLen <= 0 {
		return fmt.Errorf("弹幕长度限制必须大于 0")
	}
	if strings.TrimSpace(p.EntryMsg) == "" {
		return fmt.Errorf("机器人入场消息不能为空；不发送时请填写 off")
	}

	welcomeEnabled := p.InteractWord || p.EntryEffect || p.WelcomeHighWealthy
	if welcomeEnabled && !hasNonBlank(p.WelcomeDanmu) {
		return fmt.Errorf("启用欢迎互动后，至少需要一条常规欢迎语")
	}
	if p.InteractWordByTime {
		enabledRules := 0
		seen := make(map[string]struct{})
		for _, item := range p.WelcomeDanmuByTime {
			key := strings.TrimSpace(item.Key)
			if _, ok := welcomeTimeKeys[key]; !ok {
				return fmt.Errorf("分时欢迎包含无法识别的时段 %q", item.Key)
			}
			if _, ok := seen[key]; ok {
				return fmt.Errorf("分时欢迎的时段 %q 重复", key)
			}
			seen[key] = struct{}{}
			if item.Enabled {
				enabledRules++
				if !hasNonBlank(item.Danmu) {
					return fmt.Errorf("已启用的分时欢迎 %q 至少需要一条欢迎语", key)
				}
			}
		}
		if enabledRules == 0 {
			return fmt.Errorf("启用分时欢迎后，至少需要一个已启用的时段")
		}
	}
	if (p.ThanksFocus || p.ThanksShare) && p.WelcomeUseAt && !hasNonBlank(p.FocusDanmu) {
		return fmt.Errorf("使用 @ 答谢关注或分享时，至少需要一条关注/分享附加话术")
	}
	if p.WelcomeSwitch {
		if len(p.WelcomeString) == 0 {
			return fmt.Errorf("启用指定用户欢迎后，至少需要一条 UID 与欢迎语映射")
		}
		for uid, message := range p.WelcomeString {
			if _, err := strconv.ParseInt(strings.TrimSpace(uid), 10, 64); err != nil {
				return fmt.Errorf("指定用户欢迎的键 %q 必须是用户 UID", uid)
			}
			if strings.TrimSpace(message) == "" {
				return fmt.Errorf("UID %s 的指定欢迎语不能为空", uid)
			}
		}
	}
	if p.KeywordReply {
		if len(p.KeywordReplyList) == 0 {
			return fmt.Errorf("启用关键词回复后，至少需要一条关键词与回复")
		}
		for keyword, reply := range p.KeywordReplyList {
			if strings.TrimSpace(keyword) == "" || strings.TrimSpace(reply) == "" {
				return fmt.Errorf("关键词和回复都不能为空")
			}
		}
	}
	if p.CronDanmu {
		if len(p.CronDanmuList) == 0 {
			return fmt.Errorf("启用定时弹幕后，至少需要一条定时规则")
		}
		parser := cron.NewParser(cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
		for index, item := range p.CronDanmuList {
			if _, err := parser.Parse(strings.TrimSpace(item.Cron)); err != nil {
				return fmt.Errorf("第 %d 条定时弹幕的 Cron 表达式错误: %v", index+1, err)
			}
			if !hasNonBlank(item.Danmu) {
				return fmt.Errorf("第 %d 条定时弹幕至少需要一条消息", index+1)
			}
		}
	}
	if p.DrawByLot && !hasNonBlank(p.DrawLotsList) {
		return fmt.Errorf("启用抽签后，至少需要一条抽签话术")
	}

	if p.ThanksGift {
		if p.ThanksGiftTimeout <= 0 || p.ThanksBlindBoxTimeout <= 0 {
			return fmt.Errorf("礼物和盲盒统计时间必须大于 0 秒")
		}
		if p.ThanksMinCost < 0 {
			return fmt.Errorf("礼物答谢最低价值不能小于 0")
		}
		data := struct {
			Username    string
			GiftSummary string
			TotalCost   int
		}{"观众", "1 个礼物", 100}
		for label, source := range map[string]string{
			"普通礼物答谢模板": p.ThanksGiftTemplate,
			"@ 礼物答谢模板": p.ThanksGiftAtTemplate,
			"大额礼物答谢模板": p.ThanksGiftBossTemplate,
		} {
			if strings.TrimSpace(source) == "" {
				continue
			}
			tmpl, err := template.New(label).Parse(source)
			if err == nil {
				err = tmpl.Execute(io.Discard, data)
			}
			if err != nil {
				return fmt.Errorf("%s格式错误: %v", label, err)
			}
		}
	}
	return nil
}

func hasNonBlank(values []string) bool {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return true
		}
	}
	return false
}
