package behaviorprofile

type CronDanmuItem struct {
	Cron   string   `json:"cron"`
	Random bool     `json:"random"`
	Danmu  []string `json:"danmu"`
}

// BehaviorProfile stores reusable behavior settings for a robot instance.
// Time fields are unix seconds.
type BehaviorProfile struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`

	DanmuLen     int    `json:"danmuLen"`
	EntryMsg     string `json:"entryMsg"`
	PKNotice     bool   `json:"pkNotice"`
	ShowBlockMsg bool   `json:"showBlockMsg"`
	GoodbyeInfo  string `json:"goodbyeInfo"`

	KeywordReply     bool              `json:"keywordReply"`
	KeywordReplyList map[string]string `json:"keywordReplyList"`

	TalkRobotCmd  string `json:"talkRobotCmd"`
	FuzzyMatchCmd bool   `json:"fuzzyMatchCmd"`
	RobotName     string `json:"robotName"`

	InteractWord       bool     `json:"interactWord"`
	WelcomeUseAt       bool     `json:"welcomeUseAt"`
	WelcomeDanmu       []string `json:"welcomeDanmu"`
	InteractWordByTime bool     `json:"interactWordByTime"`
	WelcomeDanmuByTime []struct {
		Enabled bool     `json:"enabled"`
		Key     string   `json:"key"`
		Random  bool     `json:"random"`
		Danmu   []string `json:"danmu"`
	} `json:"welcomeDanmuByTime"`
	EntryEffect             bool              `json:"entryEffect"`
	WelcomeHighWealthy      bool              `json:"welcomeHighWealthy"`
	WelcomeHighWealthyLevel int               `json:"welcomeHighWealthyLevel"`
	ThanksFocus             bool              `json:"thanksFocus"`
	ThanksShare             bool              `json:"thanksShare"`
	InteractSelf            bool              `json:"interactSelf"`
	InteractAnchor          bool              `json:"interactAnchor"`
	FocusDanmu              []string          `json:"focusDanmu"`
	WelcomeSwitch           bool              `json:"welcomeSwitch"`
	WelcomeString           map[string]string `json:"welcomeString"`
	WelcomeBlacklistWide    []string          `json:"welcomeBlacklistWide"`
	WelcomeBlacklist        []string          `json:"welcomeBlacklist"`

	ThanksGift             bool   `json:"thanksGift"`
	ThanksGiftTimeout      int    `json:"thanksGiftTimeout"`
	ThanksBlindBoxTimeout  int    `json:"thanksBlindBoxTimeout"`
	ThanksMinCost          int    `json:"thanksMinCost"`
	BlindBoxProfitLossStat bool   `json:"blindBoxProfitLossStat"`
	ThanksGiftUseAt        bool   `json:"thanksGiftUseAt"`
	ThanksGiftTemplate     string `json:"thanksGiftTemplate"`
	ThanksGiftAtTemplate   string `json:"thanksGiftAtTemplate"`
	ThanksGiftBossTemplate string `json:"thanksGiftBossTemplate"`

	CronDanmu     bool            `json:"cronDanmu"`
	CronDanmuList []CronDanmuItem `json:"cronDanmuList"`

	DrawByLot      bool     `json:"drawByLot"`
	DrawLotsList   []string `json:"drawLotsList"`
	SignInEnable   bool     `json:"signInEnable"`
	DanmuCntEnable bool     `json:"danmuCntEnable"`
	BlindBoxStat   bool     `json:"blindBoxStat"`
}
