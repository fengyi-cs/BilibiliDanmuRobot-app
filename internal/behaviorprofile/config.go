package behaviorprofile

import (
	"strings"

	"github.com/xbclub/BilibiliDanmuRobot-Core/config"
)

var configFieldNames = map[string]struct{}{
	"danmulen": {}, "entrymsg": {}, "pknotice": {}, "showblockmsg": {}, "goodbyeinfo": {},
	"keywordreply": {}, "keywordreplylist": {}, "talkrobotcmd": {}, "fuzzymatchcmd": {}, "robotname": {},
	"interactword": {}, "welcomeuseat": {}, "welcomedanmu": {}, "interactwordbytime": {}, "welcomedanmubytime": {},
	"entryeffect": {}, "welcomehighwealthy": {}, "welcomehighwealthylevel": {}, "thanksfocus": {}, "thanksshare": {},
	"interactself": {}, "interactanchor": {}, "focusdanmu": {}, "welcomeswitch": {}, "welcomestring": {},
	"welcomeblacklistwide": {}, "welcomeblacklist": {}, "thanksgift": {}, "thanksgifttimeout": {},
	"thanksblindboxtimeout": {}, "thanksmincost": {}, "blindboxprofitlossstat": {}, "thanksgiftuseat": {},
	"thanksgifttemplate": {}, "thanksgiftattemplate": {}, "thanksgiftbosstemplate": {}, "crondanmu": {},
	"crondanmulist": {}, "drawbylot": {}, "drawlotslist": {}, "signinenable": {}, "danmucntenable": {},
	"blindboxstat": {},
}

// IsConfigField reports whether a top-level worker config field is owned by a
// behavior profile. Matching is case-insensitive because config files are
// historically permissive about key casing.
func IsConfigField(name string) bool {
	_, ok := configFieldNames[strings.ToLower(strings.TrimSpace(name))]
	return ok
}

// StripConfigFields removes behavior-profile-owned fields from a room config.
// A bound profile is the only persisted source for these values.
func StripConfigFields(values map[string]any) {
	for key := range values {
		if IsConfigField(key) {
			delete(values, key)
		}
	}
}

// FromConfig copies every reusable behavior field from a worker config into a
// behavior profile. Room identity, persistence, logging, and AI settings are
// intentionally excluded.
func FromConfig(name string, cfg config.Config) *BehaviorProfile {
	profile := &BehaviorProfile{
		Name:                    name,
		DanmuLen:                cfg.DanmuLen,
		EntryMsg:                cfg.EntryMsg,
		PKNotice:                cfg.PKNotice,
		ShowBlockMsg:            cfg.ShowBlockMsg,
		GoodbyeInfo:             cfg.GoodbyeInfo,
		KeywordReply:            cfg.KeywordReply,
		KeywordReplyList:        cfg.KeywordReplyList,
		TalkRobotCmd:            cfg.TalkRobotCmd,
		FuzzyMatchCmd:           cfg.FuzzyMatchCmd,
		RobotName:               cfg.RobotName,
		InteractWord:            cfg.InteractWord,
		WelcomeUseAt:            cfg.WelcomeUseAt,
		WelcomeDanmu:            cfg.WelcomeDanmu,
		InteractWordByTime:      cfg.InteractWordByTime,
		EntryEffect:             cfg.EntryEffect,
		WelcomeHighWealthy:      cfg.WelcomeHighWealthy,
		WelcomeHighWealthyLevel: cfg.WelcomeHighWealthyLevel,
		ThanksFocus:             cfg.ThanksFocus,
		ThanksShare:             cfg.ThanksShare,
		InteractSelf:            cfg.InteractSelf,
		InteractAnchor:          cfg.InteractAnchor,
		FocusDanmu:              cfg.FocusDanmu,
		WelcomeSwitch:           cfg.WelcomeSwitch,
		WelcomeString:           cfg.WelcomeString,
		WelcomeBlacklistWide:    cfg.WelcomeBlacklistWide,
		WelcomeBlacklist:        cfg.WelcomeBlacklist,
		ThanksGift:              cfg.ThanksGift,
		ThanksGiftTimeout:       cfg.ThanksGiftTimeout,
		ThanksBlindBoxTimeout:   cfg.ThanksBlindBoxTimeout,
		ThanksMinCost:           cfg.ThanksMinCost,
		BlindBoxProfitLossStat:  cfg.BlindBoxProfitLossStat,
		ThanksGiftUseAt:         cfg.ThanksGiftUseAt,
		ThanksGiftTemplate:      cfg.ThanksGiftTemplate,
		ThanksGiftAtTemplate:    cfg.ThanksGiftAtTemplate,
		ThanksGiftBossTemplate:  cfg.ThanksGiftBossTemplate,
		CronDanmu:               cfg.CronDanmu,
		DrawByLot:               cfg.DrawByLot,
		DrawLotsList:            cfg.DrawLotsList,
		SignInEnable:            cfg.SignInEnable,
		DanmuCntEnable:          cfg.DanmuCntEnable,
		BlindBoxStat:            cfg.BlindBoxStat,
	}
	for _, item := range cfg.WelcomeDanmuByTime {
		profile.WelcomeDanmuByTime = append(profile.WelcomeDanmuByTime, struct {
			Enabled bool     `json:"enabled"`
			Key     string   `json:"key"`
			Random  bool     `json:"random"`
			Danmu   []string `json:"danmu"`
		}(item))
	}
	for _, item := range cfg.CronDanmuList {
		profile.CronDanmuList = append(profile.CronDanmuList, CronDanmuItem{
			Cron:   item.Cron,
			Random: item.Random,
			Danmu:  item.Danmu,
		})
	}
	return profile
}

// ApplyToConfig makes a behavior profile the source of truth for every
// reusable behavior field in a worker config.
func ApplyToConfig(cfg *config.Config, profile *BehaviorProfile) {
	if cfg == nil || profile == nil {
		return
	}

	cfg.DanmuLen = profile.DanmuLen
	cfg.EntryMsg = profile.EntryMsg
	cfg.PKNotice = profile.PKNotice
	cfg.ShowBlockMsg = profile.ShowBlockMsg
	cfg.GoodbyeInfo = profile.GoodbyeInfo
	cfg.KeywordReply = profile.KeywordReply
	cfg.KeywordReplyList = profile.KeywordReplyList
	cfg.TalkRobotCmd = profile.TalkRobotCmd
	cfg.FuzzyMatchCmd = profile.FuzzyMatchCmd
	cfg.RobotName = profile.RobotName
	cfg.InteractWord = profile.InteractWord
	cfg.WelcomeUseAt = profile.WelcomeUseAt
	cfg.WelcomeDanmu = profile.WelcomeDanmu
	cfg.InteractWordByTime = profile.InteractWordByTime
	cfg.WelcomeDanmuByTime = nil
	for _, item := range profile.WelcomeDanmuByTime {
		cfg.WelcomeDanmuByTime = append(cfg.WelcomeDanmuByTime, struct {
			Enabled bool     `json:",optional"`
			Key     string   `json:",optional"`
			Random  bool     `json:",default=false"`
			Danmu   []string `json:",optional"`
		}(item))
	}
	cfg.EntryEffect = profile.EntryEffect
	cfg.WelcomeHighWealthy = profile.WelcomeHighWealthy
	cfg.WelcomeHighWealthyLevel = profile.WelcomeHighWealthyLevel
	cfg.ThanksFocus = profile.ThanksFocus
	cfg.ThanksShare = profile.ThanksShare
	cfg.InteractSelf = profile.InteractSelf
	cfg.InteractAnchor = profile.InteractAnchor
	cfg.FocusDanmu = profile.FocusDanmu
	cfg.WelcomeSwitch = profile.WelcomeSwitch
	cfg.WelcomeString = profile.WelcomeString
	cfg.WelcomeBlacklistWide = profile.WelcomeBlacklistWide
	cfg.WelcomeBlacklist = profile.WelcomeBlacklist
	cfg.ThanksGift = profile.ThanksGift
	cfg.ThanksGiftTimeout = profile.ThanksGiftTimeout
	cfg.ThanksBlindBoxTimeout = profile.ThanksBlindBoxTimeout
	cfg.ThanksMinCost = profile.ThanksMinCost
	cfg.BlindBoxProfitLossStat = profile.BlindBoxProfitLossStat
	cfg.ThanksGiftUseAt = profile.ThanksGiftUseAt
	cfg.ThanksGiftTemplate = profile.ThanksGiftTemplate
	cfg.ThanksGiftAtTemplate = profile.ThanksGiftAtTemplate
	cfg.ThanksGiftBossTemplate = profile.ThanksGiftBossTemplate
	cfg.CronDanmu = profile.CronDanmu
	cfg.CronDanmuList = nil
	for _, item := range profile.CronDanmuList {
		cfg.CronDanmuList = append(cfg.CronDanmuList, config.CronDanmuList{
			Cron:   item.Cron,
			Random: item.Random,
			Danmu:  item.Danmu,
		})
	}
	cfg.DrawByLot = profile.DrawByLot
	cfg.DrawLotsList = profile.DrawLotsList
	cfg.SignInEnable = profile.SignInEnable
	cfg.DanmuCntEnable = profile.DanmuCntEnable
	cfg.BlindBoxStat = profile.BlindBoxStat
}
