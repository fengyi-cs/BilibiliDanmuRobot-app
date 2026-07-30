package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/xbclub/BilibiliDanmuRobot-Core/config"
	"gopkg.in/yaml.v3"

	"bili_danmaku/internal/aitemplate"
	"bili_danmaku/internal/alert"
	"bili_danmaku/internal/behaviorprofile"
	"bili_danmaku/internal/botaccount"
	"bili_danmaku/internal/diag"
	"bili_danmaku/internal/runner"
	"bili_danmaku/internal/startup"
)

const defaultAddr = "127.0.0.1:9876"
const envAddr = "BDR_API_ADDR"
const envToken = "BDR_API_TOKEN"
const envWebDir = "BDR_WEB_DIR"
const envVersion = "BDR_VERSION"

type ControlServer struct {
	srv     *http.Server
	manager *runner.InstanceManager

	alertStore  *alert.Store
	alertEngine *alert.Engine

	aiTemplateStore *aitemplate.Store

	behaviorProfileStore *behaviorprofile.Store

	botAccountStore    *botaccount.Store
	workerControlToken string
}

func NewControlServer(manager *runner.InstanceManager, alertStore *alert.Store, alertEngine *alert.Engine, aiTemplateStore *aitemplate.Store, behaviorProfileStore *behaviorprofile.Store) *ControlServer {
	return &ControlServer{
		manager:              manager,
		alertStore:           alertStore,
		alertEngine:          alertEngine,
		aiTemplateStore:      aiTemplateStore,
		behaviorProfileStore: behaviorProfileStore,
	}
}

func (c *ControlServer) Start() error {
	if c.manager == nil {
		return errors.New("instance manager not initialized")
	}
	startTime = time.Now()
	dataDir := strings.TrimSpace(os.Getenv(envDataDir))
	if dataDir == "" {
		if wd, err := os.Getwd(); err == nil {
			dataDir = wd
		}
	}
	store, err := botaccount.Open(dataDir)
	if err != nil {
		return err
	}
	c.botAccountStore = store

	if c.aiTemplateStore != nil {
		c.manager.SetAITemplateStore(c.aiTemplateStore)
	}

	if c.behaviorProfileStore != nil {
		c.manager.SetBehaviorProfileStore(c.behaviorProfileStore)
	}

	addr := resolveAddr()
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	workerToken, err := newWorkerControlToken()
	if err != nil {
		_ = ln.Close()
		return fmt.Errorf("create worker control token: %w", err)
	}
	c.workerControlToken = workerToken
	c.manager.SetWorkerControl(workerControlURL(ln.Addr()), workerToken)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/healthz", c.handleHealthz)
	mux.HandleFunc("/api/version", c.handleVersion)
	mux.HandleFunc("/api/auth/login", c.handleAuthLogin)
	mux.HandleFunc("/api/auth/qrcode", c.handleAuthQRCode)
	mux.HandleFunc("/api/auth/qrcode/poll", c.handleAuthQRCodePoll)
	mux.HandleFunc("/api/auth/status", c.handleAuthStatus)
	mux.HandleFunc("/api/auth/userinfo", c.handleAuthUserInfo)
	mux.HandleFunc("/api/auth/logout", c.handleAuthLogout)
	mux.HandleFunc("/api/instances", c.handleInstances)
	mux.HandleFunc("/api/instances/index", c.handleIndex)
	mux.HandleFunc("/api/instances/start-all", c.handleStartAll)
	mux.HandleFunc("/api/instances/stop-all", c.handleStopAll)
	mux.HandleFunc("/api/instances/", c.handleInstance)
	mux.HandleFunc("/api/monitor/overview", c.handleMonitorOverview)
	mux.HandleFunc("/api/monitor/instances", c.handleMonitorInstances)
	mux.HandleFunc("/api/monitor/instance", c.handleMonitorInstance)
	mux.HandleFunc("/api/alert/rules", c.handleAlertRules)
	mux.HandleFunc("/api/alert/rules/", c.handleAlertRule)
	mux.HandleFunc("/api/alert/alerts", c.handleAlerts)
	mux.HandleFunc("/api/alert/alerts/", c.handleAlertAck)
	mux.HandleFunc("/api/ai/templates", c.handleAITemplates)
	mux.HandleFunc("/api/ai/templates/", c.handleAITemplate)
	mux.HandleFunc("/api/behavior/profiles", c.handleBehaviorProfiles)
	mux.HandleFunc("/api/behavior/profiles/", c.handleBehaviorProfile)
	mux.HandleFunc("/api/internal/runtime-command", c.handleWorkerRuntimeCommand)
	mux.HandleFunc("/api/config/default", c.handleDefaultConfig)
	mux.HandleFunc("/api/config/default/validate", c.handleDefaultValidate)
	mux.HandleFunc("/api/config/default/history", c.handleDefaultHistory)
	mux.HandleFunc("/api/config/default/rollback", c.handleDefaultRollback)
	mux.HandleFunc("/api/diag/export", c.handleDiagExport)
	mux.HandleFunc("/api/logs", c.handleLogFiles)
	mux.HandleFunc("/api/logs/", c.handleLogContent)
	mux.HandleFunc("/api/bot-accounts", c.handleBotAccounts)
	mux.HandleFunc("/api/bot-accounts/", c.handleBotAccount)
	mux.HandleFunc("/api/system/info", c.handleSystemInfo)
	mux.HandleFunc("/api/ai/test/health", withWriteDeadline(40*time.Second, c.handleAITestHealth))
	mux.HandleFunc("/api/ai/test/chat", withWriteDeadline(40*time.Second, c.handleAITestChat))
	mux.HandleFunc("/api/ai/models", withWriteDeadline(15*time.Second, c.handleAIModels))
	mux.HandleFunc("/api/ai/stats", c.handleAIStats)
	if webRoot := resolveWebRoot(); webRoot != "" {
		c.registerWebConsole(mux, webRoot)
	}
	c.srv = &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		_ = c.srv.Serve(ln)
	}()
	return nil
}

func (c *ControlServer) handleHealthz(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}
	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: map[string]string{"status": "ok"}})
}

func (c *ControlServer) handleVersion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}
	ver := os.Getenv(envVersion)
	if strings.TrimSpace(ver) == "" {
		ver = "unknown"
	}
	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: map[string]string{"version": ver}})
}

func (c *ControlServer) Shutdown(ctx context.Context) error {
	if c.srv == nil {
		return nil
	}
	return c.srv.Shutdown(ctx)
}

type apiResponse struct {
	Code bool   `json:"code"`
	Msg  string `json:"msg,omitempty"`
	Data any    `json:"data,omitempty"`
}

func (c *ControlServer) handleInstances(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}
	items := c.manager.ListAll()
	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: items})
}

// validateBindings checks that non-zero aiTemplateId / behaviorProfileId refer
// to rows that actually exist, so a bad binding fails fast at bind time rather
// than silently at worker start. Zero means "no binding" and is allowed
// (instances may run on their stored inline config for backward compatibility).
// When a store is unavailable the corresponding check is skipped.
func (c *ControlServer) validateBindings(aiTemplateId, behaviorProfileId int64) error {
	if aiTemplateId != 0 && c.aiTemplateStore != nil {
		t, err := c.aiTemplateStore.GetByID(aiTemplateId)
		if err != nil {
			return fmt.Errorf("validate ai template %d: %w", aiTemplateId, err)
		}
		if t == nil {
			return fmt.Errorf("ai template %d not found", aiTemplateId)
		}
	}
	if behaviorProfileId != 0 && c.behaviorProfileStore != nil {
		p, err := c.behaviorProfileStore.GetByID(behaviorProfileId)
		if err != nil {
			return fmt.Errorf("validate behavior profile %d: %w", behaviorProfileId, err)
		}
		if p == nil {
			return fmt.Errorf("behavior profile %d not found", behaviorProfileId)
		}
	}
	return nil
}

func (c *ControlServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		items := c.manager.ListAll()
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: items})
		return
	case http.MethodPost:
		var req struct {
			RoomId            int    `json:"roomId"`
			Alias             string `json:"alias"`
			Enabled           bool   `json:"enabled"`
			BotAccountId      string `json:"botAccountId,omitempty"`
			AiTemplateId      int64  `json:"aiTemplateId,omitempty"`
			BehaviorProfileId int64  `json:"behaviorProfileId,omitempty"`
			DebugMode         bool   `json:"debugMode,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid json"})
			return
		}
		if err := c.validateBindings(req.AiTemplateId, req.BehaviorProfileId); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		if err := c.manager.AddInstance(req.RoomId, req.Alias, req.Enabled, req.BotAccountId, req.AiTemplateId, req.BehaviorProfileId, req.DebugMode); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true})
		return
	case http.MethodPut:
		var req struct {
			RoomId            int     `json:"roomId"`
			Alias             string  `json:"alias"`
			Enabled           bool    `json:"enabled"`
			BotAccountId      *string `json:"botAccountId,omitempty"`
			AiTemplateId      *int64  `json:"aiTemplateId,omitempty"`
			BehaviorProfileId *int64  `json:"behaviorProfileId,omitempty"`
			DebugMode         *bool   `json:"debugMode,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid json"})
			return
		}
		var aiToCheck, bpToCheck int64
		if req.AiTemplateId != nil {
			aiToCheck = *req.AiTemplateId
		}
		if req.BehaviorProfileId != nil {
			bpToCheck = *req.BehaviorProfileId
		}
		if err := c.validateBindings(aiToCheck, bpToCheck); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		if err := c.manager.UpdateInstance(req.RoomId, req.Alias, req.Enabled, req.BotAccountId, req.AiTemplateId, req.BehaviorProfileId, req.DebugMode); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true})
		return
	case http.MethodDelete:
		roomIdStr := strings.TrimSpace(r.URL.Query().Get("roomId"))
		roomId, err := strconv.Atoi(roomIdStr)
		if err != nil || roomId <= 0 {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid roomId"})
			return
		}
		_ = c.manager.Remove(roomId)
		writeJSON(w, http.StatusOK, apiResponse{Code: true})
		return
	default:
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}
}

func (c *ControlServer) handleStartAll(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}
	items := c.manager.StartAll()
	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: items})
}

func (c *ControlServer) handleStopAll(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}
	items := c.manager.StopAll()
	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: items})
}

func (c *ControlServer) handleDefaultConfig(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	configPath := startup.ResolveDefaultConfigPath()
	switch r.Method {
	case http.MethodGet:
		var cfg config.Config
		if err := startup.LoadConfigFrom(configPath, &cfg); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		cfg.RoomId = 0
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: cfg})
		return
	case http.MethodPut:
		body, err := io.ReadAll(r.Body)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid body"})
			return
		}
		var cfg config.Config
		if err := json.Unmarshal(body, &cfg); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid json"})
			return
		}
		cfg.RoomId = 0
		if err := startup.ValidateDefaultConfig(cfg); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		data, err := yaml.Marshal(&cfg)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid config"})
			return
		}
		if err := startup.WriteConfigWithHistory(configPath, data, 10); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		c.manager.MarkAllConfigPendingRestart()
		writeJSON(w, http.StatusOK, apiResponse{Code: true})
		return
	default:
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}
}

func (c *ControlServer) handleDefaultValidate(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid body"})
		return
	}
	var cfg config.Config
	if err := json.Unmarshal(body, &cfg); err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid json"})
		return
	}
	cfg.RoomId = 0
	if err := startup.ValidateDefaultConfig(cfg); err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, apiResponse{Code: true})
}

func (c *ControlServer) handleDefaultHistory(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}
	items, err := startup.ListHistory(startup.ResolveDefaultConfigPath())
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: items})
}

func (c *ControlServer) handleDefaultRollback(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid json"})
		return
	}
	if err := startup.RollbackConfig(startup.ResolveDefaultConfigPath(), req.Name); err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
		return
	}
	c.manager.MarkAllConfigPendingRestart()
	writeJSON(w, http.StatusOK, apiResponse{Code: true})
}

func (c *ControlServer) handleDiagExport(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}
	configPaths := []string{startup.ResolveDefaultConfigPath()}
	items := c.manager.ListAll()
	for _, item := range items {
		configPaths = append(configPaths, startup.InstanceConfigPath(item.RoomId))
	}
	data, err := diag.Export(diag.ExportOptions{
		ConfigPaths: configPaths,
		LogDir:      "./logs",
		MaxLogBytes: 2 * 1024 * 1024,
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename=diag.zip")
	_, _ = w.Write(data)
}

func (c *ControlServer) handleInstance(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/instances/")
	path = strings.Trim(path, "/")
	if path == "" {
		writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "instance not found"})
		return
	}
	parts := strings.Split(path, "/")
	roomID, err := strconv.Atoi(parts[0])
	if err != nil || roomID <= 0 {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid roomId"})
		return
	}

	if len(parts) == 1 {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
			return
		}
		status, ok := c.manager.Status(roomID)
		if !ok {
			writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "instance not found"})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: status})
		return
	}

	action := parts[1]
	switch action {
	case "start":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
			return
		}
		status, err := c.manager.Start(roomID)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: status})
	case "stop":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
			return
		}
		status, err := c.manager.Stop(roomID)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: status})
	case "restart":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
			return
		}
		status, err := c.manager.Restart(roomID)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: status})
	case "config":
		if r.Method == http.MethodGet {
			cfg, err := c.manager.GetRoomConfig(roomID)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: cfg})
			return
		}
		if r.Method != http.MethodPut {
			writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid body"})
			return
		}
		var cfg map[string]any
		if err := json.Unmarshal(body, &cfg); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid json"})
			return
		}
		normalized, err := c.manager.SaveRoomConfig(roomID, cfg)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: normalized})
	case "validate":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid body"})
			return
		}
		var cfg map[string]any
		if err := json.Unmarshal(body, &cfg); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid json"})
			return
		}
		if err := c.manager.ValidateRoomConfig(roomID, cfg); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true})
	case "history":
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
			return
		}
		items, err := c.manager.History(roomID)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: items})
	case "rollback":
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
			return
		}
		var req struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid json"})
			return
		}
		if err := c.manager.Rollback(roomID, req.Name); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true})
	default:
		writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "unknown action"})
	}
}

func resolveAddr() string {
	addr := strings.TrimSpace(os.Getenv(envAddr))
	if addr == "" {
		return defaultAddr
	}
	return addr
}

func resolveWebRoot() string {
	return strings.TrimSpace(os.Getenv(envWebDir))
}

func (c *ControlServer) registerWebConsole(mux *http.ServeMux, webRoot string) {
	root := filepath.Clean(webRoot)
	indexPath := filepath.Join(root, "index.html")
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		clean := path.Clean("/" + r.URL.Path)
		clean = strings.TrimPrefix(clean, "/")
		requested := filepath.Join(root, filepath.FromSlash(clean))
		if info, err := os.Stat(requested); err == nil && !info.IsDir() {
			http.ServeFile(w, r, requested)
			return
		}
		http.ServeFile(w, r, indexPath)
	})
}

func checkAuth(r *http.Request) bool {
	// v1.7 rule: auth is REQUIRED unless a valid session token is provided, or a
	// legacy BDR_API_TOKEN is configured and matched.
	if bearer := parseBearerToken(r.Header.Get("Authorization")); bearer != "" {
		if _, ok := sessions.Validate(bearer); ok {
			return true
		}
		legacy := strings.TrimSpace(os.Getenv(envToken))
		if legacy != "" && bearer == legacy {
			return true
		}
	}

	legacy := strings.TrimSpace(os.Getenv(envToken))
	if legacy != "" {
		if header := strings.TrimSpace(r.Header.Get("X-Auth-Token")); header != "" {
			return header == legacy
		}
	}

	// No session + no legacy token configured.
	return false
}

func parseBearerToken(authorizationHeader string) string {
	h := strings.TrimSpace(authorizationHeader)
	if h == "" {
		return ""
	}
	lower := strings.ToLower(h)
	if !strings.HasPrefix(lower, "bearer ") {
		return ""
	}
	return strings.TrimSpace(h[len("bearer "):])
}

func writeJSON(w http.ResponseWriter, status int, payload apiResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
