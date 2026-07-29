package behaviorprofile

import (
	"strings"
	"testing"
)

func validRuntimeProfile() *BehaviorProfile {
	return &BehaviorProfile{
		Name:         "可用话术",
		DanmuLen:     40,
		EntryMsg:     "off",
		WelcomeDanmu: []string{"欢迎 {user}"},
	}
}

func TestValidateForRuntimeAcceptsWelcomeAndGiftTemplates(t *testing.T) {
	p := validRuntimeProfile()
	p.InteractWord = true
	p.ThanksGift = true
	p.ThanksGiftTimeout = 3
	p.ThanksBlindBoxTimeout = 6
	p.ThanksGiftTemplate = "感谢{{.Username}}的{{.GiftSummary}}，共{{.TotalCost}}电池"
	p.ThanksGiftAtTemplate = "感谢{{.GiftSummary}}"
	p.ThanksGiftBossTemplate = "感谢{{.Username}}老板"
	if err := ValidateForRuntime(p); err != nil {
		t.Fatalf("expected valid profile, got %v", err)
	}
}

func TestValidateForRuntimeRejectsSettingsThatCannotWork(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*BehaviorProfile)
		want   string
	}{
		{"welcome without scripts", func(p *BehaviorProfile) { p.InteractWord = true; p.WelcomeDanmu = nil }, "常规欢迎语"},
		{"unknown time period", func(p *BehaviorProfile) {
			p.InteractWordByTime = true
			p.WelcomeDanmuByTime = append(p.WelcomeDanmuByTime, struct {
				Enabled bool     `json:"enabled"`
				Key     string   `json:"key"`
				Random  bool     `json:"random"`
				Danmu   []string `json:"danmu"`
			}{true, "08:00-12:00", true, []string{"早上好"}})
		}, "无法识别的时段"},
		{"at follow without scripts", func(p *BehaviorProfile) { p.ThanksFocus = true; p.WelcomeUseAt = true }, "附加话术"},
		{"specific welcome username instead of uid", func(p *BehaviorProfile) {
			p.WelcomeSwitch = true
			p.WelcomeString = map[string]string{"alice": "欢迎"}
		}, "必须是用户 UID"},
		{"invalid gift template", func(p *BehaviorProfile) {
			p.ThanksGift = true
			p.ThanksGiftTimeout = 3
			p.ThanksBlindBoxTimeout = 6
			p.ThanksGiftTemplate = "{{.Username"
		}, "格式错误"},
		{"unknown gift variable", func(p *BehaviorProfile) {
			p.ThanksGift = true
			p.ThanksGiftTimeout = 3
			p.ThanksBlindBoxTimeout = 6
			p.ThanksGiftTemplate = "{{.GiftName}}"
		}, "格式错误"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := validRuntimeProfile()
			tt.mutate(p)
			err := ValidateForRuntime(p)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected error containing %q, got %v", tt.want, err)
			}
		})
	}
}
