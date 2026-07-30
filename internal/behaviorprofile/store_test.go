package behaviorprofile

import (
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "db", "sqliteDataBase.db")
	s, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() {
		_ = s.Close()
	})
	return s
}

func sampleProfile() *BehaviorProfile {
	return &BehaviorProfile{
		Name:             "default",
		CreatedAt:        1000,
		DanmuLen:         20,
		EntryMsg:         "entered",
		PKNotice:         true,
		KeywordReply:     true,
		KeywordReplyList: map[string]string{"hello": "world", "ping": "pong"},
		RobotName:        "bot",
		InteractWord:     true,
		WelcomeDanmu:     []string{"welcome", "hello"},
		WelcomeDanmuByTime: []struct {
			Enabled bool     `json:"enabled"`
			Key     string   `json:"key"`
			Random  bool     `json:"random"`
			Danmu   []string `json:"danmu"`
		}{
			{Enabled: true, Key: "morning", Random: true, Danmu: []string{"good morning", "hi"}},
		},
		FocusDanmu:             []string{"thanks focus"},
		WelcomeSwitch:          true,
		WelcomeString:          map[string]string{"captain": "welcome captain"},
		WelcomeBlacklist:       []string{"blocked-user"},
		ThanksGift:             true,
		ThanksGiftTimeout:      5,
		ThanksGiftUseAt:        true,
		ThanksGiftTemplate:     "感谢{{.Username}}的{{.GiftSummary}}",
		ThanksGiftAtTemplate:   "感谢{{.GiftSummary}}",
		ThanksGiftBossTemplate: "感谢{{.Username}}老板",
		CronDanmu:              true,
		CronDanmuList: []CronDanmuItem{
			{Cron: "*/5 * * * *", Random: true, Danmu: []string{"scheduled", "cron"}},
		},
		DrawLotsList: []string{"A", "B"},
	}
}

func TestOpenMigratesIdempotently(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "db", "sqliteDataBase.db")
	s, err := Open(dbPath)
	if err != nil {
		t.Fatalf("open first store: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("close first store: %v", err)
	}

	s, err = Open(dbPath)
	if err != nil {
		t.Fatalf("open second store: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("close second store: %v", err)
	}
}

func TestCreatePopulatesIDAndTimestamps(t *testing.T) {
	s := newTestStore(t)
	in := sampleProfile()
	in.CreatedAt = 0
	if err := s.Create(in); err != nil {
		t.Fatalf("create: %v", err)
	}
	if in.ID <= 0 {
		t.Fatalf("expected positive id, got %d", in.ID)
	}
	if in.CreatedAt <= 0 {
		t.Fatalf("expected CreatedAt set, got %d", in.CreatedAt)
	}
	if in.UpdatedAt != in.CreatedAt {
		t.Fatalf("expected UpdatedAt %d, got %d", in.CreatedAt, in.UpdatedAt)
	}
}

func TestCreateValidation(t *testing.T) {
	s := newTestStore(t)
	if err := s.Create(&BehaviorProfile{}); err == nil {
		t.Fatal("expected error for empty name")
	}
}

func TestApplyLiveCommandUpdatesOnlyRequestedSwitches(t *testing.T) {
	s := newTestStore(t)
	profile := sampleProfile()
	profile.InteractWord = false
	profile.EntryEffect = false
	profile.WelcomeHighWealthy = false
	profile.ThanksGift = true
	profile.KeywordReply = true
	profile.CronDanmu = true
	if err := s.Create(profile); err != nil {
		t.Fatal(err)
	}

	for _, command := range []string{"开启欢迎弹幕", "关闭礼物感谢", "关闭关键词回复", "关闭定时弹幕"} {
		if err := s.ApplyLiveCommand(profile.ID, command); err != nil {
			t.Fatalf("apply %q: %v", command, err)
		}
	}
	got, err := s.GetByID(profile.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || !got.InteractWord || !got.EntryEffect || !got.WelcomeHighWealthy {
		t.Fatalf("welcome switches were not persisted: %+v", got)
	}
	if got.ThanksGift || got.KeywordReply || got.CronDanmu {
		t.Fatalf("disabled switches were not persisted: %+v", got)
	}
	if got.RobotName != profile.RobotName || !reflect.DeepEqual(got.CronDanmuList, profile.CronDanmuList) {
		t.Fatalf("unrelated profile fields changed: %+v", got)
	}
	if err := s.ApplyLiveCommand(profile.ID, "not-a-command"); !errors.Is(err, ErrUnsupportedLiveCommand) {
		t.Fatalf("unsupported command error = %v", err)
	}
}

func TestListReturnsCreatedProfilesInDescOrder(t *testing.T) {
	s := newTestStore(t)
	first := sampleProfile()
	first.Name = "first"
	if err := s.Create(first); err != nil {
		t.Fatalf("create first: %v", err)
	}
	second := sampleProfile()
	second.Name = "second"
	if err := s.Create(second); err != nil {
		t.Fatalf("create second: %v", err)
	}

	items, err := s.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	if items[0].ID != second.ID || items[1].ID != first.ID {
		t.Fatalf("unexpected order: %d, %d", items[0].ID, items[1].ID)
	}
}

func TestGetByIDRoundTripsJSONColumns(t *testing.T) {
	s := newTestStore(t)
	in := sampleProfile()
	if err := s.Create(in); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := s.GetByID(in.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got == nil {
		t.Fatal("expected profile, got nil")
	}
	if got.Name != in.Name || got.DanmuLen != in.DanmuLen || !got.PKNotice || got.EntryMsg != in.EntryMsg {
		t.Fatalf("unexpected scalar fields: %+v", got)
	}
	if !reflect.DeepEqual(got.KeywordReplyList, in.KeywordReplyList) {
		t.Fatalf("unexpected KeywordReplyList: %+v", got.KeywordReplyList)
	}
	if !reflect.DeepEqual(got.WelcomeDanmu, in.WelcomeDanmu) {
		t.Fatalf("unexpected WelcomeDanmu: %+v", got.WelcomeDanmu)
	}
	if !reflect.DeepEqual(got.CronDanmuList, in.CronDanmuList) {
		t.Fatalf("unexpected CronDanmuList: %+v", got.CronDanmuList)
	}
	if got.ThanksGiftTemplate != in.ThanksGiftTemplate || got.ThanksGiftAtTemplate != in.ThanksGiftAtTemplate || got.ThanksGiftBossTemplate != in.ThanksGiftBossTemplate {
		t.Fatalf("gift templates did not round trip: %+v", got)
	}
	if len(got.WelcomeDanmuByTime) != 1 {
		t.Fatalf("expected 1 WelcomeDanmuByTime item, got %d", len(got.WelcomeDanmuByTime))
	}
	byTime := got.WelcomeDanmuByTime[0]
	if !byTime.Enabled || byTime.Key != "morning" || !byTime.Random || !reflect.DeepEqual(byTime.Danmu, []string{"good morning", "hi"}) {
		t.Fatalf("unexpected WelcomeDanmuByTime: %+v", byTime)
	}

	unmasked, err := s.GetByIDUnmasked(in.ID)
	if err != nil {
		t.Fatalf("get unmasked: %v", err)
	}
	if !reflect.DeepEqual(unmasked, got) {
		t.Fatalf("unmasked accessor should match GetByID: %+v != %+v", unmasked, got)
	}
}

func TestGetByIDNormalizesLegacyNullJSONColumns(t *testing.T) {
	s := newTestStore(t)
	res, err := s.db.Exec(
		`INSERT INTO behavior_profiles(name, created_at, updated_at, cron_danmu, cron_danmu_list) VALUES (?, ?, ?, ?, ?)`,
		"legacy", 1, 1, 1, `[{"Cron":"*/2 * * * *","Random":true,"Danmu":["legacy cron"]}]`,
	)
	if err != nil {
		t.Fatalf("insert legacy profile: %v", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("legacy profile id: %v", err)
	}

	got, err := s.GetByID(id)
	if err != nil {
		t.Fatalf("get legacy profile: %v", err)
	}
	if got == nil {
		t.Fatal("expected legacy profile, got nil")
	}
	if got.KeywordReplyList == nil || got.WelcomeString == nil {
		t.Fatalf("expected non-nil maps, got keywords=%v welcome=%v", got.KeywordReplyList, got.WelcomeString)
	}
	if got.WelcomeDanmu == nil || got.WelcomeDanmuByTime == nil || got.FocusDanmu == nil ||
		got.WelcomeBlacklistWide == nil || got.WelcomeBlacklist == nil || got.CronDanmuList == nil || got.DrawLotsList == nil {
		t.Fatalf("expected non-nil slices, got %+v", got)
	}
	if len(got.CronDanmuList) != 1 || got.CronDanmuList[0].Cron != "*/2 * * * *" || got.CronDanmuList[0].Danmu[0] != "legacy cron" {
		t.Fatalf("legacy cron data was not preserved: %+v", got.CronDanmuList)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("marshal normalized profile: %v", err)
	}
	if !strings.Contains(string(encoded), `"cron":"*/2 * * * *"`) || strings.Contains(string(encoded), `"Cron":`) {
		t.Fatalf("expected lower-camel cron API fields, got %s", encoded)
	}
}

func TestGetByIDNotFound(t *testing.T) {
	s := newTestStore(t)
	got, err := s.GetByID(999)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != nil {
		t.Fatalf("expected nil for missing id, got %+v", got)
	}
}

func TestUpdateRoundTrip(t *testing.T) {
	s := newTestStore(t)
	in := sampleProfile()
	if err := s.Create(in); err != nil {
		t.Fatalf("create: %v", err)
	}

	upd := sampleProfile()
	upd.ID = in.ID
	upd.Name = "renamed"
	upd.CreatedAt = 1234
	upd.EntryMsg = "updated entry"
	upd.KeywordReplyList = map[string]string{"updated": "reply"}
	if err := s.Update(upd); err != nil {
		t.Fatalf("update: %v", err)
	}

	got, err := s.GetByID(in.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "renamed" {
		t.Fatalf("expected name renamed, got %q", got.Name)
	}
	if got.CreatedAt != in.CreatedAt {
		t.Fatalf("expected CreatedAt preserved as %d, got %d", in.CreatedAt, got.CreatedAt)
	}
	if got.UpdatedAt <= in.UpdatedAt {
		t.Fatalf("expected UpdatedAt bumped above %d, got %d", in.UpdatedAt, got.UpdatedAt)
	}
	if got.EntryMsg != "updated entry" {
		t.Fatalf("expected EntryMsg updated, got %q", got.EntryMsg)
	}
	if !reflect.DeepEqual(got.KeywordReplyList, upd.KeywordReplyList) {
		t.Fatalf("unexpected KeywordReplyList: %+v", got.KeywordReplyList)
	}
}

func TestUpdateMissingReturnsNoRows(t *testing.T) {
	s := newTestStore(t)
	upd := sampleProfile()
	upd.ID = 4242
	if err := s.Update(upd); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestDeleteRoundTrip(t *testing.T) {
	s := newTestStore(t)
	in := sampleProfile()
	if err := s.Create(in); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s.Delete(in.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	got, err := s.GetByID(in.ID)
	if err != nil {
		t.Fatalf("get after delete: %v", err)
	}
	if got != nil {
		t.Fatal("expected nil after delete")
	}
	if err := s.Delete(in.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows on second delete, got %v", err)
	}
}
