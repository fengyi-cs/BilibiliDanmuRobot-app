package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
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
