package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"bili_danmaku/internal/alert"
	"bili_danmaku/internal/behaviorprofile"
	"bili_danmaku/internal/runner"
)

type apiResp[T any] struct {
	Code bool   `json:"code"`
	Msg  string `json:"msg,omitempty"`
	Data T      `json:"data,omitempty"`
}

func makeJSONReq(t *testing.T, method, url string, body any, token string) *http.Request {
	t.Helper()
	var r *http.Request
	if body == nil {
		r = httptest.NewRequest(method, url, nil)
	} else {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal json: %v", err)
		}
		r = httptest.NewRequest(method, url, bytes.NewReader(b))
		r.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		r.Header.Set("X-Auth-Token", token)
	}
	return r
}

func decodeJSON[T any](t *testing.T, rr *httptest.ResponseRecorder) apiResp[T] {
	t.Helper()
	var out apiResp[T]
	if err := json.NewDecoder(rr.Body).Decode(&out); err != nil {
		t.Fatalf("decode json: %v; body=%q", err, rr.Body.String())
	}
	return out
}

func TestLogEndpoints_ListAndTail(t *testing.T) {
	const token = "test-token"
	t.Setenv(envToken, token)

	dataDir := t.TempDir()
	t.Setenv(envDataDir, dataDir)

	logsDir := filepath.Join(dataDir, "logs")
	if err := os.MkdirAll(logsDir, 0o755); err != nil {
		t.Fatalf("mkdir logs: %v", err)
	}

	oldPath := filepath.Join(logsDir, "old.log")
	newPath := filepath.Join(logsDir, "new.log")
	if err := os.WriteFile(oldPath, []byte("old"), 0o644); err != nil {
		t.Fatalf("write old.log: %v", err)
	}
	if err := os.WriteFile(newPath, []byte("line1\nline2\nline3"), 0o644); err != nil {
		t.Fatalf("write new.log: %v", err)
	}
	oldTime := time.Unix(1000, 0)
	newTime := time.Unix(2000, 0)
	if err := os.Chtimes(oldPath, oldTime, oldTime); err != nil {
		t.Fatalf("chtimes old.log: %v", err)
	}
	if err := os.Chtimes(newPath, newTime, newTime); err != nil {
		t.Fatalf("chtimes new.log: %v", err)
	}

	cs := &ControlServer{}

	// List log files
	{
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodGet, "http://example.com/api/logs", nil, token)
		cs.handleLogFiles(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%q", rr.Code, rr.Body.String())
		}
		resp := decodeJSON[[]logFileInfo](t, rr)
		if !resp.Code {
			t.Fatalf("expected code=true; msg=%q", resp.Msg)
		}
		if len(resp.Data) != 2 {
			t.Fatalf("expected 2 files, got %d", len(resp.Data))
		}
		if resp.Data[0].Name != "new.log" {
			t.Fatalf("expected newest first (new.log), got %q", resp.Data[0].Name)
		}
	}

	// Tail log content
	{
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodGet, "http://example.com/api/logs/new.log?tail=2", nil, token)
		cs.handleLogContent(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%q", rr.Code, rr.Body.String())
		}
		resp := decodeJSON[logContentResponse](t, rr)
		if !resp.Code {
			t.Fatalf("expected code=true; msg=%q", resp.Msg)
		}
		if resp.Data.Name != "new.log" {
			t.Fatalf("unexpected name: %q", resp.Data.Name)
		}
		if resp.Data.Lines != 2 {
			t.Fatalf("expected 2 lines, got %d", resp.Data.Lines)
		}
		if resp.Data.Content != "line2\nline3" {
			t.Fatalf("unexpected content: %q", resp.Data.Content)
		}
	}

	// Invalid filename
	{
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodGet, "http://example.com/api/logs/../hack.log", nil, token)
		cs.handleLogContent(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d body=%q", rr.Code, rr.Body.String())
		}
	}
}

func TestSystemInfo_Basic(t *testing.T) {
	const token = "test-token"
	t.Setenv(envToken, token)
	t.Setenv(envVersion, "1.2.3")
	t.Setenv(envDataDir, "/tmp/data")
	t.Setenv("BDR_SMTP_HOST", "smtp.example.com")

	startTime = time.Unix(12345, 0)

	cs := &ControlServer{}
	rr := httptest.NewRecorder()
	req := makeJSONReq(t, http.MethodGet, "http://example.com/api/system/info", nil, token)
	cs.handleSystemInfo(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d body=%q", rr.Code, rr.Body.String())
	}
	resp := decodeJSON[systemInfoResponse](t, rr)
	if !resp.Code {
		t.Fatalf("expected code=true; msg=%q", resp.Msg)
	}
	if resp.Data.Version != "1.2.3" {
		t.Fatalf("unexpected version: %q", resp.Data.Version)
	}
	if resp.Data.DataDir != "/tmp/data" {
		t.Fatalf("unexpected data_dir: %q", resp.Data.DataDir)
	}
	if !resp.Data.SMTPConfigured {
		t.Fatalf("expected smtp_configured=true")
	}
	if resp.Data.StartTime != 12345 {
		t.Fatalf("unexpected start_time: %d", resp.Data.StartTime)
	}
}

func TestAlertEndpoints_RulesAndAck(t *testing.T) {
	const token = "test-token"
	t.Setenv(envToken, token)

	dataDir := t.TempDir()
	store, err := alert.OpenStore(filepath.Join(dataDir, "db", "alerts.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() {
		_ = store.Close()
	})

	cs := &ControlServer{alertStore: store}

	// Create rule
	rule := alert.Rule{
		Name:      "rule-1",
		Kind:      alert.RuleKindInstanceFail,
		Enabled:   true,
		Threshold: 2,
		Emails:    []string{"a@example.com"},
	}
	{
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodPost, "http://example.com/api/alert/rules", rule, token)
		cs.handleAlertRules(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%q", rr.Code, rr.Body.String())
		}
		resp := decodeJSON[alert.Rule](t, rr)
		if !resp.Code {
			t.Fatalf("expected code=true; msg=%q", resp.Msg)
		}
		if resp.Data.ID <= 0 {
			t.Fatalf("expected rule id assigned")
		}
		rule = resp.Data
	}

	// List rules
	{
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodGet, "http://example.com/api/alert/rules", nil, token)
		cs.handleAlertRules(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%q", rr.Code, rr.Body.String())
		}
		resp := decodeJSON[[]alert.Rule](t, rr)
		if !resp.Code {
			t.Fatalf("expected code=true; msg=%q", resp.Msg)
		}
		found := false
		for _, r := range resp.Data {
			if r.ID == rule.ID {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("created rule not found in list")
		}
	}

	// Update rule
	{
		update := rule
		update.Name = "rule-1-updated"
		update.Threshold = 3
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodPut, "http://example.com/api/alert/rules/"+jsonInt64(rule.ID), update, token)
		cs.handleAlertRule(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%q", rr.Code, rr.Body.String())
		}
		resp := decodeJSON[alert.Rule](t, rr)
		if !resp.Code {
			t.Fatalf("expected code=true; msg=%q", resp.Msg)
		}
		if resp.Data.Name != "rule-1-updated" {
			t.Fatalf("unexpected name: %q", resp.Data.Name)
		}
		rule = resp.Data
	}

	// Create an alert and ack it
	var alertID int64
	{
		a := &alert.Alert{RuleID: rule.ID, RoomID: 1, Message: "instance failed"}
		id, err := store.CreateAlert(a)
		if err != nil {
			t.Fatalf("create alert: %v", err)
		}
		alertID = id
	}
	{
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodGet, "http://example.com/api/alert/alerts?limit=10", nil, token)
		cs.handleAlerts(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%q", rr.Code, rr.Body.String())
		}
		resp := decodeJSON[[]alert.Alert](t, rr)
		if !resp.Code {
			t.Fatalf("expected code=true; msg=%q", resp.Msg)
		}
		if len(resp.Data) == 0 || resp.Data[0].ID != alertID {
			t.Fatalf("expected alert id %d in list", alertID)
		}
	}
	{
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodPost, "http://example.com/api/alert/alerts/"+jsonInt64(alertID)+"/ack", nil, token)
		cs.handleAlertAck(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%q", rr.Code, rr.Body.String())
		}
		resp := decodeJSON[struct{}](t, rr)
		if !resp.Code {
			t.Fatalf("expected code=true; msg=%q", resp.Msg)
		}
	}

	// Delete rule
	{
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodDelete, "http://example.com/api/alert/rules/"+jsonInt64(rule.ID), nil, token)
		cs.handleAlertRule(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%q", rr.Code, rr.Body.String())
		}
		resp := decodeJSON[struct{}](t, rr)
		if !resp.Code {
			t.Fatalf("expected code=true; msg=%q", resp.Msg)
		}
	}
}

func TestBehaviorProfileEndpoints_CRUDAuthAndReferencedDelete(t *testing.T) {
	const token = "test-token"
	t.Setenv(envToken, token)

	dataDir := t.TempDir()
	t.Setenv(envDataDir, dataDir)
	store, err := behaviorprofile.Open(filepath.Join(dataDir, "db", "behavior_profiles.db"))
	if err != nil {
		t.Fatalf("open behavior profile store: %v", err)
	}
	t.Cleanup(func() {
		_ = store.Close()
	})
	manager := runner.NewInstanceManager(
		filepath.Join(dataDir, "etc", "bilidanmaku-api.yaml"),
		filepath.Join(dataDir, "etc", "instances"),
	)
	cs := NewControlServer(manager, nil, nil, nil, store)

	// Auth: missing token is rejected when BDR_API_TOKEN is set.
	{
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodGet, "http://example.com/api/behavior/profiles", nil, "")
		cs.handleBehaviorProfiles(rr, req)
		if rr.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d body=%q", rr.Code, rr.Body.String())
		}
		resp := decodeJSON[struct{}](t, rr)
		if resp.Code {
			t.Fatalf("expected code=false")
		}
	}

	profile := behaviorprofile.BehaviorProfile{
		Name:             "api-profile",
		DanmuLen:         20,
		EntryMsg:         "entered",
		PKNotice:         true,
		KeywordReply:     true,
		KeywordReplyList: map[string]string{"hello": "world"},
		WelcomeDanmu:     []string{"welcome"},
	}

	// Create profile.
	{
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodPost, "http://example.com/api/behavior/profiles", profile, token)
		cs.handleBehaviorProfiles(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%q", rr.Code, rr.Body.String())
		}
		resp := decodeJSON[behaviorprofile.BehaviorProfile](t, rr)
		if !resp.Code {
			t.Fatalf("expected code=true; msg=%q", resp.Msg)
		}
		if resp.Data.ID <= 0 {
			t.Fatalf("expected profile id assigned")
		}
		profile = resp.Data
	}

	// List profiles.
	{
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodGet, "http://example.com/api/behavior/profiles", nil, token)
		cs.handleBehaviorProfiles(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%q", rr.Code, rr.Body.String())
		}
		resp := decodeJSON[[]behaviorprofile.BehaviorProfile](t, rr)
		if !resp.Code {
			t.Fatalf("expected code=true; msg=%q", resp.Msg)
		}
		found := false
		for _, p := range resp.Data {
			if p.ID == profile.ID {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("created profile not found in list")
		}
	}

	// Get profile.
	{
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodGet, "http://example.com/api/behavior/profiles/"+jsonInt64(profile.ID), nil, token)
		cs.handleBehaviorProfile(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%q", rr.Code, rr.Body.String())
		}
		resp := decodeJSON[behaviorprofile.BehaviorProfile](t, rr)
		if !resp.Code {
			t.Fatalf("expected code=true; msg=%q", resp.Msg)
		}
		if resp.Data.ID != profile.ID || resp.Data.Name != "api-profile" {
			t.Fatalf("unexpected profile: %+v", resp.Data)
		}
	}

	// Missing profile returns 404.
	{
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodGet, "http://example.com/api/behavior/profiles/99999", nil, token)
		cs.handleBehaviorProfile(rr, req)
		if rr.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d body=%q", rr.Code, rr.Body.String())
		}
	}

	// Update profile.
	{
		update := profile
		update.Name = "api-profile-updated"
		update.EntryMsg = "updated"
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodPut, "http://example.com/api/behavior/profiles/"+jsonInt64(profile.ID), update, token)
		cs.handleBehaviorProfile(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%q", rr.Code, rr.Body.String())
		}
		resp := decodeJSON[behaviorprofile.BehaviorProfile](t, rr)
		if !resp.Code {
			t.Fatalf("expected code=true; msg=%q", resp.Msg)
		}
		if resp.Data.Name != "api-profile-updated" || resp.Data.EntryMsg != "updated" {
			t.Fatalf("unexpected profile after update: %+v", resp.Data)
		}
		profile = resp.Data
	}

	// Delete with no referencing instance succeeds.
	deleteProfile := behaviorprofile.BehaviorProfile{Name: "delete-me"}
	if err := store.Create(&deleteProfile); err != nil {
		t.Fatalf("create delete profile: %v", err)
	}
	{
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodDelete, "http://example.com/api/behavior/profiles/"+jsonInt64(deleteProfile.ID), nil, token)
		cs.handleBehaviorProfile(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("unexpected status: %d body=%q", rr.Code, rr.Body.String())
		}
		resp := decodeJSON[struct{}](t, rr)
		if !resp.Code {
			t.Fatalf("expected code=true; msg=%q", resp.Msg)
		}
	}

	// Delete while an instance references the profile returns 409 with roomIds.
	referenced := behaviorprofile.BehaviorProfile{Name: "referenced"}
	if err := store.Create(&referenced); err != nil {
		t.Fatalf("create referenced profile: %v", err)
	}
	const roomID = 12345
	if err := manager.AddInstance(roomID, "room", false, "", 0, referenced.ID, false); err != nil {
		t.Fatalf("add instance: %v", err)
	}
	{
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodDelete, "http://example.com/api/behavior/profiles/"+jsonInt64(referenced.ID), nil, token)
		cs.handleBehaviorProfile(rr, req)
		if rr.Code != http.StatusConflict {
			t.Fatalf("expected 409, got %d body=%q", rr.Code, rr.Body.String())
		}
		resp := decodeJSON[map[string][]int](t, rr)
		if resp.Code {
			t.Fatalf("expected code=false")
		}
		if !strings.Contains(resp.Msg, "referenced") {
			t.Fatalf("expected referenced message, got %q", resp.Msg)
		}
		rooms := resp.Data["roomIds"]
		if len(rooms) != 1 || rooms[0] != roomID {
			t.Fatalf("expected roomIds [%d], got %+v", roomID, rooms)
		}
	}
}

func jsonInt64(v int64) string {
	return strconv.FormatInt(v, 10)
}

func TestHandleIndex_RejectsUnknownBindings(t *testing.T) {
	const token = "test-token"
	t.Setenv(envToken, token)

	dataDir := t.TempDir()
	t.Setenv(envDataDir, dataDir)
	store, err := behaviorprofile.Open(filepath.Join(dataDir, "db", "behavior_profiles.db"))
	if err != nil {
		t.Fatalf("open behavior profile store: %v", err)
	}
	t.Cleanup(func() {
		_ = store.Close()
	})
	manager := runner.NewInstanceManager(
		filepath.Join(dataDir, "etc", "bilidanmaku-api.yaml"),
		filepath.Join(dataDir, "etc", "instances"),
	)
	cs := NewControlServer(manager, nil, nil, nil, store)

	// POST with a non-existent behaviorProfileId must be rejected at bind time
	// (400) rather than silently accepted and only failing at worker start.
	{
		body := map[string]any{
			"roomId":            123456,
			"alias":             "room",
			"enabled":           false,
			"behaviorProfileId": 9999,
		}
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodPost, "http://example.com/api/instances/index", body, token)
		cs.handleIndex(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for unknown profile, got %d body=%q", rr.Code, rr.Body.String())
		}
		resp := decodeJSON[struct{}](t, rr)
		if resp.Code {
			t.Fatalf("expected code=false")
		}
		if !strings.Contains(resp.Msg, "not found") {
			t.Fatalf("expected not-found message, got %q", resp.Msg)
		}
	}

	// Create a real profile, then a POST binding to it must succeed.
	profile := behaviorprofile.BehaviorProfile{Name: "bindable", DanmuLen: 40, EntryMsg: "off"}
	{
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodPost, "http://example.com/api/behavior/profiles", profile, token)
		cs.handleBehaviorProfiles(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("create profile failed: %d body=%q", rr.Code, rr.Body.String())
		}
		created := decodeJSON[behaviorprofile.BehaviorProfile](t, rr)
		profile.ID = created.Data.ID
	}
	{
		body := map[string]any{
			"roomId":            123456,
			"alias":             "room",
			"enabled":           false,
			"behaviorProfileId": profile.ID,
		}
		rr := httptest.NewRecorder()
		req := makeJSONReq(t, http.MethodPost, "http://example.com/api/instances/index", body, token)
		cs.handleIndex(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200 for valid binding, got %d body=%q", rr.Code, rr.Body.String())
		}
	}
}
