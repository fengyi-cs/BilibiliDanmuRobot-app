package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/xbclub/BilibiliDanmuRobot-Core/core/ai/provider"

	"bili_danmaku/internal/aiendpoint"
)

// aiProbeRequest is the shared request body for the AI test/probe endpoints.
// The api token is used for the single probe call only — it is never persisted
// or logged. Existing templates may reference their already-saved token by ID.
type aiProbeRequest struct {
	TemplateID   int64            `json:"templateId,omitempty"`
	Provider     string           `json:"provider"`
	APIUrl       string           `json:"apiUrl"`
	APIToken     string           `json:"apiToken"`
	Model        string           `json:"model"`
	Temperature  float64          `json:"temperature,omitempty"`
	MaxTokens    int              `json:"maxTokens,omitempty"`
	SystemPrompt string           `json:"systemPrompt,omitempty"`
	UserMessage  string           `json:"userMessage,omitempty"`
	Messages     []aiProbeMessage `json:"messages,omitempty"`
}

type aiProbeMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

const (
	aiHealthChatTimeout  = 25 * time.Second
	aiTestChatTimeout    = 30 * time.Second
	maxProbeMessages     = 40
	maxProbeMessageRunes = 16000
)

type openAIModelsResponse struct {
	Data []struct {
		ID string `json:"id"`
	} `json:"data"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type aiModelsResult struct {
	APIUrl    string   `json:"apiUrl"`
	Models    []string `json:"models"`
	LatencyMs int64    `json:"latencyMs"`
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
	if req.Temperature >= 0 && req.Temperature <= 2 {
		cfg["temperature"] = strconv.FormatFloat(req.Temperature, 'f', -1, 64)
	}
	if req.MaxTokens > 0 {
		cfg["max_tokens"] = strconv.Itoa(req.MaxTokens)
	}
	return cfg
}

func (req aiProbeRequest) chatEndpoint() string {
	if req.Provider == "openai" {
		return strings.TrimRight(req.APIUrl, "/") + "/chat/completions"
	}
	return req.Provider
}

func (req aiProbeRequest) probeMessages() ([]provider.Message, error) {
	if len(req.Messages) > maxProbeMessages {
		return nil, fmt.Errorf("messages must contain at most %d items", maxProbeMessages)
	}

	messages := make([]provider.Message, 0, len(req.Messages)+2)
	if sp := strings.TrimSpace(req.SystemPrompt); sp != "" {
		messages = append(messages, provider.Message{Role: "system", Content: sp})
	}
	for i, message := range req.Messages {
		role := strings.TrimSpace(message.Role)
		if role != "user" && role != "assistant" {
			return nil, fmt.Errorf("messages[%d].role must be user or assistant", i)
		}
		if strings.TrimSpace(message.Content) == "" {
			return nil, fmt.Errorf("messages[%d].content is required", i)
		}
		if len([]rune(message.Content)) > maxProbeMessageRunes {
			return nil, fmt.Errorf("messages[%d].content is too long", i)
		}
		messages = append(messages, provider.Message{Role: role, Content: message.Content})
	}
	if userMessage := strings.TrimSpace(req.UserMessage); userMessage != "" {
		messages = append(messages, provider.Message{Role: "user", Content: req.UserMessage})
	}
	if len(messages) == 0 || messages[len(messages)-1].Role != "user" {
		return nil, fmt.Errorf("the conversation must end with a user message")
	}
	return messages, nil
}

func writeAIChatError(w http.ResponseWriter, req aiProbeRequest, err error, started time.Time, modelsResult *aiModelsResult) {
	status := http.StatusBadGateway
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		status = http.StatusGatewayTimeout
	}

	endpoint := req.chatEndpoint()
	prefix := "chat verification failed"
	if modelsResult != nil {
		prefix = "model discovery succeeded, but chat verification failed"
	}
	target := fmt.Sprintf("at %s", endpoint)
	if strings.TrimSpace(req.Model) != "" {
		target = fmt.Sprintf("for model %q at %s", req.Model, endpoint)
	}
	msg := fmt.Sprintf("%s %s: %v", prefix, target, err)
	data := map[string]any{
		"stage":     "chat",
		"endpoint":  endpoint,
		"model":     req.Model,
		"latencyMs": time.Since(started).Milliseconds(),
	}
	if modelsResult != nil {
		data["modelsEndpoint"] = strings.TrimRight(modelsResult.APIUrl, "/") + "/models"
	}
	writeJSON(w, status, apiResponse{Code: false, Msg: msg, Data: data})
}

func (c *ControlServer) prepareAIProbe(req aiProbeRequest) (aiProbeRequest, error) {
	req.Provider = strings.TrimSpace(req.Provider)
	if req.Provider == "" {
		return req, fmt.Errorf("provider is required")
	}
	if strings.Contains(req.APIToken, "****") {
		if req.TemplateID <= 0 || c.aiTemplateStore == nil {
			return req, fmt.Errorf("saved token is unavailable; enter a new token")
		}
		tmpl, err := c.aiTemplateStore.GetByIDUnmasked(req.TemplateID)
		if err != nil || tmpl == nil {
			return req, fmt.Errorf("saved token is unavailable; enter a new token")
		}
		req.APIToken = tmpl.APIToken
	}
	if req.Provider == "openai" {
		normalized, err := aiendpoint.NormalizeOpenAIBaseURL(req.APIUrl)
		if err != nil {
			return req, err
		}
		req.APIUrl = normalized
	}
	return req, nil
}

func fetchOpenAIModels(ctx context.Context, req aiProbeRequest) (aiModelsResult, error) {
	start := time.Now()
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, req.APIUrl+"/models", nil)
	if err != nil {
		return aiModelsResult{}, err
	}
	httpReq.Header.Set("Accept", "application/json")
	if req.APIToken != "" {
		httpReq.Header.Set("Authorization", "Bearer "+req.APIToken)
	}

	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return aiModelsResult{}, fmt.Errorf("model discovery failed: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return aiModelsResult{}, fmt.Errorf("model discovery failed: %w", err)
	}

	var payload openAIModelsResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return aiModelsResult{}, fmt.Errorf("model discovery failed: upstream HTTP %d returned non-JSON", resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message := strings.TrimSpace(func() string {
			if payload.Error != nil {
				return payload.Error.Message
			}
			return ""
		}())
		if message != "" {
			return aiModelsResult{}, fmt.Errorf("model discovery failed: upstream HTTP %d: %s", resp.StatusCode, message)
		}
		return aiModelsResult{}, fmt.Errorf("model discovery failed: upstream HTTP %d", resp.StatusCode)
	}

	models := make([]string, 0, len(payload.Data))
	seen := make(map[string]struct{}, len(payload.Data))
	for _, item := range payload.Data {
		id := strings.TrimSpace(item.ID)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		models = append(models, id)
	}
	sort.Strings(models)
	return aiModelsResult{APIUrl: req.APIUrl, Models: models, LatencyMs: time.Since(start).Milliseconds()}, nil
}

// handleAIModels discovers models from an OpenAI-compatible /v1/models
// endpoint. A model can still be entered manually when a gateway does not
// expose model discovery. POST /api/ai/models.
func (c *ControlServer) handleAIModels(w http.ResponseWriter, r *http.Request) {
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
	req, err := c.prepareAIProbe(req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
		return
	}
	if req.Provider != "openai" {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "model discovery is only supported for OpenAI-compatible providers"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	result, err := fetchOpenAIModels(ctx, req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, apiResponse{Code: false, Msg: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: result})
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

	req, err := c.prepareAIProbe(req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
		return
	}
	name := req.Provider
	var modelsResult *aiModelsResult
	var modelsError string
	if name == "openai" {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		result, modelErr := fetchOpenAIModels(ctx, req)
		cancel()
		if modelErr != nil {
			modelsError = modelErr.Error()
		} else {
			modelsResult = &result
			if strings.TrimSpace(req.Model) == "" && len(result.Models) == 1 {
				req.Model = result.Models[0]
			}
		}
	}
	if strings.TrimSpace(req.Model) == "" && name == "openai" {
		msg := "select a model before testing the chat endpoint"
		if modelsResult != nil && len(modelsResult.Models) > 0 {
			msg = fmt.Sprintf("%d models were discovered; select the model to test", len(modelsResult.Models))
		} else if modelsError != "" {
			msg = modelsError + "; " + msg
		}
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: msg})
		return
	}

	cfg := req.providerConfig()
	p, err := provider.Get(name, cfg)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), aiHealthChatTimeout)
	defer cancel()

	start := time.Now()
	_, _, err = p.Chat(ctx, []provider.Message{{Role: "user", Content: "hi"}}, cfg)
	if err != nil {
		writeAIChatError(w, req, err, start, modelsResult)
		return
	}

	data := map[string]any{"latencyMs": time.Since(start).Milliseconds(), "model": req.Model}
	if modelsResult != nil {
		data["apiUrl"] = modelsResult.APIUrl
		data["models"] = modelsResult.Models
	} else if name == "openai" {
		data["apiUrl"] = req.APIUrl
	}
	if modelsError != "" {
		data["modelsError"] = modelsError
	}
	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: data})
}

// handleAITestChat performs a stateless, optionally multi-turn chat against
// the configured provider. It does NOT write to any memory store.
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

	req, err := c.prepareAIProbe(req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
		return
	}
	name := req.Provider
	messages, err := req.probeMessages()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
		return
	}

	cfg := req.providerConfig()
	p, err := provider.Get(name, cfg)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), aiTestChatTimeout)
	defer cancel()

	start := time.Now()
	reply, usage, err := p.Chat(ctx, messages, cfg)
	if err != nil {
		writeAIChatError(w, req, err, start, nil)
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: map[string]any{
		"reply":     reply,
		"latencyMs": time.Since(start).Milliseconds(),
		"model":     req.Model,
		"usage": map[string]int{
			"promptTokens":     usage.PromptTokens,
			"completionTokens": usage.CompletionTokens,
			"totalTokens":      usage.TotalTokens,
		},
	}})
}
