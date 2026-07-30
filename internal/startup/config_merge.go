package startup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xbclub/BilibiliDanmuRobot-Core/config"
	"github.com/zeromicro/go-zero/core/conf"
	"gopkg.in/yaml.v3"
)

const (
	DefaultConfigPath = "etc/default.yaml"
	LegacyConfigPath  = "etc/bilidanmaku-api.yaml"
	InstancesDir      = "etc/instances"
)

func ResolveDefaultConfigPath() string {
	if _, err := os.Stat(DefaultConfigPath); err == nil {
		return DefaultConfigPath
	}
	return LegacyConfigPath
}

func InstanceConfigPath(roomId int) string {
	return filepath.Join(InstancesDir, fmt.Sprintf("%d.yaml", roomId))
}

func LoadDefaultConfig(path string) (config.Config, error) {
	var c config.Config
	if err := LoadConfigFrom(path, &c); err != nil {
		return c, err
	}
	return c, nil
}

func LoadMergedConfig(defaultPath, instancePath string) (config.Config, error) {
	var merged config.Config
	defaultBytes, err := os.ReadFile(defaultPath)
	if err != nil {
		return merged, err
	}
	instanceBytes, err := os.ReadFile(instancePath)
	if err != nil {
		if os.IsNotExist(err) {
			if err := LoadConfigFrom(defaultPath, &merged); err != nil {
				return merged, err
			}
			return merged, nil
		}
		return merged, err
	}

	// Decode into generic YAML maps first so the instance document can be a
	// genuine partial overlay. Loading the instance directly into an existing
	// struct would reset omitted fields to their struct-tag defaults and discard
	// values supplied by default.yaml.
	defaultValues, err := decodeYAMLMap(defaultBytes)
	if err != nil {
		return merged, fmt.Errorf("decode default config: %w", err)
	}
	instanceValues, err := decodeYAMLMap(instanceBytes)
	if err != nil {
		return merged, fmt.Errorf("decode instance config: %w", err)
	}
	mergeYAMLMaps(defaultValues, instanceValues)
	mergedBytes, err := yaml.Marshal(defaultValues)
	if err != nil {
		return merged, fmt.Errorf("marshal merged config: %w", err)
	}
	// Final decoding still goes through go-zero so json tags, defaults, and
	// case-insensitive established keys are handled exactly like normal startup.
	if err := conf.LoadFromYamlBytes(mergedBytes, &merged); err != nil {
		return merged, err
	}
	return merged, nil
}

func decodeYAMLMap(data []byte) (map[string]any, error) {
	values := make(map[string]any)
	expanded := []byte(os.ExpandEnv(string(data)))
	if err := yaml.Unmarshal(expanded, &values); err != nil {
		return nil, err
	}
	return values, nil
}

func mergeYAMLMaps(destination, overlay map[string]any) {
	for overlayKey, overlayValue := range overlay {
		destinationKey := overlayKey
		for existingKey := range destination {
			if strings.EqualFold(existingKey, overlayKey) {
				destinationKey = existingKey
				break
			}
		}

		overlayMap, overlayIsMap := overlayValue.(map[string]any)
		destinationMap, destinationIsMap := destination[destinationKey].(map[string]any)
		if overlayIsMap && destinationIsMap {
			mergeYAMLMaps(destinationMap, overlayMap)
			continue
		}
		destination[destinationKey] = overlayValue
	}
}

func ValidateConfig(c config.Config) error {
	return validateConfig(c, false)
}

func ValidateDefaultConfig(c config.Config) error {
	return validateConfig(c, true)
}

func validateConfig(c config.Config, allowZeroRoom bool) error {
	if c.RoomId <= 0 {
		if !allowZeroRoom || c.RoomId < 0 {
			return errors.New("roomId must be positive")
		}
	}
	if c.WsServerUrl == "" {
		return errors.New("wsServerUrl is required")
	}
	if c.DBPath == "" {
		return errors.New("dbPath is required")
	}
	seenCommandUIDs := make(map[int64]struct{}, len(c.CommandAllowedUIDs))
	for _, uid := range c.CommandAllowedUIDs {
		if uid <= 0 {
			return errors.New("commandAllowedUIDs must contain positive UIDs")
		}
		if _, exists := seenCommandUIDs[uid]; exists {
			return fmt.Errorf("commandAllowedUIDs contains duplicate UID %d", uid)
		}
		seenCommandUIDs[uid] = struct{}{}
	}
	return nil
}

func WriteConfigAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := EnsureDir(dir); err != nil {
		return err
	}
	temp, err := os.CreateTemp(dir, ".tmp-*.yaml")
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
			return fmt.Errorf("replace config failed: %w", err)
		}
		if renameErr := os.Rename(tempName, path); renameErr != nil {
			_ = os.Remove(tempName)
			return fmt.Errorf("replace config failed: %w", renameErr)
		}
	}
	return nil
}
