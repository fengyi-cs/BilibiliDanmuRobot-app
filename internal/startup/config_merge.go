package startup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/xbclub/BilibiliDanmuRobot-Core/config"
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
	base, err := LoadDefaultConfig(defaultPath)
	if err != nil {
		return base, err
	}
	instanceBytes, err := os.ReadFile(instancePath)
	if err != nil {
		if os.IsNotExist(err) {
			return base, nil
		}
		return base, err
	}
	if err := yaml.Unmarshal(instanceBytes, &base); err != nil {
		return base, err
	}
	return base, nil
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
