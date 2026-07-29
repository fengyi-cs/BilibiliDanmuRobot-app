package runner

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"bili_danmaku/internal/startup"
)

type instanceIndex struct {
	Instances []instanceEntry `json:"instances"`
}

type instanceEntry struct {
	RoomId            int    `json:"roomId"`
	Alias             string `json:"alias,omitempty"`
	Enabled           bool   `json:"enabled"`
	BotAccountId      string `json:"botAccountId,omitempty"`
	AiTemplateId      int64  `json:"aiTemplateId,omitempty"`
	BehaviorProfileId int64  `json:"behaviorProfileId,omitempty"`
	DebugMode         bool   `json:"debugMode,omitempty"`
}

func (m *InstanceManager) listIndexEntries() []instanceEntry {
	m.mu.Lock()
	defer m.mu.Unlock()
	items := make([]instanceEntry, len(m.index.Instances))
	copy(items, m.index.Instances)
	return items
}

func (m *InstanceManager) upsertIndexEntry(entry instanceEntry) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, item := range m.index.Instances {
		if item.RoomId == entry.RoomId {
			m.index.Instances[i] = entry
			_ = m.saveIndexLocked()
			return
		}
	}
	m.index.Instances = append(m.index.Instances, entry)
	_ = m.saveIndexLocked()
}

func (m *InstanceManager) setIndexEnabled(roomId int, enabled bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, entry := range m.index.Instances {
		if entry.RoomId == roomId {
			entry.Enabled = enabled
			m.index.Instances[i] = entry
			_ = m.saveIndexLocked()
			return
		}
	}
}

func (m *InstanceManager) loadIndex() error {
	if m.instancesDir == "" {
		m.instancesDir = startup.InstancesDir
	}
	if m.indexPath == "" {
		m.indexPath = filepath.Join(m.instancesDir, "index.json")
	}
	data, err := os.ReadFile(m.indexPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var idx instanceIndex
	if err := json.Unmarshal(data, &idx); err != nil {
		return err
	}
	m.mu.Lock()
	m.index = idx
	m.mu.Unlock()
	return nil
}

func (m *InstanceManager) ensureIndexEntry(roomId int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, entry := range m.index.Instances {
		if entry.RoomId == roomId {
			return
		}
	}
	m.index.Instances = append(m.index.Instances, instanceEntry{RoomId: roomId, Enabled: true})
	_ = m.saveIndexLocked()
}

func (m *InstanceManager) AddInstance(roomId int, alias string, enabled bool, botAccountId string, aiTemplateId int64, behaviorProfileId int64, debugMode bool) error {
	if roomId <= 0 {
		return os.ErrInvalid
	}
	alias = strings.TrimSpace(alias)
	botAccountId = strings.TrimSpace(botAccountId)

	// Backward compatibility: older clients may omit botAccountId.
	// When the entry exists already, preserve the stored binding.
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, item := range m.index.Instances {
		if item.RoomId == roomId {
			if botAccountId == "" {
				botAccountId = item.BotAccountId
			}
			m.index.Instances[i] = instanceEntry{RoomId: roomId, Alias: alias, Enabled: enabled, BotAccountId: botAccountId, AiTemplateId: aiTemplateId, BehaviorProfileId: behaviorProfileId, DebugMode: debugMode}
			_ = m.saveIndexLocked()
			return nil
		}
	}
	m.index.Instances = append(m.index.Instances, instanceEntry{RoomId: roomId, Alias: alias, Enabled: enabled, BotAccountId: botAccountId, AiTemplateId: aiTemplateId, BehaviorProfileId: behaviorProfileId, DebugMode: debugMode})
	_ = m.saveIndexLocked()
	return nil
}

// SetAiTemplateId updates the AI template binding for an existing instance.
func (m *InstanceManager) SetAiTemplateId(roomId int, templateId int64) error {
	if roomId <= 0 {
		return os.ErrInvalid
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, entry := range m.index.Instances {
		if entry.RoomId == roomId {
			m.index.Instances[i].AiTemplateId = templateId
			return m.saveIndexLocked()
		}
	}
	return fmt.Errorf("instance %d not found", roomId)
}

// SetBehaviorProfileId updates the behavior profile binding for an existing instance.
func (m *InstanceManager) SetBehaviorProfileId(roomId int, profileId int64) error {
	if roomId <= 0 {
		return os.ErrInvalid
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, entry := range m.index.Instances {
		if entry.RoomId == roomId {
			m.index.Instances[i].BehaviorProfileId = profileId
			return m.saveIndexLocked()
		}
	}
	return fmt.Errorf("instance %d not found", roomId)
}

func (m *InstanceManager) RemoveInstance(roomId int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	items := make([]instanceEntry, 0, len(m.index.Instances))
	for _, entry := range m.index.Instances {
		if entry.RoomId != roomId {
			items = append(items, entry)
		}
	}
	m.index.Instances = items
	_ = m.saveIndexLocked()
}

func (m *InstanceManager) UpdateInstance(roomId int, alias string, enabled bool, botAccountId *string, aiTemplateId *int64, behaviorProfileId *int64, debugMode *bool) error {
	if roomId <= 0 {
		return os.ErrInvalid
	}
	alias = strings.TrimSpace(alias)

	m.mu.Lock()
	for i, item := range m.index.Instances {
		if item.RoomId == roomId {
			entry := instanceEntry{RoomId: roomId, Alias: alias, Enabled: enabled, BotAccountId: item.BotAccountId, AiTemplateId: item.AiTemplateId, BehaviorProfileId: item.BehaviorProfileId, DebugMode: item.DebugMode}
			if botAccountId != nil {
				entry.BotAccountId = strings.TrimSpace(*botAccountId)
			}
			if aiTemplateId != nil {
				entry.AiTemplateId = *aiTemplateId
			}
			if behaviorProfileId != nil {
				entry.BehaviorProfileId = *behaviorProfileId
			}
			if debugMode != nil {
				entry.DebugMode = *debugMode
			}
			runtimeChanged := entry.BotAccountId != item.BotAccountId || entry.AiTemplateId != item.AiTemplateId || entry.BehaviorProfileId != item.BehaviorProfileId || entry.DebugMode != item.DebugMode
			m.index.Instances[i] = entry
			err := m.saveIndexLocked()
			m.mu.Unlock()
			if runtimeChanged {
				m.markConfigPendingRestart(roomId)
			}
			return err
		}
	}
	entry := instanceEntry{RoomId: roomId, Alias: alias, Enabled: enabled}
	if botAccountId != nil {
		entry.BotAccountId = strings.TrimSpace(*botAccountId)
	}
	if aiTemplateId != nil {
		entry.AiTemplateId = *aiTemplateId
	}
	if behaviorProfileId != nil {
		entry.BehaviorProfileId = *behaviorProfileId
	}
	if debugMode != nil {
		entry.DebugMode = *debugMode
	}
	m.index.Instances = append(m.index.Instances, entry)
	err := m.saveIndexLocked()
	m.mu.Unlock()
	return err
}

func (m *InstanceManager) saveIndexLocked() error {
	data, err := json.MarshalIndent(m.index, "", "  ")
	if err != nil {
		return err
	}
	if err := startup.EnsureDir(m.instancesDir); err != nil {
		return err
	}
	return writeFileAtomic(m.indexPath, data)
}

func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := startup.EnsureDir(dir); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tempName := temp.Name()
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		_ = os.Remove(tempName)
		return err
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		_ = os.Remove(tempName)
		return err
	}
	if err := temp.Close(); err != nil {
		_ = os.Remove(tempName)
		return err
	}
	if err := os.Rename(tempName, path); err != nil {
		if removeErr := os.Remove(path); removeErr != nil && !os.IsNotExist(removeErr) {
			_ = os.Remove(tempName)
			return err
		}
		if renameErr := os.Rename(tempName, path); renameErr != nil {
			_ = os.Remove(tempName)
			return renameErr
		}
	}
	_ = os.Chtimes(path, time.Now(), time.Now())
	return nil
}
