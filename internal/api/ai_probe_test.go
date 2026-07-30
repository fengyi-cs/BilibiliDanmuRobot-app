package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xbclub/BilibiliDanmuRobot-Core/core/ai/provider"

	"bili_danmaku/internal/aitemplate"
)

type healthDeadlineProvider struct{}

func (healthDeadlineProvider) Name() string { return "health-deadline-test" }

func (healthDeadlineProvider) Chat(ctx context.Context, _ []provider.Message, _ provider.Config) (string, provider.TokenUsage, error) {
	deadline, ok := ctx.Deadline()
	if !ok {
		return "", provider.TokenUsage{}, fmt.Errorf("health probe context has no deadline")
	}
	if remaining := time.Until(deadline); remaining < 20*time.Second {
		return "", provider.TokenUsage{}, fmt.Errorf("health probe deadline is too short: %s", remaining)
	}
	return "ok", provider.TokenUsage{}, nil
}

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

func TestAITestHealth_AllowsRealisticChatLatencyBudget(t *testing.T) {
	const authToken = "control-token"
	t.Setenv(envToken, authToken)
	provider.Register("health-deadline-test", func(provider.Config) (provider.Provider, error) {
		return healthDeadlineProvider{}, nil
	})

	body := aiProbeRequest{Provider: "health-deadline-test"}
	r := makeJSONReq(t, http.MethodPost, "/api/ai/test/health", body, authToken)
	rr := httptest.NewRecorder()
	(&ControlServer{}).handleAITestHealth(rr, r)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body=%q", rr.Code, rr.Body.String())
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

func TestAIModels_UsesProtocolSpecificCodexSelection(t *testing.T) {
	const authToken = "control-token"
	t.Setenv(envToken, authToken)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" || r.URL.Query().Get("api_type") != "codex" {
			t.Errorf("upstream URL = %q", r.URL.String())
		}
		if got := r.Header.Get("x-cch-api-type"); got != "codex" {
			t.Errorf("x-cch-api-type = %q", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": []map[string]string{{"id": "gpt-5-nano"}},
		})
	}))
	defer upstream.Close()

	body := aiProbeRequest{Provider: "openai", APIProtocol: "codex", APIUrl: upstream.URL, APIToken: "provider-token"}
	r := makeJSONReq(t, http.MethodPost, "/api/ai/models", body, authToken)
	rr := httptest.NewRecorder()
	(&ControlServer{}).handleAIModels(rr, r)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body=%q", rr.Code, rr.Body.String())
	}
	got := decodeJSON[aiModelsResult](t, rr)
	if !got.Code || got.Data.APIProtocol != "codex" || strings.Join(got.Data.Models, ",") != "gpt-5-nano" {
		t.Fatalf("unexpected response: %+v", got)
	}
}

func TestAIModels_UsesClaudeAndGeminiProtocols(t *testing.T) {
	const authToken = "control-token"
	t.Setenv(envToken, authToken)

	t.Run("claude", func(t *testing.T) {
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/models" || r.URL.Query().Get("api_type") != "claude" {
				t.Errorf("upstream URL = %q", r.URL.String())
			}
			if r.Header.Get("anthropic-version") == "" || r.Header.Get("x-api-key") != "provider-token" {
				t.Errorf("missing Claude headers: %+v", r.Header)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"id": "claude-test"}}})
		}))
		defer upstream.Close()

		body := aiProbeRequest{Provider: "openai", APIProtocol: "claude", APIUrl: upstream.URL, APIToken: "provider-token"}
		r := makeJSONReq(t, http.MethodPost, "/api/ai/models", body, authToken)
		rr := httptest.NewRecorder()
		(&ControlServer{}).handleAIModels(rr, r)
		got := decodeJSON[aiModelsResult](t, rr)
		if rr.Code != http.StatusOK || !got.Code || strings.Join(got.Data.Models, ",") != "claude-test" {
			t.Fatalf("unexpected response: status=%d body=%+v", rr.Code, got)
		}
	})

	t.Run("gemini", func(t *testing.T) {
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1beta/models" {
				t.Errorf("upstream path = %q", r.URL.Path)
			}
			if r.Header.Get("x-goog-api-key") != "provider-token" {
				t.Errorf("x-goog-api-key = %q", r.Header.Get("x-goog-api-key"))
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"models": []map[string]string{{"name": "models/gemini-test"}}})
		}))
		defer upstream.Close()

		body := aiProbeRequest{Provider: "openai", APIProtocol: "gemini", APIUrl: upstream.URL, APIToken: "provider-token"}
		r := makeJSONReq(t, http.MethodPost, "/api/ai/models", body, authToken)
		rr := httptest.NewRecorder()
		(&ControlServer{}).handleAIModels(rr, r)
		got := decodeJSON[aiModelsResult](t, rr)
		if rr.Code != http.StatusOK || !got.Code || strings.Join(got.Data.Models, ",") != "gemini-test" {
			t.Fatalf("unexpected response: status=%d body=%+v", rr.Code, got)
		}
	})
}

func TestAITestHealth_ExplicitCodexUsesResponses(t *testing.T) {
	const authToken = "control-token"
	t.Setenv(envToken, authToken)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/models":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"id": "gpt-5-nano"}}})
		case "/v1/responses":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": "completed",
				"output": []map[string]any{{"type": "message", "content": []map[string]string{{"type": "output_text", "text": "ok"}}}},
			})
		default:
			t.Errorf("unexpected upstream path = %q", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer upstream.Close()

	body := aiProbeRequest{Provider: "openai", APIProtocol: "codex", APIUrl: upstream.URL, APIToken: "provider-token", Model: "gpt-5-nano"}
	r := makeJSONReq(t, http.MethodPost, "/api/ai/test/health", body, authToken)
	rr := httptest.NewRecorder()
	(&ControlServer{}).handleAITestHealth(rr, r)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body=%q", rr.Code, rr.Body.String())
	}
	got := decodeJSON[struct {
		APIProtocol string `json:"apiProtocol"`
	}](t, rr)
	if !got.Code || got.Data.APIProtocol != "codex" {
		t.Fatalf("unexpected response: %+v", got)
	}
}

func TestAITestHealth_MaskedTokenUsesSavedOriginal(t *testing.T) {
	const authToken = "control-token"
	t.Setenv(envToken, authToken)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer provider-secret" {
			t.Errorf("Authorization = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/models":
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"id": "gpt-5-nano"}}})
		case "/v1/responses":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": "completed",
				"output": []map[string]any{{"type": "message", "content": []map[string]string{{"type": "output_text", "text": "ok"}}}},
			})
		}
	}))
	defer upstream.Close()

	store, err := aitemplate.Open(filepath.Join(t.TempDir(), "ai.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()
	id, err := store.Create(&aitemplate.AITemplate{Name: "saved", Provider: "openai", APIProtocol: "codex", APIToken: "provider-secret"})
	if err != nil {
		t.Fatalf("create template: %v", err)
	}

	body := aiProbeRequest{
		TemplateID: id, Provider: "openai", APIProtocol: "codex", APIUrl: upstream.URL,
		APIToken: "sk-****cret", Model: "gpt-5-nano",
	}
	r := makeJSONReq(t, http.MethodPost, "/api/ai/test/health", body, authToken)
	rr := httptest.NewRecorder()
	(&ControlServer{aiTemplateStore: store}).handleAITestHealth(rr, r)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body=%q", rr.Code, rr.Body.String())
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

func TestAITestHealth_ExplainsChatFailureAfterModelDiscovery(t *testing.T) {
	const authToken = "control-token"
	t.Setenv(envToken, authToken)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/models":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]string{{"id": "chat-model"}},
			})
		case "/v1/chat/completions":
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]string{"message": "token cannot use this model", "type": "invalid_request_error"},
			})
		default:
			t.Errorf("unexpected upstream path = %q", r.URL.Path)
		}
	}))
	defer upstream.Close()

	body := aiProbeRequest{Provider: "openai", APIUrl: upstream.URL, APIToken: "provider-token", Model: "chat-model"}
	r := makeJSONReq(t, http.MethodPost, "/api/ai/test/health", body, authToken)
	rr := httptest.NewRecorder()
	(&ControlServer{}).handleAITestHealth(rr, r)

	if rr.Code != http.StatusBadGateway {
		t.Fatalf("expected 502, got %d; body=%q", rr.Code, rr.Body.String())
	}
	got := decodeJSON[struct {
		Stage          string `json:"stage"`
		Endpoint       string `json:"endpoint"`
		ModelsEndpoint string `json:"modelsEndpoint"`
	}](t, rr)
	if got.Code {
		t.Fatalf("expected code=false, got true")
	}
	if !strings.Contains(got.Msg, "model discovery succeeded, but chat verification failed") ||
		!strings.Contains(got.Msg, "token cannot use this model") {
		t.Fatalf("failure did not explain the failing stage: %q", got.Msg)
	}
	if got.Data.Stage != "chat" || got.Data.Endpoint != upstream.URL+"/v1/chat/completions" || got.Data.ModelsEndpoint != upstream.URL+"/v1/models" {
		t.Fatalf("unexpected diagnostics: %+v", got.Data)
	}
}

func TestAITestChat_ForwardsMultiTurnConversationAndSettings(t *testing.T) {
	const authToken = "control-token"
	t.Setenv(envToken, authToken)

	var captured struct {
		Model       string           `json:"model"`
		Messages    []aiProbeMessage `json:"messages"`
		Temperature float64          `json:"temperature"`
		MaxTokens   int              `json:"max_tokens"`
	}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("upstream path = %q", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Fatalf("decode upstream request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"role": "assistant", "content": "second reply"}}},
			"usage":   map[string]int{"prompt_tokens": 12, "completion_tokens": 3, "total_tokens": 15},
		})
	}))
	defer upstream.Close()

	body := aiProbeRequest{
		Provider:     "openai",
		APIUrl:       upstream.URL,
		APIToken:     "provider-token",
		Model:        "chat-model",
		Temperature:  0.8,
		MaxTokens:    128,
		SystemPrompt: "Keep replies short.",
		Messages: []aiProbeMessage{
			{Role: "user", Content: "first question"},
			{Role: "assistant", Content: "first reply"},
			{Role: "user", Content: "follow-up question"},
		},
	}
	r := makeJSONReq(t, http.MethodPost, "/api/ai/test/chat", body, authToken)
	rr := httptest.NewRecorder()
	(&ControlServer{}).handleAITestChat(rr, r)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d; body=%q", rr.Code, rr.Body.String())
	}
	got := decodeJSON[struct {
		Reply string `json:"reply"`
		Model string `json:"model"`
		Usage struct {
			TotalTokens int `json:"totalTokens"`
		} `json:"usage"`
	}](t, rr)
	if !got.Code || got.Data.Reply != "second reply" || got.Data.Model != "chat-model" || got.Data.Usage.TotalTokens != 15 {
		t.Fatalf("unexpected response: %+v", got)
	}
	if captured.Model != "chat-model" || captured.Temperature != 0.8 || captured.MaxTokens != 128 {
		t.Fatalf("unexpected upstream settings: %+v", captured)
	}
	wantRoles := []string{"system", "user", "assistant", "user"}
	if len(captured.Messages) != len(wantRoles) {
		t.Fatalf("messages = %+v", captured.Messages)
	}
	for i, role := range wantRoles {
		if captured.Messages[i].Role != role {
			t.Fatalf("messages[%d].role = %q, want %q", i, captured.Messages[i].Role, role)
		}
	}
}
