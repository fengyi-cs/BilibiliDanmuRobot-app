package runner

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type RuntimePhase string

const (
	RuntimePhaseWaitingLive RuntimePhase = "waiting_live"
	RuntimePhaseLive        RuntimePhase = "live"
	RuntimePhaseDebug       RuntimePhase = "debug"
	RuntimePhaseStopped     RuntimePhase = "stopped"
)

type RuntimeLiveStatus string

const (
	RuntimeLiveUnknown  RuntimeLiveStatus = "unknown"
	RuntimeLiveOffline  RuntimeLiveStatus = "offline"
	RuntimeLiveOnline   RuntimeLiveStatus = "live"
	RuntimeLiveBypassed RuntimeLiveStatus = "bypassed"
)

type RuntimeBoolOverride struct {
	Configured bool `json:"configured"`
	Effective  bool `json:"effective"`
}

// RuntimeState is the non-persistent, effective worker state shown by the web
// console. It intentionally exposes only safe behavior switches and never the
// full runtime config (which can contain provider credentials).
type RuntimeState struct {
	RoomId           int                            `json:"roomId"`
	Phase            RuntimePhase                   `json:"phase"`
	LiveStatus       RuntimeLiveStatus              `json:"liveStatus"`
	DebugMode        bool                           `json:"debugMode"`
	Overrides        map[string]RuntimeBoolOverride `json:"overrides,omitempty"`
	LastConfigSource string                         `json:"lastConfigSource,omitempty"`
	LastConfigChange time.Time                      `json:"lastConfigChange,omitempty"`
	UpdatedAt        time.Time                      `json:"updatedAt"`
}

func runtimeStatePath(runtimeDir string, roomId int) string {
	return filepath.Join(runtimeDir, fmt.Sprintf("%d.state.json", roomId))
}

func WriteRuntimeState(runtimeDir string, state RuntimeState) error {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(runtimeStatePath(runtimeDir, state.RoomId), data)
}

func ReadRuntimeState(runtimeDir string, roomId int) (*RuntimeState, error) {
	data, err := os.ReadFile(runtimeStatePath(runtimeDir, roomId))
	if err != nil {
		return nil, err
	}
	var state RuntimeState
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}
	if state.RoomId != roomId {
		return nil, fmt.Errorf("runtime state roomId mismatch: %d", state.RoomId)
	}
	return &state, nil
}

func RemoveRuntimeState(runtimeDir string, roomId int) error {
	err := os.Remove(runtimeStatePath(runtimeDir, roomId))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
