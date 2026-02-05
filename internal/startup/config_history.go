package startup

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const defaultHistoryKeep = 10

type HistoryEntry struct {
	Name string    `json:"name"`
	Time time.Time `json:"time"`
}

func WriteConfigWithHistory(path string, data []byte, keep int) error {
	if keep <= 0 {
		keep = defaultHistoryKeep
	}
	if err := backupConfig(path); err != nil {
		return err
	}
	if err := WriteConfigAtomic(path, data); err != nil {
		return err
	}
	_ = pruneHistory(path, keep)
	return nil
}

func ListHistory(path string) ([]HistoryEntry, error) {
	dir := historyDir(path)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return []HistoryEntry{}, nil
		}
		return nil, err
	}
	items := make([]HistoryEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".yaml") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		items = append(items, HistoryEntry{Name: name, Time: info.ModTime()})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Time.After(items[j].Time)
	})
	return items, nil
}

func RollbackConfig(path, name string) error {
	if name == "" {
		return errors.New("history name required")
	}
	src := filepath.Join(historyDir(path), name)
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return WriteConfigWithHistory(path, data, defaultHistoryKeep)
}

func backupConfig(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	dir := historyDir(path)
	if err := EnsureDir(dir); err != nil {
		return err
	}
	stamp := time.Now().Format("20060102-150405")
	name := stamp + ".yaml"
	return WriteConfigAtomic(filepath.Join(dir, name), data)
}

func pruneHistory(path string, keep int) error {
	items, err := ListHistory(path)
	if err != nil {
		return err
	}
	if len(items) <= keep {
		return nil
	}
	for _, entry := range items[keep:] {
		_ = os.Remove(filepath.Join(historyDir(path), entry.Name))
	}
	return nil
}

func historyDir(path string) string {
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	return filepath.Join(filepath.Dir(path), "history", base)
}
