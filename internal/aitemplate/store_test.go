package aitemplate

import (
	"database/sql"
	"errors"
	"path/filepath"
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

func sampleTemplate() *AITemplate {
	return &AITemplate{
		Name:            "default",
		Provider:        "openai",
		APIProtocol:     "codex",
		APIUrl:          "https://api.openai.com/v1",
		APIToken:        "sk-secrettoken12345",
		Model:           "gpt-4o-mini",
		Temperature:     0.7,
		MaxTokens:       256,
		Prompt:          "be nice",
		MemoryEnabled:   true,
		QPSLimit:        1.5,
		UserCooldownSec: 5,
		RetryCount:      2,
		FallbackToken:   "fb-secrettoken6789",
		FallbackText:    "sorry",
	}
}

func TestCreateGetRoundTripMasksToken(t *testing.T) {
	s := newTestStore(t)
	in := sampleTemplate()
	id, err := s.Create(in)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if id <= 0 {
		t.Fatalf("expected positive id, got %d", id)
	}

	got, err := s.GetByID(id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got == nil {
		t.Fatal("expected template, got nil")
	}
	if got.Name != "default" || got.Provider != "openai" || got.APIProtocol != "codex" {
		t.Fatalf("unexpected fields: %+v", got)
	}
	if got.APIToken == "sk-secrettoken12345" {
		t.Fatal("APIToken returned plain, expected masked")
	}
	if got.APIToken != "sk-****2345" {
		t.Fatalf("unexpected masked APIToken: %q", got.APIToken)
	}
	if got.FallbackToken != "fb-****6789" {
		t.Fatalf("unexpected masked FallbackToken: %q", got.FallbackToken)
	}
	if !got.MemoryEnabled {
		t.Fatal("expected MemoryEnabled true")
	}

	// Unmasked accessor returns the plain token for internal use.
	full, err := s.GetByIDUnmasked(id)
	if err != nil {
		t.Fatalf("get unmasked: %v", err)
	}
	if full.APIToken != "sk-secrettoken12345" {
		t.Fatalf("expected plain token, got %q", full.APIToken)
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

func TestListReturnsEmptySliceNotNil(t *testing.T) {
	s := newTestStore(t)
	items, err := s.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if items == nil {
		t.Fatal("expected empty slice, got nil")
	}
	if len(items) != 0 {
		t.Fatalf("expected 0 items, got %d", len(items))
	}
}

func TestListMasksAndOrdersDesc(t *testing.T) {
	s := newTestStore(t)
	id1, err := s.Create(sampleTemplate())
	if err != nil {
		t.Fatalf("create 1: %v", err)
	}
	second := sampleTemplate()
	second.Name = "second"
	id2, err := s.Create(second)
	if err != nil {
		t.Fatalf("create 2: %v", err)
	}

	items, err := s.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}
	// ORDER BY id DESC: newest first.
	if items[0].ID != id2 || items[1].ID != id1 {
		t.Fatalf("unexpected order: %d, %d", items[0].ID, items[1].ID)
	}
	for _, it := range items {
		if it.APIToken == "sk-secrettoken12345" {
			t.Fatal("list returned plain APIToken")
		}
	}
}

func TestUpdateWithMaskedTokenKeepsOriginal(t *testing.T) {
	s := newTestStore(t)
	id, err := s.Create(sampleTemplate())
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	// Simulate a client PUT that echoes back the masked token.
	upd := sampleTemplate()
	upd.ID = id
	upd.Name = "renamed"
	upd.APIToken = "sk-****2345"      // masked => keep original
	upd.FallbackToken = "sk-****6789" // masked => keep original
	if err := s.Update(upd); err != nil {
		t.Fatalf("update: %v", err)
	}

	full, err := s.GetByIDUnmasked(id)
	if err != nil {
		t.Fatalf("get unmasked: %v", err)
	}
	if full.Name != "renamed" {
		t.Fatalf("expected name renamed, got %q", full.Name)
	}
	if full.APIToken != "sk-secrettoken12345" {
		t.Fatalf("expected original APIToken kept, got %q", full.APIToken)
	}
	if full.FallbackToken != "fb-secrettoken6789" {
		t.Fatalf("expected original FallbackToken kept, got %q", full.FallbackToken)
	}
}

func TestUpdateWithNewTokenReplaces(t *testing.T) {
	s := newTestStore(t)
	id, err := s.Create(sampleTemplate())
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	upd := sampleTemplate()
	upd.ID = id
	upd.APIToken = "sk-brandnewtoken9999"
	if err := s.Update(upd); err != nil {
		t.Fatalf("update: %v", err)
	}

	full, err := s.GetByIDUnmasked(id)
	if err != nil {
		t.Fatalf("get unmasked: %v", err)
	}
	if full.APIToken != "sk-brandnewtoken9999" {
		t.Fatalf("expected token replaced, got %q", full.APIToken)
	}
}

func TestUpdateMissingReturnsNoRows(t *testing.T) {
	s := newTestStore(t)
	upd := sampleTemplate()
	upd.ID = 4242
	upd.APIToken = "sk-plainvalue1234"
	if err := s.Update(upd); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows, got %v", err)
	}
}

func TestDeleteRoundTrip(t *testing.T) {
	s := newTestStore(t)
	id, err := s.Create(sampleTemplate())
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	// Deleting a (possibly referenced) template at store level just succeeds;
	// reference protection (409) is an API-layer concern.
	if err := s.Delete(id); err != nil {
		t.Fatalf("delete: %v", err)
	}
	got, err := s.GetByID(id)
	if err != nil {
		t.Fatalf("get after delete: %v", err)
	}
	if got != nil {
		t.Fatal("expected nil after delete")
	}
	if err := s.Delete(id); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected sql.ErrNoRows on second delete, got %v", err)
	}
}

func TestCreateValidation(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Create(&AITemplate{Provider: "openai"}); err == nil {
		t.Fatal("expected error for empty name")
	}
	if _, err := s.Create(&AITemplate{Name: "x"}); err == nil {
		t.Fatal("expected error for empty provider")
	}
	if _, err := s.Create(&AITemplate{Name: "x", Provider: "openai", APIProtocol: "unknown"}); err == nil {
		t.Fatal("expected error for unsupported API protocol")
	}
}

func TestCreateDefaultsAPIProtocolToAuto(t *testing.T) {
	s := newTestStore(t)
	template := sampleTemplate()
	template.APIProtocol = ""
	id, err := s.Create(template)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := s.GetByID(id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.APIProtocol != "auto" {
		t.Fatalf("APIProtocol = %q, want auto", got.APIProtocol)
	}
}

func TestOpenMigratesLegacyTableWithAPIProtocol(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "legacy.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open legacy db: %v", err)
	}
	_, err = db.Exec(`CREATE TABLE ai_templates (
		id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, provider TEXT NOT NULL DEFAULT 'openai',
		api_url TEXT NOT NULL DEFAULT '', api_token TEXT NOT NULL DEFAULT '', model TEXT NOT NULL DEFAULT '',
		temperature REAL NOT NULL DEFAULT 0.7, max_tokens INTEGER NOT NULL DEFAULT 0, prompt TEXT NOT NULL DEFAULT '',
		memory_enabled INTEGER NOT NULL DEFAULT 0, qps_limit REAL NOT NULL DEFAULT 1.0,
		user_cooldown_sec INTEGER NOT NULL DEFAULT 5, retry_count INTEGER NOT NULL DEFAULT 1,
		fallback_provider TEXT NOT NULL DEFAULT '', fallback_api_url TEXT NOT NULL DEFAULT '',
		fallback_token TEXT NOT NULL DEFAULT '', fallback_text TEXT NOT NULL DEFAULT '',
		created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL
	)`)
	if err != nil {
		t.Fatalf("create legacy table: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close legacy db: %v", err)
	}

	s, err := Open(dbPath)
	if err != nil {
		t.Fatalf("migrate legacy db: %v", err)
	}
	defer s.Close()
	template := sampleTemplate()
	template.APIProtocol = ""
	id, err := s.Create(template)
	if err != nil {
		t.Fatalf("create after migration: %v", err)
	}
	got, err := s.GetByID(id)
	if err != nil || got == nil {
		t.Fatalf("get after migration: template=%v err=%v", got, err)
	}
	if got.APIProtocol != "auto" {
		t.Fatalf("migrated protocol=%q", got.APIProtocol)
	}
}

func TestMaskToken(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"short", "****"},
		{"1234567", "****"},
		{"12345678", "123****5678"},
		{"sk-secrettoken12345", "sk-****2345"},
	}
	for _, tc := range cases {
		if got := maskToken(tc.in); got != tc.want {
			t.Fatalf("maskToken(%q)=%q want %q", tc.in, got, tc.want)
		}
	}
}
