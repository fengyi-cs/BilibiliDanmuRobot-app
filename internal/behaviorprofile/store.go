package behaviorprofile

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/glebarez/go-sqlite"
)

type Store struct {
	db *sql.DB
}

var ErrUnsupportedLiveCommand = errors.New("unsupported live command")

// Open opens (and migrates) the behavior_profiles SQLite store at dbPath.
func Open(dbPath string) (*Store, error) {
	if strings.TrimSpace(dbPath) == "" {
		return nil, errors.New("dbPath is empty")
	}
	if dir := filepath.Dir(dbPath); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("mkdir db dir: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// SQLite behaves best with a small connection pool.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) migrate() error {
	if s == nil || s.db == nil {
		return errors.New("store not initialized")
	}

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	stmts := []string{
		"PRAGMA foreign_keys = ON;",
		"PRAGMA busy_timeout = 5000;",
		`CREATE TABLE IF NOT EXISTS behavior_profiles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL,
			danmu_len INTEGER NOT NULL DEFAULT 0,
			entry_msg TEXT NOT NULL DEFAULT '',
			pk_notice INTEGER NOT NULL DEFAULT 0,
			show_block_msg INTEGER NOT NULL DEFAULT 0,
			goodbye_info TEXT NOT NULL DEFAULT '',
			keyword_reply INTEGER NOT NULL DEFAULT 0,
			keyword_reply_list TEXT NOT NULL DEFAULT 'null',
			talk_robot_cmd TEXT NOT NULL DEFAULT '',
			fuzzy_match_cmd INTEGER NOT NULL DEFAULT 0,
			robot_name TEXT NOT NULL DEFAULT '',
			interact_word INTEGER NOT NULL DEFAULT 0,
			welcome_use_at INTEGER NOT NULL DEFAULT 0,
			welcome_danmu TEXT NOT NULL DEFAULT 'null',
			interact_word_by_time INTEGER NOT NULL DEFAULT 0,
			welcome_danmu_by_time TEXT NOT NULL DEFAULT 'null',
			entry_effect INTEGER NOT NULL DEFAULT 0,
			welcome_high_wealthy INTEGER NOT NULL DEFAULT 0,
			welcome_high_wealthy_level INTEGER NOT NULL DEFAULT 0,
			thanks_focus INTEGER NOT NULL DEFAULT 0,
			thanks_share INTEGER NOT NULL DEFAULT 0,
			interact_self INTEGER NOT NULL DEFAULT 0,
			interact_anchor INTEGER NOT NULL DEFAULT 0,
			focus_danmu TEXT NOT NULL DEFAULT 'null',
			welcome_switch INTEGER NOT NULL DEFAULT 0,
			welcome_string TEXT NOT NULL DEFAULT 'null',
			welcome_blacklist_wide TEXT NOT NULL DEFAULT 'null',
			welcome_blacklist TEXT NOT NULL DEFAULT 'null',
			thanks_gift INTEGER NOT NULL DEFAULT 0,
			thanks_gift_timeout INTEGER NOT NULL DEFAULT 0,
			thanks_blind_box_timeout INTEGER NOT NULL DEFAULT 0,
			thanks_min_cost INTEGER NOT NULL DEFAULT 0,
			blind_box_profit_loss_stat INTEGER NOT NULL DEFAULT 0,
			thanks_gift_use_at INTEGER NOT NULL DEFAULT 0,
			thanks_gift_template TEXT NOT NULL DEFAULT '',
			thanks_gift_at_template TEXT NOT NULL DEFAULT '',
			thanks_gift_boss_template TEXT NOT NULL DEFAULT '',
			cron_danmu INTEGER NOT NULL DEFAULT 0,
			cron_danmu_list TEXT NOT NULL DEFAULT 'null',
			draw_by_lot INTEGER NOT NULL DEFAULT 0,
			draw_lots_list TEXT NOT NULL DEFAULT 'null',
			sign_in_enable INTEGER NOT NULL DEFAULT 0,
			danmu_cnt_enable INTEGER NOT NULL DEFAULT 0,
			blind_box_stat INTEGER NOT NULL DEFAULT 0
		);`,
		"CREATE INDEX IF NOT EXISTS idx_behavior_profiles_name ON behavior_profiles(name);",
	}
	for _, stmt := range stmts {
		if _, err := tx.Exec(stmt); err != nil {
			return fmt.Errorf("migrate exec: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migrate: %w", err)
	}
	return nil
}

const selectColumns = `id, name, created_at, updated_at,
	danmu_len, entry_msg, pk_notice, show_block_msg, goodbye_info,
	keyword_reply, keyword_reply_list,
	talk_robot_cmd, fuzzy_match_cmd, robot_name,
	interact_word, welcome_use_at, welcome_danmu, interact_word_by_time, welcome_danmu_by_time,
	entry_effect, welcome_high_wealthy, welcome_high_wealthy_level, thanks_focus, thanks_share,
	interact_self, interact_anchor, focus_danmu, welcome_switch, welcome_string,
	welcome_blacklist_wide, welcome_blacklist,
	thanks_gift, thanks_gift_timeout, thanks_blind_box_timeout, thanks_min_cost,
	blind_box_profit_loss_stat, thanks_gift_use_at, thanks_gift_template, thanks_gift_at_template,
	thanks_gift_boss_template,
	cron_danmu, cron_danmu_list,
	draw_by_lot, draw_lots_list, sign_in_enable, danmu_cnt_enable, blind_box_stat`

func scanProfile(scan func(dest ...any) error) (BehaviorProfile, error) {
	var p BehaviorProfile
	var pkNotice int
	var showBlockMsg int
	var keywordReply int
	var keywordReplyList string
	var fuzzyMatchCmd int
	var interactWord int
	var welcomeUseAt int
	var welcomeDanmu string
	var interactWordByTime int
	var welcomeDanmuByTime string
	var entryEffect int
	var welcomeHighWealthy int
	var thanksFocus int
	var thanksShare int
	var interactSelf int
	var interactAnchor int
	var focusDanmu string
	var welcomeSwitch int
	var welcomeString string
	var welcomeBlacklistWide string
	var welcomeBlacklist string
	var thanksGift int
	var blindBoxProfitLossStat int
	var thanksGiftUseAt int
	var cronDanmu int
	var cronDanmuList string
	var drawByLot int
	var drawLotsList string
	var signInEnable int
	var danmuCntEnable int
	var blindBoxStat int
	err := scan(
		&p.ID,
		&p.Name,
		&p.CreatedAt,
		&p.UpdatedAt,
		&p.DanmuLen,
		&p.EntryMsg,
		&pkNotice,
		&showBlockMsg,
		&p.GoodbyeInfo,
		&keywordReply,
		&keywordReplyList,
		&p.TalkRobotCmd,
		&fuzzyMatchCmd,
		&p.RobotName,
		&interactWord,
		&welcomeUseAt,
		&welcomeDanmu,
		&interactWordByTime,
		&welcomeDanmuByTime,
		&entryEffect,
		&welcomeHighWealthy,
		&p.WelcomeHighWealthyLevel,
		&thanksFocus,
		&thanksShare,
		&interactSelf,
		&interactAnchor,
		&focusDanmu,
		&welcomeSwitch,
		&welcomeString,
		&welcomeBlacklistWide,
		&welcomeBlacklist,
		&thanksGift,
		&p.ThanksGiftTimeout,
		&p.ThanksBlindBoxTimeout,
		&p.ThanksMinCost,
		&blindBoxProfitLossStat,
		&thanksGiftUseAt,
		&p.ThanksGiftTemplate,
		&p.ThanksGiftAtTemplate,
		&p.ThanksGiftBossTemplate,
		&cronDanmu,
		&cronDanmuList,
		&drawByLot,
		&drawLotsList,
		&signInEnable,
		&danmuCntEnable,
		&blindBoxStat,
	)
	if err != nil {
		return BehaviorProfile{}, err
	}

	p.PKNotice = pkNotice != 0
	p.ShowBlockMsg = showBlockMsg != 0
	p.KeywordReply = keywordReply != 0
	p.FuzzyMatchCmd = fuzzyMatchCmd != 0
	p.InteractWord = interactWord != 0
	p.WelcomeUseAt = welcomeUseAt != 0
	p.InteractWordByTime = interactWordByTime != 0
	p.EntryEffect = entryEffect != 0
	p.WelcomeHighWealthy = welcomeHighWealthy != 0
	p.ThanksFocus = thanksFocus != 0
	p.ThanksShare = thanksShare != 0
	p.InteractSelf = interactSelf != 0
	p.InteractAnchor = interactAnchor != 0
	p.WelcomeSwitch = welcomeSwitch != 0
	p.ThanksGift = thanksGift != 0
	p.BlindBoxProfitLossStat = blindBoxProfitLossStat != 0
	p.ThanksGiftUseAt = thanksGiftUseAt != 0
	p.CronDanmu = cronDanmu != 0
	p.DrawByLot = drawByLot != 0
	p.SignInEnable = signInEnable != 0
	p.DanmuCntEnable = danmuCntEnable != 0
	p.BlindBoxStat = blindBoxStat != 0

	if err := unmarshalJSONColumn("keyword_reply_list", keywordReplyList, &p.KeywordReplyList); err != nil {
		return BehaviorProfile{}, err
	}
	if err := unmarshalJSONColumn("welcome_danmu", welcomeDanmu, &p.WelcomeDanmu); err != nil {
		return BehaviorProfile{}, err
	}
	if err := unmarshalJSONColumn("welcome_danmu_by_time", welcomeDanmuByTime, &p.WelcomeDanmuByTime); err != nil {
		return BehaviorProfile{}, err
	}
	if err := unmarshalJSONColumn("focus_danmu", focusDanmu, &p.FocusDanmu); err != nil {
		return BehaviorProfile{}, err
	}
	if err := unmarshalJSONColumn("welcome_string", welcomeString, &p.WelcomeString); err != nil {
		return BehaviorProfile{}, err
	}
	if err := unmarshalJSONColumn("welcome_blacklist_wide", welcomeBlacklistWide, &p.WelcomeBlacklistWide); err != nil {
		return BehaviorProfile{}, err
	}
	if err := unmarshalJSONColumn("welcome_blacklist", welcomeBlacklist, &p.WelcomeBlacklist); err != nil {
		return BehaviorProfile{}, err
	}
	if err := unmarshalJSONColumn("cron_danmu_list", cronDanmuList, &p.CronDanmuList); err != nil {
		return BehaviorProfile{}, err
	}
	if err := unmarshalJSONColumn("draw_lots_list", drawLotsList, &p.DrawLotsList); err != nil {
		return BehaviorProfile{}, err
	}
	normalizeProfileCollections(&p)
	return p, nil
}

func normalizeProfileCollections(p *BehaviorProfile) {
	if p.KeywordReplyList == nil {
		p.KeywordReplyList = make(map[string]string)
	}
	if p.WelcomeDanmu == nil {
		p.WelcomeDanmu = make([]string, 0)
	}
	if p.WelcomeDanmuByTime == nil {
		p.WelcomeDanmuByTime = make([]struct {
			Enabled bool     `json:"enabled"`
			Key     string   `json:"key"`
			Random  bool     `json:"random"`
			Danmu   []string `json:"danmu"`
		}, 0)
	}
	for i := range p.WelcomeDanmuByTime {
		if p.WelcomeDanmuByTime[i].Danmu == nil {
			p.WelcomeDanmuByTime[i].Danmu = make([]string, 0)
		}
	}
	if p.FocusDanmu == nil {
		p.FocusDanmu = make([]string, 0)
	}
	if p.WelcomeString == nil {
		p.WelcomeString = make(map[string]string)
	}
	if p.WelcomeBlacklistWide == nil {
		p.WelcomeBlacklistWide = make([]string, 0)
	}
	if p.WelcomeBlacklist == nil {
		p.WelcomeBlacklist = make([]string, 0)
	}
	if p.CronDanmuList == nil {
		p.CronDanmuList = make([]CronDanmuItem, 0)
	}
	for i := range p.CronDanmuList {
		if p.CronDanmuList[i].Danmu == nil {
			p.CronDanmuList[i].Danmu = make([]string, 0)
		}
	}
	if p.DrawLotsList == nil {
		p.DrawLotsList = make([]string, 0)
	}
}

// List returns all behavior profiles ordered by id DESC.
func (s *Store) List() ([]BehaviorProfile, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("store not initialized")
	}
	rows, err := s.db.Query(`SELECT ` + selectColumns + ` FROM behavior_profiles ORDER BY id DESC`)
	if err != nil {
		return nil, fmt.Errorf("list behavior profiles: %w", err)
	}
	defer rows.Close()

	out := make([]BehaviorProfile, 0)
	for rows.Next() {
		p, err := scanProfile(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("scan behavior profile: %w", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate behavior profiles: %w", err)
	}
	return out, nil
}

// GetByID returns the behavior profile with the given id.
// Returns (nil, nil) if not found.
func (s *Store) GetByID(id int64) (*BehaviorProfile, error) {
	return s.getByID(id)
}

// GetByIDUnmasked returns the behavior profile with the given id.
// Behavior profiles do not contain secrets, so this is identical to GetByID.
// Returns (nil, nil) if not found.
func (s *Store) GetByIDUnmasked(id int64) (*BehaviorProfile, error) {
	return s.getByID(id)
}

func (s *Store) getByID(id int64) (*BehaviorProfile, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("store not initialized")
	}
	if id <= 0 {
		return nil, errors.New("behavior profile id is invalid")
	}
	row := s.db.QueryRow(`SELECT `+selectColumns+` FROM behavior_profiles WHERE id=?`, id)
	p, err := scanProfile(row.Scan)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get behavior profile: %w", err)
	}
	return &p, nil
}

// Create inserts a new behavior profile. Validates name non-empty.
func (s *Store) Create(p *BehaviorProfile) error {
	if s == nil || s.db == nil {
		return errors.New("store not initialized")
	}
	if p == nil {
		return errors.New("behavior profile is nil")
	}
	if strings.TrimSpace(p.Name) == "" {
		return errors.New("behavior profile name is empty")
	}
	if p.CreatedAt == 0 {
		p.CreatedAt = time.Now().Unix()
	}
	p.UpdatedAt = p.CreatedAt

	jsonColumns, err := marshalProfileJSON(p)
	if err != nil {
		return err
	}
	res, err := s.db.Exec(
		`INSERT INTO behavior_profiles(name, created_at, updated_at,
			danmu_len, entry_msg, pk_notice, show_block_msg, goodbye_info,
			keyword_reply, keyword_reply_list,
			talk_robot_cmd, fuzzy_match_cmd, robot_name,
			interact_word, welcome_use_at, welcome_danmu, interact_word_by_time, welcome_danmu_by_time,
			entry_effect, welcome_high_wealthy, welcome_high_wealthy_level, thanks_focus, thanks_share,
			interact_self, interact_anchor, focus_danmu, welcome_switch, welcome_string,
			welcome_blacklist_wide, welcome_blacklist,
			thanks_gift, thanks_gift_timeout, thanks_blind_box_timeout, thanks_min_cost,
			blind_box_profit_loss_stat, thanks_gift_use_at, thanks_gift_template, thanks_gift_at_template,
			thanks_gift_boss_template,
			cron_danmu, cron_danmu_list,
			draw_by_lot, draw_lots_list, sign_in_enable, danmu_cnt_enable, blind_box_stat)
		 VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.Name,
		p.CreatedAt,
		p.UpdatedAt,
		p.DanmuLen,
		p.EntryMsg,
		boolToInt(p.PKNotice),
		boolToInt(p.ShowBlockMsg),
		p.GoodbyeInfo,
		boolToInt(p.KeywordReply),
		jsonColumns.KeywordReplyList,
		p.TalkRobotCmd,
		boolToInt(p.FuzzyMatchCmd),
		p.RobotName,
		boolToInt(p.InteractWord),
		boolToInt(p.WelcomeUseAt),
		jsonColumns.WelcomeDanmu,
		boolToInt(p.InteractWordByTime),
		jsonColumns.WelcomeDanmuByTime,
		boolToInt(p.EntryEffect),
		boolToInt(p.WelcomeHighWealthy),
		p.WelcomeHighWealthyLevel,
		boolToInt(p.ThanksFocus),
		boolToInt(p.ThanksShare),
		boolToInt(p.InteractSelf),
		boolToInt(p.InteractAnchor),
		jsonColumns.FocusDanmu,
		boolToInt(p.WelcomeSwitch),
		jsonColumns.WelcomeString,
		jsonColumns.WelcomeBlacklistWide,
		jsonColumns.WelcomeBlacklist,
		boolToInt(p.ThanksGift),
		p.ThanksGiftTimeout,
		p.ThanksBlindBoxTimeout,
		p.ThanksMinCost,
		boolToInt(p.BlindBoxProfitLossStat),
		boolToInt(p.ThanksGiftUseAt),
		p.ThanksGiftTemplate,
		p.ThanksGiftAtTemplate,
		p.ThanksGiftBossTemplate,
		boolToInt(p.CronDanmu),
		jsonColumns.CronDanmuList,
		boolToInt(p.DrawByLot),
		jsonColumns.DrawLotsList,
		boolToInt(p.SignInEnable),
		boolToInt(p.DanmuCntEnable),
		boolToInt(p.BlindBoxStat),
	)
	if err != nil {
		return fmt.Errorf("insert behavior profile: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("behavior profile last insert id: %w", err)
	}
	p.ID = id
	return nil
}

// Update updates an existing behavior profile.
func (s *Store) Update(p *BehaviorProfile) error {
	if s == nil || s.db == nil {
		return errors.New("store not initialized")
	}
	if p == nil {
		return errors.New("behavior profile is nil")
	}
	if p.ID <= 0 {
		return errors.New("behavior profile id is invalid")
	}
	if strings.TrimSpace(p.Name) == "" {
		return errors.New("behavior profile name is empty")
	}

	p.UpdatedAt = time.Now().Unix()

	jsonColumns, err := marshalProfileJSON(p)
	if err != nil {
		return err
	}
	res, err := s.db.Exec(
		`UPDATE behavior_profiles SET name=?, updated_at=?,
			danmu_len=?, entry_msg=?, pk_notice=?, show_block_msg=?, goodbye_info=?,
			keyword_reply=?, keyword_reply_list=?,
			talk_robot_cmd=?, fuzzy_match_cmd=?, robot_name=?,
			interact_word=?, welcome_use_at=?, welcome_danmu=?, interact_word_by_time=?, welcome_danmu_by_time=?,
			entry_effect=?, welcome_high_wealthy=?, welcome_high_wealthy_level=?, thanks_focus=?, thanks_share=?,
			interact_self=?, interact_anchor=?, focus_danmu=?, welcome_switch=?, welcome_string=?,
			welcome_blacklist_wide=?, welcome_blacklist=?,
			thanks_gift=?, thanks_gift_timeout=?, thanks_blind_box_timeout=?, thanks_min_cost=?,
			blind_box_profit_loss_stat=?, thanks_gift_use_at=?, thanks_gift_template=?, thanks_gift_at_template=?,
			thanks_gift_boss_template=?,
			cron_danmu=?, cron_danmu_list=?,
			draw_by_lot=?, draw_lots_list=?, sign_in_enable=?, danmu_cnt_enable=?, blind_box_stat=?
		 WHERE id=?`,
		p.Name,
		p.UpdatedAt,
		p.DanmuLen,
		p.EntryMsg,
		boolToInt(p.PKNotice),
		boolToInt(p.ShowBlockMsg),
		p.GoodbyeInfo,
		boolToInt(p.KeywordReply),
		jsonColumns.KeywordReplyList,
		p.TalkRobotCmd,
		boolToInt(p.FuzzyMatchCmd),
		p.RobotName,
		boolToInt(p.InteractWord),
		boolToInt(p.WelcomeUseAt),
		jsonColumns.WelcomeDanmu,
		boolToInt(p.InteractWordByTime),
		jsonColumns.WelcomeDanmuByTime,
		boolToInt(p.EntryEffect),
		boolToInt(p.WelcomeHighWealthy),
		p.WelcomeHighWealthyLevel,
		boolToInt(p.ThanksFocus),
		boolToInt(p.ThanksShare),
		boolToInt(p.InteractSelf),
		boolToInt(p.InteractAnchor),
		jsonColumns.FocusDanmu,
		boolToInt(p.WelcomeSwitch),
		jsonColumns.WelcomeString,
		jsonColumns.WelcomeBlacklistWide,
		jsonColumns.WelcomeBlacklist,
		boolToInt(p.ThanksGift),
		p.ThanksGiftTimeout,
		p.ThanksBlindBoxTimeout,
		p.ThanksMinCost,
		boolToInt(p.BlindBoxProfitLossStat),
		boolToInt(p.ThanksGiftUseAt),
		p.ThanksGiftTemplate,
		p.ThanksGiftAtTemplate,
		p.ThanksGiftBossTemplate,
		boolToInt(p.CronDanmu),
		jsonColumns.CronDanmuList,
		boolToInt(p.DrawByLot),
		jsonColumns.DrawLotsList,
		boolToInt(p.SignInEnable),
		boolToInt(p.DanmuCntEnable),
		boolToInt(p.BlindBoxStat),
		p.ID,
	)
	if err != nil {
		return fmt.Errorf("update behavior profile: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update behavior profile rows affected: %w", err)
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// ApplyLiveCommand atomically persists the switch controlled by a live-room
// management command without overwriting unrelated fields that may have been
// edited in the control plane while the worker was running.
func (s *Store) ApplyLiveCommand(id int64, command string) error {
	if s == nil || s.db == nil {
		return errors.New("store not initialized")
	}
	if id <= 0 {
		return errors.New("behavior profile id is invalid")
	}
	var setClause string
	var values []any
	switch command {
	case "关闭欢迎弹幕":
		setClause = "interact_word=?, entry_effect=?, welcome_high_wealthy=?"
		values = []any{0, 0, 0}
	case "开启欢迎弹幕":
		setClause = "interact_word=?, entry_effect=?, welcome_high_wealthy=?"
		values = []any{1, 1, 1}
	case "关闭礼物感谢":
		setClause = "thanks_gift=?"
		values = []any{0}
	case "开启礼物感谢":
		setClause = "thanks_gift=?"
		values = []any{1}
	case "关闭关键词回复":
		setClause = "keyword_reply=?"
		values = []any{0}
	case "开启关键词回复":
		setClause = "keyword_reply=?"
		values = []any{1}
	case "关闭定时弹幕":
		setClause = "cron_danmu=?"
		values = []any{0}
	case "开启定时弹幕":
		setClause = "cron_danmu=?"
		values = []any{1}
	default:
		return ErrUnsupportedLiveCommand
	}
	values = append(values, time.Now().Unix(), id)
	res, err := s.db.Exec("UPDATE behavior_profiles SET "+setClause+", updated_at=? WHERE id=?", values...)
	if err != nil {
		return fmt.Errorf("apply live command: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("apply live command rows affected: %w", err)
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// Delete removes a behavior profile. Returns sql.ErrNoRows if not found.
func (s *Store) Delete(id int64) error {
	if s == nil || s.db == nil {
		return errors.New("store not initialized")
	}
	if id <= 0 {
		return errors.New("behavior profile id is invalid")
	}
	res, err := s.db.Exec(`DELETE FROM behavior_profiles WHERE id=?`, id)
	if err != nil {
		return fmt.Errorf("delete behavior profile: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete behavior profile rows affected: %w", err)
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

type profileJSONColumns struct {
	KeywordReplyList     string
	WelcomeDanmu         string
	WelcomeDanmuByTime   string
	FocusDanmu           string
	WelcomeString        string
	WelcomeBlacklistWide string
	WelcomeBlacklist     string
	CronDanmuList        string
	DrawLotsList         string
}

func marshalProfileJSON(p *BehaviorProfile) (profileJSONColumns, error) {
	var out profileJSONColumns
	var err error
	if out.KeywordReplyList, err = marshalJSONColumn("keyword_reply_list", p.KeywordReplyList); err != nil {
		return profileJSONColumns{}, err
	}
	if out.WelcomeDanmu, err = marshalJSONColumn("welcome_danmu", p.WelcomeDanmu); err != nil {
		return profileJSONColumns{}, err
	}
	if out.WelcomeDanmuByTime, err = marshalJSONColumn("welcome_danmu_by_time", p.WelcomeDanmuByTime); err != nil {
		return profileJSONColumns{}, err
	}
	if out.FocusDanmu, err = marshalJSONColumn("focus_danmu", p.FocusDanmu); err != nil {
		return profileJSONColumns{}, err
	}
	if out.WelcomeString, err = marshalJSONColumn("welcome_string", p.WelcomeString); err != nil {
		return profileJSONColumns{}, err
	}
	if out.WelcomeBlacklistWide, err = marshalJSONColumn("welcome_blacklist_wide", p.WelcomeBlacklistWide); err != nil {
		return profileJSONColumns{}, err
	}
	if out.WelcomeBlacklist, err = marshalJSONColumn("welcome_blacklist", p.WelcomeBlacklist); err != nil {
		return profileJSONColumns{}, err
	}
	if out.CronDanmuList, err = marshalJSONColumn("cron_danmu_list", p.CronDanmuList); err != nil {
		return profileJSONColumns{}, err
	}
	if out.DrawLotsList, err = marshalJSONColumn("draw_lots_list", p.DrawLotsList); err != nil {
		return profileJSONColumns{}, err
	}
	return out, nil
}

func marshalJSONColumn(name string, value any) (string, error) {
	b, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("marshal %s: %w", name, err)
	}
	return string(b), nil
}

func unmarshalJSONColumn(name string, data string, value any) error {
	if data == "" {
		return nil
	}
	if err := json.Unmarshal([]byte(data), value); err != nil {
		return fmt.Errorf("unmarshal %s: %w", name, err)
	}
	return nil
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
