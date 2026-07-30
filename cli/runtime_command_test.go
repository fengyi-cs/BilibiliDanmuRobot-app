package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPersistWorkerRuntimeCommandCallsControlPlane(t *testing.T) {
	var got struct {
		RoomId  int    `json:"roomId"`
		Command string `json:"command"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if token := r.Header.Get("X-BDR-Worker-Token"); token != "worker-secret" {
			t.Errorf("worker token = %q", token)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": true})
	}))
	t.Cleanup(server.Close)
	t.Setenv("BDR_WORKER_CONTROL_URL", server.URL)
	t.Setenv("BDR_WORKER_CONTROL_TOKEN", "worker-secret")

	if err := persistWorkerRuntimeCommand(123, "live_danmu_command:关闭定时弹幕"); err != nil {
		t.Fatal(err)
	}
	if got.RoomId != 123 || got.Command != "关闭定时弹幕" {
		t.Fatalf("request = %+v", got)
	}
}

func TestPersistWorkerRuntimeCommandRejectsUnavailableCallback(t *testing.T) {
	t.Setenv("BDR_WORKER_CONTROL_URL", "")
	t.Setenv("BDR_WORKER_CONTROL_TOKEN", "")
	if err := persistWorkerRuntimeCommand(123, "live_danmu_command:关闭礼物感谢"); err == nil {
		t.Fatal("missing worker callback was accepted")
	}
}
