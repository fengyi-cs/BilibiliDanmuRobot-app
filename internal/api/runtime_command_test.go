package api

import (
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"bili_danmaku/internal/behaviorprofile"
	"bili_danmaku/internal/runner"
)

func TestWorkerRuntimeCommandPersistsBoundBehaviorProfile(t *testing.T) {
	store, err := behaviorprofile.Open(filepath.Join(t.TempDir(), "db", "sqliteDataBase.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	profile := &behaviorprofile.BehaviorProfile{Name: "room behavior", CronDanmu: false, ThanksGift: true}
	if err := store.Create(profile); err != nil {
		t.Fatal(err)
	}
	manager := runner.NewInstanceManager("", filepath.Join(t.TempDir(), "instances"))
	if err := manager.AddInstance(123, "room", false, "", 0, profile.ID, false); err != nil {
		t.Fatal(err)
	}
	server := NewControlServer(manager, nil, nil, nil, store)
	server.workerControlToken = "worker-secret"

	req := httptest.NewRequest(http.MethodPost, "/api/internal/runtime-command", strings.NewReader(`{"roomId":123,"command":"开启定时弹幕"}`))
	req.Header.Set(workerControlHeader, "worker-secret")
	recorder := httptest.NewRecorder()
	server.handleWorkerRuntimeCommand(recorder, req)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	got, err := store.GetByID(profile.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || !got.CronDanmu || !got.ThanksGift {
		t.Fatalf("profile command was not persisted atomically: %+v", got)
	}
}

func TestWorkerRuntimeCommandRejectsInvalidTokenAndUnboundRoom(t *testing.T) {
	store, err := behaviorprofile.Open(filepath.Join(t.TempDir(), "db", "sqliteDataBase.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	manager := runner.NewInstanceManager("", filepath.Join(t.TempDir(), "instances"))
	if err := manager.AddInstance(123, "room", false, "", 0, 0, false); err != nil {
		t.Fatal(err)
	}
	server := NewControlServer(manager, nil, nil, nil, store)
	server.workerControlToken = "worker-secret"

	unauthorized := httptest.NewRequest(http.MethodPost, "/api/internal/runtime-command", strings.NewReader(`{"roomId":123,"command":"关闭礼物感谢"}`))
	recorder := httptest.NewRecorder()
	server.handleWorkerRuntimeCommand(recorder, unauthorized)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d", recorder.Code)
	}

	unbound := httptest.NewRequest(http.MethodPost, "/api/internal/runtime-command", strings.NewReader(`{"roomId":123,"command":"关闭礼物感谢"}`))
	unbound.Header.Set(workerControlHeader, "worker-secret")
	recorder = httptest.NewRecorder()
	server.handleWorkerRuntimeCommand(recorder, unbound)
	if recorder.Code != http.StatusConflict {
		t.Fatalf("unbound status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
}

func TestWorkerControlURLUsesLoopbackForWildcardListener(t *testing.T) {
	got := workerControlURL(&net.TCPAddr{IP: net.IPv4zero, Port: 9876})
	if got != "http://127.0.0.1:9876/api/internal/runtime-command" {
		t.Fatalf("worker control URL = %q", got)
	}
}
