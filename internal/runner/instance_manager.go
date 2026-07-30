package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/xbclub/BilibiliDanmuRobot-Core/config"
	"github.com/zeromicro/go-zero/core/logx"
	"gopkg.in/yaml.v3"

	"bili_danmaku/internal/aitemplate"
	"bili_danmaku/internal/behaviorprofile"
	"bili_danmaku/internal/startup"
)

// aiTemplateGetter is the subset of aitemplate.Store used by InstanceManager.
// Kept as a local interface so the runner package does not depend on the
// concrete store beyond what it needs.
type aiTemplateGetter interface {
	GetByIDUnmasked(id int64) (*aitemplate.AITemplate, error)
}

type InstanceState string

const (
	InstanceStopped  InstanceState = "stopped"
	InstanceStarting InstanceState = "starting"
	InstanceRunning  InstanceState = "running"
	InstanceStopping InstanceState = "stopping"
	InstanceFailed   InstanceState = "failed"
	InstanceBackoff  InstanceState = "backoff"
)

type InstanceStatus struct {
	RoomId               int           `json:"roomId"`
	Alias                string        `json:"alias,omitempty"`
	Enabled              bool          `json:"enabled"`
	BotAccountId         string        `json:"botAccountId,omitempty"`
	AiTemplateId         int64         `json:"aiTemplateId,omitempty"`
	BehaviorProfileId    int64         `json:"behaviorProfileId,omitempty"`
	DebugMode            bool          `json:"debugMode,omitempty"`
	State                InstanceState `json:"state"`
	Pid                  int           `json:"pid,omitempty"`
	RestartCount         int           `json:"restartCount"`
	BackoffSecs          int           `json:"backoffSecs"`
	MaxRetries           int           `json:"maxRetries"`
	LastError            string        `json:"lastError,omitempty"`
	BackoffUntil         time.Time     `json:"backoffUntil,omitempty"`
	LastHeartbeat        time.Time     `json:"lastHeartbeat,omitempty"`
	LastReload           time.Time     `json:"lastReload,omitempty"`
	ConfigPendingRestart bool          `json:"configPendingRestart,omitempty"`
	Runtime              *RuntimeState `json:"runtime,omitempty"`
	UpdatedAt            time.Time     `json:"updatedAt"`
}

type BackoffPolicy struct {
	Min    time.Duration
	Max    time.Duration
	Factor float64
}

func (p BackoffPolicy) Duration(attempt int) time.Duration {
	if attempt <= 0 {
		return p.Min
	}
	duration := float64(p.Min)
	for i := 1; i < attempt; i++ {
		duration *= p.Factor
		if duration >= float64(p.Max) {
			return p.Max
		}
	}
	if duration > float64(p.Max) {
		return p.Max
	}
	return time.Duration(duration)
}

type InstanceManager struct {
	mu           sync.Mutex
	instances    map[int]*managedInstance
	defaultPath  string
	instancesDir string
	indexPath    string
	index        instanceIndex
	// Serializes token routing + cmd.Start() to avoid races on token/bili_token.*
	tokenStartMu       sync.Mutex
	backoff            BackoffPolicy
	maxRetries         int
	exePath            string
	workDir            string
	runtimeDir         string
	workerControlURL   string
	workerControlToken string

	aiTemplateStore      aiTemplateGetter
	behaviorProfileStore *behaviorprofile.Store
}

type managedInstance struct {
	mu                   sync.Mutex
	manager              *InstanceManager
	roomId               int
	botAccountId         string
	state                InstanceState
	restartCount         int
	lastErr              string
	backoffUntil         time.Time
	lastHeartbeat        time.Time
	lastReload           time.Time
	configPendingRestart bool
	updatedAt            time.Time
	config               config.Config
	cmd                  *exec.Cmd
	pid                  int
	loopCancel           context.CancelFunc
	loopDone             chan struct{}
}

func NewInstanceManager(defaultPath, instancesDir string) *InstanceManager {
	exe, _ := os.Executable()
	wd, _ := os.Getwd()
	if env := os.Getenv("BDR_DATA_DIR"); env != "" {
		wd = env
	}
	resolve := func(base, p string) string {
		if p == "" {
			return ""
		}
		if filepath.IsAbs(p) {
			return p
		}
		return filepath.Join(base, p)
	}
	defaultPath = resolve(wd, defaultPath)
	instancesDir = resolve(wd, instancesDir)
	manager := &InstanceManager{
		instances:    make(map[int]*managedInstance),
		defaultPath:  defaultPath,
		instancesDir: instancesDir,
		indexPath:    filepath.Join(instancesDir, "index.json"),
		exePath:      exe,
		workDir:      wd,
		runtimeDir:   filepath.Join(instancesDir, "_runtime"),
		backoff: BackoffPolicy{
			Min:    2 * time.Second,
			Max:    1 * time.Minute,
			Factor: 2,
		},
		maxRetries: 6,
	}
	if err := manager.loadIndex(); err != nil {
		logx.Errorf("load instance index failed: %v", err)
	}
	return manager
}

// SetAITemplateStore wires the AI template store used to expand the AI subtree
// of a worker's runtime config at start time.
func (m *InstanceManager) SetAITemplateStore(store *aitemplate.Store) {
	m.mu.Lock()
	m.aiTemplateStore = store
	m.mu.Unlock()
}

func (m *InstanceManager) SetBehaviorProfileStore(store *behaviorprofile.Store) {
	m.mu.Lock()
	m.behaviorProfileStore = store
	m.mu.Unlock()
}

// SetWorkerControl configures the private callback used by workers to ask the
// control plane to persist live-room management commands.
func (m *InstanceManager) SetWorkerControl(url, token string) {
	m.mu.Lock()
	m.workerControlURL = strings.TrimSpace(url)
	m.workerControlToken = strings.TrimSpace(token)
	m.mu.Unlock()
}

// getAiTemplateId returns the AI template id bound to roomId in the index, or 0.
func (m *InstanceManager) getAiTemplateId(roomId int) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, e := range m.index.Instances {
		if e.RoomId == roomId {
			return e.AiTemplateId
		}
	}
	return 0
}

func (m *InstanceManager) getBehaviorProfileId(roomId int) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, e := range m.index.Instances {
		if e.RoomId == roomId {
			return e.BehaviorProfileId
		}
	}
	return 0
}

// BehaviorProfileID returns the behavior profile currently bound to a room.
func (m *InstanceManager) BehaviorProfileID(roomId int) int64 {
	return m.getBehaviorProfileId(roomId)
}

func (m *InstanceManager) getDebugMode(roomId int) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, entry := range m.index.Instances {
		if entry.RoomId == roomId {
			return entry.DebugMode
		}
	}
	return false
}

func (m *InstanceManager) List() []InstanceStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	items := make([]InstanceStatus, 0, len(m.instances))
	for _, inst := range m.instances {
		items = append(items, inst.status())
	}
	return items
}

func (m *InstanceManager) ListAll() []InstanceStatus {
	entries := m.listIndexEntries()
	items := make([]InstanceStatus, 0, len(entries))
	for _, entry := range entries {
		status, ok := m.Status(entry.RoomId)
		if !ok {
			status = InstanceStatus{RoomId: entry.RoomId, State: InstanceStopped, UpdatedAt: time.Now()}
		}
		status.Alias = entry.Alias
		status.Enabled = entry.Enabled
		status.BotAccountId = entry.BotAccountId
		status.AiTemplateId = entry.AiTemplateId
		status.BehaviorProfileId = entry.BehaviorProfileId
		status.DebugMode = entry.DebugMode
		status.MaxRetries = m.maxRetries
		if status.State == InstanceRunning || status.State == InstanceStarting {
			if runtimeState, err := ReadRuntimeState(m.runtimeDir, entry.RoomId); err == nil && runtimeState.Phase != RuntimePhaseStopped {
				status.Runtime = runtimeState
			}
		}
		if !status.LastHeartbeat.IsZero() && time.Since(status.LastHeartbeat) > 30*time.Second {
			status.LastError = "heartbeat stale"
		}
		items = append(items, status)
	}
	return items
}

func (m *InstanceManager) Status(roomId int) (InstanceStatus, bool) {
	m.mu.Lock()
	inst, ok := m.instances[roomId]
	maxRetries := m.maxRetries
	m.mu.Unlock()
	if !ok {
		return InstanceStatus{}, false
	}
	status := inst.status()
	status.MaxRetries = maxRetries
	for _, entry := range m.listIndexEntries() {
		if entry.RoomId != roomId {
			continue
		}
		status.Alias = entry.Alias
		status.Enabled = entry.Enabled
		status.BotAccountId = entry.BotAccountId
		status.AiTemplateId = entry.AiTemplateId
		status.BehaviorProfileId = entry.BehaviorProfileId
		status.DebugMode = entry.DebugMode
		break
	}
	if status.State == InstanceRunning || status.State == InstanceStarting {
		if runtimeState, err := ReadRuntimeState(m.runtimeDir, roomId); err == nil && runtimeState.Phase != RuntimePhaseStopped {
			status.Runtime = runtimeState
		}
	}
	return status, true
}

func (m *InstanceManager) Start(roomId int) (InstanceStatus, error) {
	if roomId <= 0 {
		return InstanceStatus{}, errors.New("roomId must be positive")
	}

	// Start requires an existing index entry with a bound bot account.
	var entry instanceEntry
	found := false
	for _, e := range m.listIndexEntries() {
		if e.RoomId == roomId {
			entry = e
			found = true
			break
		}
	}
	if !found {
		return InstanceStatus{}, fmt.Errorf("instance %d not found in index; add it first and bind a bot account", roomId)
	}
	botAccountId := entry.BotAccountId
	if botAccountId == "" {
		return InstanceStatus{}, fmt.Errorf("instance %d has no bound bot account; bind botAccountId before starting", roomId)
	}
	// Fail fast if the per-bot cookie files are missing.
	srcTokenDir := filepath.Join(m.workDir, "token", "bot_accounts", botAccountId)
	srcTxt := filepath.Join(srcTokenDir, "bili_token.txt")
	srcJSON := filepath.Join(srcTokenDir, "bili_token.json")
	if _, err := os.Stat(srcTxt); err != nil {
		return InstanceStatus{}, fmt.Errorf("bot account %s cookie missing (%s): %w", botAccountId, filepath.ToSlash(filepath.Join("token", "bot_accounts", botAccountId, "bili_token.txt")), err)
	}
	if _, err := os.Stat(srcJSON); err != nil {
		return InstanceStatus{}, fmt.Errorf("bot account %s cookie missing (%s): %w", botAccountId, filepath.ToSlash(filepath.Join("token", "bot_accounts", botAccountId, "bili_token.json")), err)
	}

	defaultPath := m.defaultPath
	if defaultPath == "" {
		defaultPath = startup.ResolveDefaultConfigPath()
	}
	instancePath := filepath.Join(m.instancesDir, fmt.Sprintf("%d.yaml", roomId))
	merged, err := startup.LoadMergedConfig(defaultPath, instancePath)
	if err != nil {
		return InstanceStatus{}, err
	}
	if merged.RoomId != 0 && merged.RoomId != roomId {
		return InstanceStatus{}, fmt.Errorf("instance config roomId mismatch: %d", merged.RoomId)
	}
	merged.RoomId = roomId
	if err := startup.ValidateConfig(merged); err != nil {
		return InstanceStatus{}, err
	}

	inst := m.getOrCreate(roomId)
	inst.mu.Lock()
	inst.config = merged
	inst.botAccountId = botAccountId
	inst.mu.Unlock()

	inst.ensureLoop(m.backoff, m.maxRetries)
	m.setIndexEnabled(roomId, true)
	return inst.status(), nil
}

func (m *InstanceManager) GetConfig(roomId int) (config.Config, error) {
	defaultPath := m.defaultPath
	if defaultPath == "" {
		defaultPath = startup.ResolveDefaultConfigPath()
	}
	instancePath := filepath.Join(m.instancesDir, fmt.Sprintf("%d.yaml", roomId))
	merged, err := startup.LoadMergedConfig(defaultPath, instancePath)
	if err != nil {
		return merged, err
	}
	if merged.RoomId == 0 {
		merged.RoomId = roomId
	}
	return merged, nil
}

// GetRoomConfig returns the editable room document. Values supplied by bound
// behavior profiles and AI templates are deliberately omitted: those resources
// are authoritative and are injected only when the worker config is built.
func (m *InstanceManager) GetRoomConfig(roomId int) (map[string]any, error) {
	cfg, err := m.GetConfig(roomId)
	if err != nil {
		return nil, err
	}
	data, err := json.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	values := make(map[string]any)
	if err := json.Unmarshal(data, &values); err != nil {
		return nil, err
	}
	m.stripBoundResourceFields(roomId, values)
	setConfigValue(values, "RoomId", roomId)
	return values, nil
}

// ReadInstanceConfig returns the persisted room-level source document without
// merging defaults. It is used by one-time migrations that need to distinguish
// legacy inline behavior from the current room-only format.
func (m *InstanceManager) ReadInstanceConfig(roomId int) ([]byte, error) {
	if roomId <= 0 {
		return nil, errors.New("roomId must be positive")
	}
	return os.ReadFile(filepath.Join(m.instancesDir, fmt.Sprintf("%d.yaml", roomId)))
}

// SaveRoomConfig persists a room-only source document after validating it on
// top of the default config. Resource-owned fields are removed server-side so
// direct API clients cannot create a second, stale copy of profile/template
// settings in the room file.
func (m *InstanceManager) SaveRoomConfig(roomId int, values map[string]any) (map[string]any, error) {
	if roomId <= 0 {
		return nil, errors.New("roomId must be positive")
	}
	normalized, data, err := m.normalizeRoomConfig(roomId, values)
	if err != nil {
		return nil, err
	}
	instancePath := filepath.Join(m.instancesDir, fmt.Sprintf("%d.yaml", roomId))
	if err := startup.WriteConfigWithHistory(instancePath, data, 10); err != nil {
		return nil, err
	}
	m.ensureIndexEntry(roomId)
	m.markConfigPendingRestart(roomId)
	return normalized, nil
}

func (m *InstanceManager) markConfigPendingRestart(roomId int) {
	m.mu.Lock()
	inst := m.instances[roomId]
	m.mu.Unlock()
	if inst == nil {
		return
	}
	inst.mu.Lock()
	if inst.state == InstanceRunning || inst.state == InstanceStarting {
		inst.configPendingRestart = true
		inst.updatedAt = time.Now()
	}
	inst.mu.Unlock()
}

func (m *InstanceManager) MarkAllConfigPendingRestart() {
	for _, entry := range m.listIndexEntries() {
		m.markConfigPendingRestart(entry.RoomId)
	}
}

func (m *InstanceManager) MarkAITemplatePendingRestart(templateId int64) {
	for _, entry := range m.listIndexEntries() {
		if entry.AiTemplateId == templateId {
			m.markConfigPendingRestart(entry.RoomId)
		}
	}
}

func (m *InstanceManager) MarkBehaviorProfilePendingRestart(profileId int64) {
	for _, entry := range m.listIndexEntries() {
		if entry.BehaviorProfileId == profileId {
			m.markConfigPendingRestart(entry.RoomId)
		}
	}
}

func (m *InstanceManager) MarkBehaviorProfilePendingRestartExcept(profileId int64, appliedRoomId int) {
	for _, entry := range m.listIndexEntries() {
		if entry.BehaviorProfileId == profileId && entry.RoomId != appliedRoomId {
			m.markConfigPendingRestart(entry.RoomId)
		}
	}
}

func (m *InstanceManager) ValidateRoomConfig(roomId int, values map[string]any) error {
	_, _, err := m.normalizeRoomConfig(roomId, values)
	return err
}

func (m *InstanceManager) normalizeRoomConfig(roomId int, values map[string]any) (map[string]any, []byte, error) {
	if roomId <= 0 {
		return nil, nil, errors.New("roomId must be positive")
	}
	if values == nil {
		return nil, nil, errors.New("room config is required")
	}
	normalized := make(map[string]any, len(values)+1)
	for key, value := range values {
		normalized[key] = value
	}
	m.stripBoundResourceFields(roomId, normalized)
	setConfigValue(normalized, "RoomId", roomId)

	defaultPath := m.defaultPath
	if defaultPath == "" {
		defaultPath = startup.ResolveDefaultConfigPath()
	}
	merged, err := startup.LoadDefaultConfig(defaultPath)
	if err != nil {
		return nil, nil, err
	}
	jsonData, err := json.Marshal(normalized)
	if err != nil {
		return nil, nil, err
	}
	if err := json.Unmarshal(jsonData, &merged); err != nil {
		return nil, nil, err
	}
	merged.RoomId = roomId
	if err := startup.ValidateConfig(merged); err != nil {
		return nil, nil, err
	}
	instanceData, err := yaml.Marshal(normalized)
	if err != nil {
		return nil, nil, err
	}
	return normalized, instanceData, nil
}

func (m *InstanceManager) stripBoundResourceFields(roomId int, values map[string]any) {
	if m.getBehaviorProfileId(roomId) != 0 {
		behaviorprofile.StripConfigFields(values)
	}
	if m.getAiTemplateId(roomId) != 0 {
		removeConfigValues(values, "AI", "RobotMode", "ChatGPT")
	}
}

func removeConfigValues(values map[string]any, names ...string) {
	for key := range values {
		for _, name := range names {
			if strings.EqualFold(key, name) {
				delete(values, key)
				break
			}
		}
	}
}

func setConfigValue(values map[string]any, name string, value any) {
	for key := range values {
		if strings.EqualFold(key, name) {
			delete(values, key)
		}
	}
	values[name] = value
}

func (m *InstanceManager) History(roomId int) ([]startup.HistoryEntry, error) {
	instancePath := filepath.Join(m.instancesDir, fmt.Sprintf("%d.yaml", roomId))
	return startup.ListHistory(instancePath)
}

func (m *InstanceManager) Rollback(roomId int, name string) error {
	instancePath := filepath.Join(m.instancesDir, fmt.Sprintf("%d.yaml", roomId))
	if err := startup.RollbackConfig(instancePath, name); err != nil {
		return err
	}
	m.markConfigPendingRestart(roomId)
	return nil
}

func ensureLogConfig(cfg *config.Config) {
	if cfg == nil {
		return
	}
	if cfg.Log.Path != "" {
		return
	}
	cfg.Log = logx.LogConf{
		ServiceName:         "",
		Mode:                "file",
		Encoding:            "plain",
		Path:                fmt.Sprintf("./logs/%v", cfg.RoomId),
		TimeFormat:          "",
		Level:               "info",
		MaxContentLength:    0,
		Compress:            false,
		Stat:                true,
		KeepDays:            0,
		StackCooldownMillis: 100,
		MaxBackups:          0,
		MaxSize:             0,
		Rotation:            "daily",
	}
}

func (m *InstanceManager) Stop(roomId int) (InstanceStatus, error) {
	m.mu.Lock()
	inst, ok := m.instances[roomId]
	m.mu.Unlock()
	if !ok {
		return InstanceStatus{}, errors.New("instance not found")
	}
	inst.stop()
	inst.waitStopped(5 * time.Second)
	m.setIndexEnabled(roomId, false)
	return inst.status(), nil
}

func (m *InstanceManager) Restart(roomId int) (InstanceStatus, error) {
	if roomId <= 0 {
		return InstanceStatus{}, errors.New("roomId must be positive")
	}
	m.mu.Lock()
	inst, ok := m.instances[roomId]
	m.mu.Unlock()
	if !ok {
		return InstanceStatus{}, errors.New("instance not found")
	}
	inst.stop()
	inst.waitStopped(5 * time.Second)
	return m.Start(roomId)
}

func (m *InstanceManager) Remove(roomId int) error {
	_, ok := m.Status(roomId)
	if ok {
		_, _ = m.Stop(roomId)
	}
	m.RemoveInstance(roomId)
	return nil
}

func (m *InstanceManager) StartAll() []InstanceStatus {
	entries := m.listIndexEntries()
	result := make([]InstanceStatus, 0, len(entries))
	for _, entry := range entries {
		if !entry.Enabled {
			status := InstanceStatus{RoomId: entry.RoomId, Alias: entry.Alias, Enabled: entry.Enabled, BotAccountId: entry.BotAccountId, State: InstanceStopped, UpdatedAt: time.Now()}
			result = append(result, status)
			continue
		}
		status, err := m.Start(entry.RoomId)
		if err != nil {
			status = InstanceStatus{RoomId: entry.RoomId, Alias: entry.Alias, Enabled: true, BotAccountId: entry.BotAccountId, State: InstanceFailed, LastError: err.Error(), UpdatedAt: time.Now()}
		}
		status.Alias = entry.Alias
		status.Enabled = entry.Enabled
		status.BotAccountId = entry.BotAccountId
		status.MaxRetries = m.maxRetries
		result = append(result, status)
	}
	return result
}

func (m *InstanceManager) StopAll() []InstanceStatus {
	entries := m.listIndexEntries()
	result := make([]InstanceStatus, 0, len(entries))
	for _, entry := range entries {
		if !entry.Enabled {
			status := InstanceStatus{RoomId: entry.RoomId, Alias: entry.Alias, Enabled: entry.Enabled, State: InstanceStopped, UpdatedAt: time.Now()}
			result = append(result, status)
			continue
		}
		status, err := m.Stop(entry.RoomId)
		if err != nil {
			status = InstanceStatus{RoomId: entry.RoomId, Alias: entry.Alias, Enabled: false, State: InstanceFailed, LastError: err.Error(), UpdatedAt: time.Now()}
		}
		status.Alias = entry.Alias
		status.Enabled = entry.Enabled
		status.MaxRetries = m.maxRetries
		result = append(result, status)
	}
	return result
}

// StopAllRunning stops currently running instances without mutating index enabled state.
// This is used by the control plane shutdown path.
func (m *InstanceManager) StopAllRunning() []InstanceStatus {
	m.mu.Lock()
	items := make([]*managedInstance, 0, len(m.instances))
	for _, inst := range m.instances {
		items = append(items, inst)
	}
	m.mu.Unlock()

	for _, inst := range items {
		inst.stop()
	}

	result := make([]InstanceStatus, 0, len(items))
	for _, inst := range items {
		inst.waitStopped(10 * time.Second)
		status := inst.status()
		status.MaxRetries = m.maxRetries
		result = append(result, status)
	}
	return result
}

func (m *InstanceManager) getOrCreate(roomId int) *managedInstance {
	m.mu.Lock()
	defer m.mu.Unlock()
	inst, ok := m.instances[roomId]
	if ok {
		return inst
	}
	inst = &managedInstance{
		manager:   m,
		roomId:    roomId,
		state:     InstanceStopped,
		updatedAt: time.Now(),
		loopDone:  make(chan struct{}),
	}
	m.instances[roomId] = inst
	return inst
}

func (i *managedInstance) ensureLoop(policy BackoffPolicy, maxRetries int) {
	i.mu.Lock()
	if i.loopCancel != nil {
		i.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	i.loopCancel = cancel
	i.loopDone = make(chan struct{})
	i.mu.Unlock()

	go func() {
		defer func() {
			i.mu.Lock()
			i.loopCancel = nil
			i.mu.Unlock()
			close(i.loopDone)
		}()
		i.run(ctx, policy, maxRetries)
	}()
}

func (i *managedInstance) run(ctx context.Context, policy BackoffPolicy, maxRetries int) {
	manager := i.manager
	if manager == nil {
		i.setState(InstanceFailed, "manager not set", time.Time{})
		return
	}
	for {
		if ctx.Err() != nil {
			return
		}
		i.setState(InstanceStarting, "", time.Time{})
		cmd, err := manager.startWorker(i)
		if err == nil {
			i.resetRestartCount()
			i.mu.Lock()
			i.cmd = cmd
			if cmd != nil && cmd.Process != nil {
				i.pid = cmd.Process.Pid
			}
			i.mu.Unlock()
			i.setState(InstanceRunning, "", time.Time{})
			i.recordReload()
			i.recordHeartbeat()

			done := make(chan error, 1)
			go func() {
				done <- cmd.Wait()
			}()
			tick := time.NewTicker(10 * time.Second)
			stopping := false
			exited := false
			var exitErr error
			for {
				select {
				case <-ctx.Done():
					stopping = true
					manager.signalProcess(cmd)
					select {
					case exitErr = <-done:
					case <-time.After(10 * time.Second):
						manager.killProcess(cmd)
						exitErr = <-done
					}
					exited = true
				case exitErr = <-done:
					exited = true
				case <-tick.C:
					i.recordHeartbeat()
				}
				if exited {
					break
				}
			}
			tick.Stop()
			i.clearProcess()
			_ = RemoveRuntimeState(manager.runtimeDir, i.roomId)
			if stopping || ctx.Err() != nil {
				i.setState(InstanceStopped, "", time.Time{})
				return
			}
			if exitErr != nil {
				i.markFailure(fmt.Sprintf("worker exited: %v", exitErr))
			} else {
				i.markFailure("worker exited")
			}
		} else {
			i.markFailure(err.Error())
		}

		if maxRetries > 0 && i.restartCount >= maxRetries {
			i.setState(InstanceFailed, "max retries reached", time.Time{})
			return
		}
		backoff := policy.Duration(i.restartCount)
		until := time.Now().Add(backoff)
		i.setState(InstanceBackoff, i.lastErr, until)
		select {
		case <-ctx.Done():
			i.setState(InstanceStopping, "", time.Time{})
			return
		case <-time.After(backoff):
			continue
		}
	}
}

func (i *managedInstance) stop() {
	i.mu.Lock()
	cancel := i.loopCancel
	cmd := i.cmd
	i.state = InstanceStopping
	i.updatedAt = time.Now()
	i.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	if i.manager != nil {
		i.manager.signalProcess(cmd)
	}
}

func (i *managedInstance) waitStopped(timeout time.Duration) {
	i.mu.Lock()
	done := i.loopDone
	i.mu.Unlock()
	if done == nil {
		return
	}
	select {
	case <-done:
		return
	case <-time.After(timeout):
		return
	}
}

func (i *managedInstance) clearProcess() {
	i.mu.Lock()
	i.cmd = nil
	i.pid = 0
	i.mu.Unlock()
}

func (i *managedInstance) markFailure(msg string) {
	i.mu.Lock()
	i.restartCount++
	i.lastErr = msg
	i.state = InstanceFailed
	i.updatedAt = time.Now()
	i.mu.Unlock()
	logx.Errorf("instance %d start failed: %s", i.roomId, msg)
}

func (i *managedInstance) resetRestartCount() {
	i.mu.Lock()
	i.restartCount = 0
	i.mu.Unlock()
}

func (i *managedInstance) setState(state InstanceState, lastErr string, backoffUntil time.Time) {
	i.mu.Lock()
	i.state = state
	if lastErr != "" {
		i.lastErr = lastErr
	}
	if !backoffUntil.IsZero() {
		i.backoffUntil = backoffUntil
	} else {
		i.backoffUntil = time.Time{}
	}
	i.updatedAt = time.Now()
	i.mu.Unlock()
}

func (i *managedInstance) recordHeartbeat() {
	i.mu.Lock()
	i.lastHeartbeat = time.Now()
	i.updatedAt = time.Now()
	i.mu.Unlock()
}

func (i *managedInstance) recordReload() {
	i.mu.Lock()
	i.lastReload = time.Now()
	i.configPendingRestart = false
	i.updatedAt = time.Now()
	i.mu.Unlock()
}

func (i *managedInstance) status() InstanceStatus {
	i.mu.Lock()
	defer i.mu.Unlock()
	backoffSecs := int(i.backoffUntil.Sub(time.Now()).Seconds())
	if backoffSecs < 0 {
		backoffSecs = 0
	}
	return InstanceStatus{
		RoomId:               i.roomId,
		BotAccountId:         i.botAccountId,
		State:                i.state,
		Pid:                  i.pid,
		RestartCount:         i.restartCount,
		BackoffSecs:          backoffSecs,
		LastError:            i.lastErr,
		BackoffUntil:         i.backoffUntil,
		LastHeartbeat:        i.lastHeartbeat,
		LastReload:           i.lastReload,
		ConfigPendingRestart: i.configPendingRestart,
		UpdatedAt:            i.updatedAt,
	}
}

func (m *InstanceManager) startWorker(inst *managedInstance) (*exec.Cmd, error) {
	inst.mu.Lock()
	cfg := inst.config
	roomId := inst.roomId
	botAccountId := inst.botAccountId
	inst.mu.Unlock()
	debugMode := m.getDebugMode(roomId)
	if botAccountId == "" {
		return nil, fmt.Errorf("instance %d has no bound bot account", roomId)
	}

	ensureLogConfig(&cfg)

	// Inject AI template into the runtime config when one is bound to this room.
	aiTemplateId := m.getAiTemplateId(roomId)
	m.mu.Lock()
	aiStore := m.aiTemplateStore
	m.mu.Unlock()
	if aiTemplateId != 0 && aiStore == nil {
		logx.Errorf("AI template %d is bound to room %d but the template store is unavailable; starting with AI disabled", aiTemplateId, roomId)
		disableRuntimeAI(&cfg)
	}
	if aiTemplateId != 0 && aiStore != nil {
		tmpl, err := aiStore.GetByIDUnmasked(aiTemplateId)
		if err != nil {
			logx.Errorf("fetch AI template %d for room %d failed: %v; starting with AI disabled", aiTemplateId, roomId, err)
			disableRuntimeAI(&cfg)
		} else if tmpl == nil {
			logx.Errorf("AI template %d for room %d was not found; starting with AI disabled", aiTemplateId, roomId)
			disableRuntimeAI(&cfg)
		} else if err := applyAITemplate(&cfg, tmpl); err != nil {
			logx.Errorf("AI template %d for room %d is invalid: %v; starting with AI disabled", aiTemplateId, roomId, err)
			disableRuntimeAI(&cfg)
		}
	}
	if aiTemplateId == 0 && !cfg.AI.Enabled {
		// Runtime files are ephemeral. Strip stale provider credentials and
		// defaults when AI is disabled without mutating the persisted room config.
		disableRuntimeAI(&cfg)
	}

	// Inject behavior profile into the runtime config when one is bound to this room.
	// A bound profile is the source of truth for all robot behavior fields, so it
	// overwrites the corresponding fields unconditionally.
	behaviorProfileId := m.getBehaviorProfileId(roomId)
	m.mu.Lock()
	bpStore := m.behaviorProfileStore
	m.mu.Unlock()
	if behaviorProfileId != 0 && bpStore == nil {
		return nil, fmt.Errorf("behavior profile %d is bound to room %d but the profile store is unavailable", behaviorProfileId, roomId)
	}
	if behaviorProfileId != 0 && bpStore != nil {
		profile, err := bpStore.GetByIDUnmasked(behaviorProfileId)
		if err != nil {
			return nil, fmt.Errorf("fetch behavior profile %d: %w", behaviorProfileId, err)
		}
		if profile == nil {
			return nil, fmt.Errorf("behavior profile %d not found", behaviorProfileId)
		}

		behaviorprofile.ApplyToConfig(&cfg, profile)
	}

	if err := os.MkdirAll(m.runtimeDir, 0o755); err != nil {
		return nil, err
	}
	runtimePath := filepath.Join(m.runtimeDir, fmt.Sprintf("%d.yaml", roomId))
	_ = RemoveRuntimeState(m.runtimeDir, roomId)
	data, err := yaml.Marshal(&cfg)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(runtimePath, data, 0o644); err != nil {
		return nil, err
	}

	exe := m.exePath
	if exe == "" {
		exe, _ = os.Executable()
	}
	args := []string{"robot", "run", "--data-dir", m.workDir, "--config", runtimePath}
	if debugMode {
		args = append(args, "--debug-start")
	}
	if os.Getenv("BDR_WORKER_DRY_RUN") == "1" {
		args = append(args, "--dry-run")
	}
	cmd := exec.Command(exe, args...)
	cmd.Dir = m.workDir
	m.mu.Lock()
	workerControlURL := m.workerControlURL
	workerControlToken := m.workerControlToken
	m.mu.Unlock()
	cmd.Env = append(os.Environ(),
		fmt.Sprintf("BDR_DATA_DIR=%s", m.workDir),
		fmt.Sprintf("BDR_WORKER_CONTROL_URL=%s", workerControlURL),
		fmt.Sprintf("BDR_WORKER_CONTROL_TOKEN=%s", workerControlToken),
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Plan A token routing: copy per-bot cookies to the global token path
	// right before starting the worker.
	m.tokenStartMu.Lock()
	defer m.tokenStartMu.Unlock()
	if err := os.MkdirAll(filepath.Join(m.workDir, "token"), 0o755); err != nil {
		return nil, err
	}
	srcTokenDir := filepath.Join(m.workDir, "token", "bot_accounts", botAccountId)
	srcTxt := filepath.Join(srcTokenDir, "bili_token.txt")
	srcJSON := filepath.Join(srcTokenDir, "bili_token.json")
	dstTxt := filepath.Join(m.workDir, "token", "bili_token.txt")
	dstJSON := filepath.Join(m.workDir, "token", "bili_token.json")
	dataTxt, err := os.ReadFile(srcTxt)
	if err != nil {
		return nil, fmt.Errorf("read bot cookie failed (%s): %w", filepath.ToSlash(filepath.Join("token", "bot_accounts", botAccountId, "bili_token.txt")), err)
	}
	if err := writeFileAtomic(dstTxt, dataTxt); err != nil {
		return nil, fmt.Errorf("write global cookie failed (%s): %w", filepath.ToSlash(filepath.Join("token", "bili_token.txt")), err)
	}
	dataJSON, err := os.ReadFile(srcJSON)
	if err != nil {
		return nil, fmt.Errorf("read bot cookie failed (%s): %w", filepath.ToSlash(filepath.Join("token", "bot_accounts", botAccountId, "bili_token.json")), err)
	}
	if err := writeFileAtomic(dstJSON, dataJSON); err != nil {
		return nil, fmt.Errorf("write global cookie failed (%s): %w", filepath.ToSlash(filepath.Join("token", "bili_token.json")), err)
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd, nil
}

func (m *InstanceManager) signalProcess(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	if runtime.GOOS == "windows" {
		_ = cmd.Process.Kill()
		return
	}
	_ = cmd.Process.Signal(syscall.SIGTERM)
}

func (m *InstanceManager) killProcess(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	_ = cmd.Process.Kill()
}
