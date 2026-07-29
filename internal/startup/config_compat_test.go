package startup

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xbclub/BilibiliDanmuRobot-Core/config"
)

func TestLoadConfigFromAllowsDisabledAIWithEmptyProvider(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bilidanmaku-api.yaml")
	data := []byte(`RoomId: 517861
RobotMode: ""
AI:
  Enabled: false
  PrimaryProvider: ""
  FallbackProvider: ""
DBPath: ./db
`)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	var cfg config.Config
	if err := LoadConfigFrom(path, &cfg); err != nil {
		t.Fatalf("legacy persisted config must remain loadable: %v", err)
	}
}

func TestLoadMergedConfigDeeplyOverlaysWithoutResettingDefaults(t *testing.T) {
	root := t.TempDir()
	defaultPath := filepath.Join(root, "default.yaml")
	instancePath := filepath.Join(root, "517861.yaml")
	defaultData := []byte(`RoomId: 0
WsServerUrl: wss://example.invalid/sub
RobotName: 默认机器人
AI:
  Enabled: true
  PrimaryProvider: custom-provider
  PrimaryConfig:
    APIUrl: https://gateway.example/v1
    APIToken: base-secret
  Prompt: 默认人设
DBPath: ./db
`)
	instanceData := []byte(`roomid: 517861
AI:
  Prompt: 房间人设
`)
	if err := os.WriteFile(defaultPath, defaultData, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(instancePath, instanceData, 0o600); err != nil {
		t.Fatal(err)
	}

	merged, err := LoadMergedConfig(defaultPath, instancePath)
	if err != nil {
		t.Fatalf("LoadMergedConfig: %v", err)
	}
	if merged.RoomId != 517861 || merged.RobotName != "默认机器人" {
		t.Fatalf("top-level overlay lost defaults: room=%d robot=%q", merged.RoomId, merged.RobotName)
	}
	if !merged.AI.Enabled || merged.AI.PrimaryProvider != "custom-provider" || merged.AI.PrimaryConfig.APIUrl != "https://gateway.example/v1" || merged.AI.PrimaryConfig.APIToken != "base-secret" || merged.AI.Prompt != "房间人设" {
		t.Fatalf("nested AI overlay lost defaults: %+v", merged.AI)
	}
}

func TestShippedConfigsUseCurrentStructure(t *testing.T) {
	etcDir := filepath.Join("..", "..", "etc")
	defaultPath := filepath.Join(etcDir, "default.yaml")
	instancePath := filepath.Join(etcDir, "instances", "517861.yaml")
	legacyPath := filepath.Join(etcDir, "bilidanmaku-api.yaml")

	base, err := LoadDefaultConfig(defaultPath)
	if err != nil {
		t.Fatalf("load default config: %v", err)
	}
	if err := ValidateDefaultConfig(base); err != nil {
		t.Fatalf("validate default config: %v", err)
	}
	if base.RoomId != 0 || base.AI.Enabled || base.AI.PrimaryProvider != "" {
		t.Fatalf("default config is not generic: room=%d enabled=%v provider=%q", base.RoomId, base.AI.Enabled, base.AI.PrimaryProvider)
	}

	instance, err := LoadMergedConfig(defaultPath, instancePath)
	if err != nil {
		t.Fatalf("load seed instance: %v", err)
	}
	if err := ValidateConfig(instance); err != nil {
		t.Fatalf("validate seed instance: %v", err)
	}
	if instance.RoomId != 517861 || instance.AI.Enabled || instance.AI.PrimaryProvider != "" {
		t.Fatalf("seed instance has unexpected identity/AI state: room=%d enabled=%v provider=%q", instance.RoomId, instance.AI.Enabled, instance.AI.PrimaryProvider)
	}
	if instance.RobotName != base.RobotName || instance.CronDanmu != base.CronDanmu || len(instance.CronDanmuList) != len(base.CronDanmuList) {
		t.Fatalf("room-only instance unexpectedly contains behavior: robot=%q cron=%v tasks=%d", instance.RobotName, instance.CronDanmu, len(instance.CronDanmuList))
	}

	var legacy config.Config
	if err := LoadConfigFrom(legacyPath, &legacy); err != nil {
		t.Fatalf("load single-process config: %v", err)
	}
	if err := ValidateConfig(legacy); err != nil {
		t.Fatalf("validate single-process config: %v", err)
	}
}
