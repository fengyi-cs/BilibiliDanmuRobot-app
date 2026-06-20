package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/xbclub/BilibiliDanmuRobot-Core/core/ai/provider"
)

// aiProbeRequest is the shared request body for the AI test/probe endpoints.
// The api token is taken directly from the request body for the single probe
// call only — it is never persisted and never logged.
type aiProbeRequest struct {
	Provider     string `json:"provider"`
	APIUrl       string `json:"apiUrl"`
	APIToken     string `json:"apiToken"`
	Model        string `json:"model"`
	SystemPrompt string `json:"systemPrompt,omitempty"`
	UserMessage  string `json:"userMessage,omitempty"`
}

// providerConfig builds a provider.Config from the request fields, omitting
// empty values so providers can fall back to their own defaults.
func (req aiProbeRequest) providerConfig() provider.Config {
	cfg := provider.Config{}
	if v := strings.TrimSpace(req.APIUrl); v != "" {
		cfg["api_url"] = v
	}
	if req.APIToken != "" {
		cfg["api_token"] = req.APIToken
	}
	if v := strings.TrimSpace(req.Model); v != "" {
		cfg["model"] = v
	}
	return cfg
}

// withWriteDeadline upgrades the per-connection write deadline so AI probe
// handlers can outlive the global server WriteTimeout (10s) without the
// connection being torn down mid-response.
func withWriteDeadline(d time.Duration, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if rc := http.NewResponseController(w); rc != nil {
			_ = rc.SetWriteDeadline(time.Now().Add(d))
		}
		next(w, r)
	}
}

// handleAITestHealth performs a minimal ping against the configured provider
// to verify connectivity and credentials. POST /api/ai/test/health.
func (c *ControlServer) handleAITestHealth(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	var req aiProbeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid json"})
		return
	}

	name := strings.TrimSpace(req.Provider)
	if name == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "provider is required"})
		return
	}

	cfg := req.providerConfig()
	p, err := provider.Get(name, cfg)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	start := time.Now()
	_, _, err = p.Chat(ctx, []provider.Message{{Role: "user", Content: "hi"}}, cfg)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, apiResponse{Code: false, Msg: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: map[string]any{
		"latencyMs": time.Since(start).Milliseconds(),
	}})
}

// handleAITestChat performs a single-turn, stateless chat against the
// configured provider. It does NOT write to any memory store.
// POST /api/ai/test/chat.
func (c *ControlServer) handleAITestChat(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	var req aiProbeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid json"})
		return
	}

	name := strings.TrimSpace(req.Provider)
	if name == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "provider is required"})
		return
	}
	if strings.TrimSpace(req.UserMessage) == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "userMessage is required"})
		return
	}

	cfg := req.providerConfig()
	p, err := provider.Get(name, cfg)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
		return
	}

	messages := make([]provider.Message, 0, 2)
	if sp := strings.TrimSpace(req.SystemPrompt); sp != "" {
		messages = append(messages, provider.Message{Role: "system", Content: sp})
	}
	messages = append(messages, provider.Message{Role: "user", Content: req.UserMessage})

	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()

	start := time.Now()
	reply, _, err := p.Chat(ctx, messages, cfg)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, apiResponse{Code: false, Msg: err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: map[string]any{
		"reply":     reply,
		"latencyMs": time.Since(start).Milliseconds(),
	}})
}
