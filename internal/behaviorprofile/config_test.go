package behaviorprofile

import (
	"reflect"
	"testing"

	"github.com/xbclub/BilibiliDanmuRobot-Core/config"
)

func TestWelcomeAndGiftSettingsRoundTripThroughRuntimeConfig(t *testing.T) {
	source := config.Config{
		RoomId:                  123,
		DanmuLen:                40,
		EntryMsg:                "off",
		InteractWord:            true,
		WelcomeUseAt:            true,
		WelcomeDanmu:            []string{"欢迎 {user}", "{user} 来啦"},
		InteractWordByTime:      true,
		EntryEffect:             true,
		WelcomeHighWealthy:      true,
		WelcomeHighWealthyLevel: 20,
		ThanksFocus:             true,
		ThanksShare:             true,
		FocusDanmu:              []string{"谢谢关注"},
		WelcomeSwitch:           true,
		WelcomeString:           map[string]string{"12345": "欢迎回来"},
		WelcomeBlacklistWide:    []string{"广告"},
		WelcomeBlacklist:        []string{"机器人"},
		ThanksGift:              true,
		ThanksGiftTimeout:       3,
		ThanksBlindBoxTimeout:   6,
		ThanksMinCost:           10,
		BlindBoxProfitLossStat:  true,
		ThanksGiftUseAt:         true,
		ThanksGiftTemplate:      "感谢{{.Username}}的{{.GiftSummary}}",
		ThanksGiftAtTemplate:    "感谢{{.GiftSummary}}",
		ThanksGiftBossTemplate:  "感谢{{.Username}}老板",
	}
	source.WelcomeDanmuByTime = append(source.WelcomeDanmuByTime, struct {
		Enabled bool     `json:",optional"`
		Key     string   `json:",optional"`
		Random  bool     `json:",default=false"`
		Danmu   []string `json:",optional"`
	}{true, "morning", true, []string{"早上好 {user}"}})

	profile := FromConfig("完整互动", source)
	if err := ValidateForRuntime(profile); err != nil {
		t.Fatalf("profile generated from config should be usable: %v", err)
	}

	target := config.Config{RoomId: 999}
	ApplyToConfig(&target, profile)
	if target.RoomId != 999 {
		t.Fatalf("room-only config must be preserved, got room %d", target.RoomId)
	}
	if !reflect.DeepEqual(target.WelcomeDanmu, source.WelcomeDanmu) ||
		!reflect.DeepEqual(target.WelcomeDanmuByTime, source.WelcomeDanmuByTime) ||
		!reflect.DeepEqual(target.WelcomeString, source.WelcomeString) {
		t.Fatalf("welcome settings did not reach runtime config: %+v", target)
	}
	if !target.ThanksGift || !target.ThanksGiftUseAt ||
		target.ThanksGiftTemplate != source.ThanksGiftTemplate ||
		target.ThanksGiftAtTemplate != source.ThanksGiftAtTemplate ||
		target.ThanksGiftBossTemplate != source.ThanksGiftBossTemplate {
		t.Fatalf("gift settings did not reach runtime config: %+v", target)
	}
}
