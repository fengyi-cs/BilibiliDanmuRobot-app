package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAITestHealth_MethodNotAllowed(t *testing.T) {
	const token = "test-token"
	t.Setenv(envToken, token)

	cs := &ControlServer{}
	r := httptest.NewRequest(http.MethodGet, "/api/ai/test/health", nil)
	r.Header.Set("X-Auth-Token", token)
	rr := httptest.NewRecorder()
	cs.handleAITestHealth(rr, r)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d; body=%q", rr.Code, rr.Body.String())
	}
	if got := decodeJSON[any](t, rr); got.Code {
		t.Fatalf("expected code=false, got true")
	}
}

func TestAITestChat_MethodNotAllowed(t *testing.T) {
	const token = "test-token"
	t.Setenv(envToken, token)

	cs := &ControlServer{}
	r := httptest.NewRequest(http.MethodGet, "/api/ai/test/chat", nil)
	r.Header.Set("X-Auth-Token", token)
	rr := httptest.NewRecorder()
	cs.handleAITestChat(rr, r)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d; body=%q", rr.Code, rr.Body.String())
	}
}

func TestAITestHealth_InvalidJSON(t *testing.T) {
	const token = "test-token"
	t.Setenv(envToken, token)

	cs := &ControlServer{}
	r := httptest.NewRequest(http.MethodPost, "/api/ai/test/health", bytes.NewReader([]byte("{not json")))
	r.Header.Set("X-Auth-Token", token)
	r.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	cs.handleAITestHealth(rr, r)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d; body=%q", rr.Code, rr.Body.String())
	}
	if got := decodeJSON[any](t, rr); got.Code {
		t.Fatalf("expected code=false, got true")
	}
}

func TestAITestChat_InvalidJSON(t *testing.T) {
	const token = "test-token"
	t.Setenv(envToken, token)

	cs := &ControlServer{}
	r := httptest.NewRequest(http.MethodPost, "/api/ai/test/chat", bytes.NewReader([]byte("{not json")))
	r.Header.Set("X-Auth-Token", token)
	r.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	cs.handleAITestChat(rr, r)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d; body=%q", rr.Code, rr.Body.String())
	}
}

func TestAITestHealth_UnknownProvider(t *testing.T) {
	const token = "test-token"
	t.Setenv(envToken, token)

	cs := &ControlServer{}
	body := aiProbeRequest{
		Provider: "does-not-exist",
		APIUrl:   "https://example.com/v1",
		APIToken: "sk-fake",
		Model:    "fake-model",
	}
	r := makeJSONReq(t, http.MethodPost, "/api/ai/test/health", body, token)
	rr := httptest.NewRecorder()
	cs.handleAITestHealth(rr, r)

	if rr.Code != http.StatusBadRequest && rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 400 or 500, got %d; body=%q", rr.Code, rr.Body.String())
	}
	if got := decodeJSON[any](t, rr); got.Code {
		t.Fatalf("expected code=false for unknown provider, got true")
	}
}

func TestAITestChat_UnknownProvider(t *testing.T) {
	const token = "test-token"
	t.Setenv(envToken, token)

	cs := &ControlServer{}
	body := aiProbeRequest{
		Provider:    "does-not-exist",
		APIUrl:      "https://example.com/v1",
		APIToken:    "sk-fake",
		Model:       "fake-model",
		UserMessage: "hello",
	}
	r := makeJSONReq(t, http.MethodPost, "/api/ai/test/chat", body, token)
	rr := httptest.NewRecorder()
	cs.handleAITestChat(rr, r)

	if rr.Code != http.StatusBadRequest && rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected 400 or 500, got %d; body=%q", rr.Code, rr.Body.String())
	}
	if got := decodeJSON[any](t, rr); got.Code {
		t.Fatalf("expected code=false for unknown provider, got true")
	}
}

func TestAITestChat_MissingUserMessage(t *testing.T) {
	const token = "test-token"
	t.Setenv(envToken, token)

	cs := &ControlServer{}
	body := aiProbeRequest{
		Provider: "openai",
		APIToken: "sk-fake",
	}
	r := makeJSONReq(t, http.MethodPost, "/api/ai/test/chat", body, token)
	rr := httptest.NewRecorder()
	cs.handleAITestChat(rr, r)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d; body=%q", rr.Code, rr.Body.String())
	}
}

func TestAITestProbe_Unauthorized(t *testing.T) {
	const token = "test-token"
	t.Setenv(envToken, token)

	cs := &ControlServer{}
	r := httptest.NewRequest(http.MethodPost, "/api/ai/test/health", nil)
	rr := httptest.NewRecorder()
	cs.handleAITestHealth(rr, r)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d; body=%q", rr.Code, rr.Body.String())
	}
}

func TestAIModels_NormalizesOriginAndReturnsModels(t *testing.T) {
	const authToken = "control-token"
	t.Setenv(envToken, authToken)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			t.Errorf("upstream path = %q", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer provider-token" {
			t.Errorf("Authorization = %q", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]string{{"id": "model-b"}, {"id": "model-a"}},
		})
	}))
	defer upstream.Close()

	body := aiProbeRequest{Provider: "openai", APIUrl: upstream.URL, APIToken: "provider-token"}
	r := makeJSONReq(t, http.MethodPost, "/api/ai/models", body, authToken)
	rr := httptest.NewRecorder()
	(&ControlServer{}).handleAIModels(rr, r)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body=%q", rr.Code, rr.Body.String())
	}
	got := decodeJSON[aiModelsResult](t, rr)
	if !got.Code || got.Data.APIUrl != upstream.URL+"/v1" || strings.Join(got.Data.Models, ",") != "model-a,model-b" {
		t.Fatalf("unexpected response: %+v", got)
	}
}

func TestAITestHealth_AllowsManualModelWhenDiscoveryFails(t *testing.T) {
	const authToken = "control-token"
	t.Setenv(envToken, authToken)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/models" {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]string{"message": "model listing is disabled"},
			})
			return
		}
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("upstream path = %q", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"role": "assistant", "content": "ok"}}},
		})
	}))
	defer upstream.Close()

	body := aiProbeRequest{Provider: "openai", APIUrl: upstream.URL, APIToken: "provider-token", Model: "model-a"}
	r := makeJSONReq(t, http.MethodPost, "/api/ai/test/health", body, authToken)
	rr := httptest.NewRecorder()
	(&ControlServer{}).handleAITestHealth(rr, r)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body=%q", rr.Code, rr.Body.String())
	}
	got := decodeJSON[struct {
		Model       string `json:"model"`
		ModelsError string `json:"modelsError"`
	}](t, rr)
	if !got.Code || got.Data.Model != "model-a" || !strings.Contains(got.Data.ModelsError, "upstream HTTP 404: model listing is disabled") {
		t.Fatalf("unexpected response: %+v", got)
	}
}
