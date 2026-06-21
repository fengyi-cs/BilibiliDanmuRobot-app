package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestAIStats_MethodNotAllowed(t *testing.T) {
	const token = "test-token"
	t.Setenv(envToken, token)

	cs := &ControlServer{}
	r := httptest.NewRequest(http.MethodPost, "/api/ai/stats", nil)
	r.Header.Set("X-Auth-Token", token)
	rr := httptest.NewRecorder()
	cs.handleAIStats(rr, r)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d; body=%q", rr.Code, rr.Body.String())
	}
	if got := decodeJSON[any](t, rr); got.Code {
		t.Fatalf("expected code=false, got true")
	}
}

func TestAIStats_Unauthorized(t *testing.T) {
	const token = "test-token"
	t.Setenv(envToken, token)

	cs := &ControlServer{}
	r := httptest.NewRequest(http.MethodGet, "/api/ai/stats", nil)
	rr := httptest.NewRecorder()
	cs.handleAIStats(rr, r)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d; body=%q", rr.Code, rr.Body.String())
	}
}

func TestAIStats_NoDBFiles(t *testing.T) {
	const token = "test-token"
	t.Setenv(envToken, token)

	dataDir := t.TempDir()
	t.Setenv(envDataDir, dataDir)

	cs := &ControlServer{}
	r := httptest.NewRequest(http.MethodGet, "/api/ai/stats", nil)
	r.Header.Set("X-Auth-Token", token)
	rr := httptest.NewRecorder()
	cs.handleAIStats(rr, r)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body=%q", rr.Code, rr.Body.String())
	}
	got := decodeJSON[aiStatsResponse](t, rr)
	if !got.Code {
		t.Fatalf("expected code=true, got false; body=%q", rr.Body.String())
	}
	if got.Data.Global.Total != 0 || got.Data.Global.Success != 0 || got.Data.Global.Errors != 0 || got.Data.Global.AvgLatencyMs != 0 || got.Data.Global.Tokens != 0 {
		t.Fatalf("expected zero-value aggregate, got %+v", got.Data)
	}
	if got.Data.Rooms == nil {
		t.Fatalf("expected non-nil empty rooms slice, got nil")
	}
	if len(got.Data.Rooms) != 0 {
		t.Fatalf("expected empty rooms slice, got %d entries", len(got.Data.Rooms))
	}
}

func TestAIStats_RoomFilterNonExistent(t *testing.T) {
	const token = "test-token"
	t.Setenv(envToken, token)

	dataDir := t.TempDir()
	t.Setenv(envDataDir, dataDir)

	// Create the db/ai directory with an unrelated room DB file present so the
	// glob finds something, but the filter targets a different room.
	aiDir := filepath.Join(dataDir, "db", "ai")
	if err := os.MkdirAll(aiDir, 0o755); err != nil {
		t.Fatalf("mkdir db/ai: %v", err)
	}
	// Empty file named 12345.db; opening read-only with no table is skipped.
	if err := os.WriteFile(filepath.Join(aiDir, "12345.db"), nil, 0o644); err != nil {
		t.Fatalf("write 12345.db: %v", err)
	}

	cs := &ControlServer{}
	r := httptest.NewRequest(http.MethodGet, "/api/ai/stats?roomId=99999", nil)
	r.Header.Set("X-Auth-Token", token)
	rr := httptest.NewRecorder()
	cs.handleAIStats(rr, r)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body=%q", rr.Code, rr.Body.String())
	}
	got := decodeJSON[aiStatsResponse](t, rr)
	if !got.Code {
		t.Fatalf("expected code=true, got false; body=%q", rr.Body.String())
	}
	if got.Data.Global.Total != 0 || got.Data.Global.Success != 0 || got.Data.Global.Errors != 0 || got.Data.Global.AvgLatencyMs != 0 || got.Data.Global.Tokens != 0 {
		t.Fatalf("expected zeros for non-existent room, got %+v", got.Data)
	}
	if len(got.Data.Rooms) != 0 {
		t.Fatalf("expected empty rooms slice, got %d entries", len(got.Data.Rooms))
	}
}
