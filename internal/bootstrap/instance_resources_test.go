package bootstrap

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xbclub/BilibiliDanmuRobot-Core/config"

	"bili_danmaku/internal/aitemplate"
	"bili_danmaku/internal/behaviorprofile"
	"bili_danmaku/internal/runner"
)

const testDefaultYAML = `RoomId: 0
WsServerUrl: wss://broadcastlv.chat.bilibili.com:2245/sub
DanmuLen: 40
EntryMsg: "off"
RobotName: "机器人"
AI:
  Enabled: false
DBPath: ./db
DBName: sqliteDataBase.db
SendEnabled: true
Log:
  Mode: console
  Encoding: plain
  Level: info
`

func TestEnsureInstanceResourcesMigratesLegacyAndIsIdempotent(t *testing.T) {
	manager, aiStore, behaviorStore := newBootstrapTestFixture(t, `RoomId: 517861
DanmuLen: 23
EntryMsg: "旧进场话术"
RobotName: "旧猴屁股"
TalkRobotCmd: "喊猴"
InteractWord: true
WelcomeDanmu:
  - "欢迎 {user}"
CronDanmu: true
CronDanmuList:
  - Cron: "*/2 * * * *"
    Random: true
    Danmu: ["旧定时话术"]
RobotMode: ChatGPT
ChatGPT:
  APIUrl: https://example.invalid/v1
  APIToken: legacy-secret
  Model: legacy-model
  Prompt: 旧猴屁股人设
DBPath: ./db
`)

	if err := EnsureInstanceResources(manager, aiStore, behaviorStore); err != nil {
		t.Fatalf("EnsureInstanceResources: %v", err)
	}
	status := instanceStatus(t, manager)
	if status.BehaviorProfileId == 0 || status.AiTemplateId == 0 {
		t.Fatalf("expected both resources bound, got behavior=%d ai=%d", status.BehaviorProfileId, status.AiTemplateId)
	}

	profile, err := behaviorStore.GetByID(status.BehaviorProfileId)
	if err != nil || profile == nil {
		t.Fatalf("GetByID behavior: profile=%v err=%v", profile, err)
	}
	if profile.Name != seedBehaviorName || profile.DanmuLen != 23 || profile.EntryMsg != "旧进场话术" || profile.RobotName != "旧猴屁股" {
		t.Fatalf("legacy behavior was not preserved: %+v", profile)
	}
	if !profile.CronDanmu || len(profile.CronDanmuList) != 1 || profile.CronDanmuList[0].Danmu[0] != "旧定时话术" {
		t.Fatalf("legacy cron behavior was not preserved: %+v", profile.CronDanmuList)
	}

	template, err := aiStore.GetByIDUnmasked(status.AiTemplateId)
	if err != nil || template == nil {
		t.Fatalf("GetByIDUnmasked AI: template=%v err=%v", template, err)
	}
	if template.Name != seedAITemplateName || template.Provider != "openai" || template.APIUrl != "https://example.invalid/v1" || template.APIToken != "legacy-secret" || template.Model != "legacy-model" || template.Prompt != "旧猴屁股人设" {
		t.Fatalf("legacy AI was not preserved: %+v", template)
	}

	firstAIID := status.AiTemplateId
	firstBehaviorID := status.BehaviorProfileId
	if err := EnsureInstanceResources(manager, aiStore, behaviorStore); err != nil {
		t.Fatalf("second EnsureInstanceResources: %v", err)
	}
	status = instanceStatus(t, manager)
	if status.AiTemplateId != firstAIID || status.BehaviorProfileId != firstBehaviorID {
		t.Fatalf("bindings changed on second run: %+v", status)
	}
	templates, err := aiStore.List()
	if err != nil || len(templates) != 1 {
		t.Fatalf("expected one AI template after second run, count=%d err=%v", len(templates), err)
	}
	profiles, err := behaviorStore.List()
	if err != nil || len(profiles) != 1 {
		t.Fatalf("expected one behavior profile after second run, count=%d err=%v", len(profiles), err)
	}
}

func TestEnsureInstanceResourcesSeedsRoomOnlyConfigWithoutBindingAI(t *testing.T) {
	manager, aiStore, behaviorStore := newBootstrapTestFixture(t, `RoomId: 517861
WsServerUrl: wss://broadcastlv.chat.bilibili.com:2245/sub
DBPath: ./db
DBName: sqliteDataBase.db
SendEnabled: true
`)

	if err := EnsureInstanceResources(manager, aiStore, behaviorStore); err != nil {
		t.Fatalf("EnsureInstanceResources: %v", err)
	}
	status := instanceStatus(t, manager)
	if status.BehaviorProfileId == 0 {
		t.Fatal("expected seeded behavior profile to be bound")
	}
	if status.AiTemplateId != 0 {
		t.Fatalf("AI should remain unbound until configured, got %d", status.AiTemplateId)
	}

	profile, err := behaviorStore.GetByID(status.BehaviorProfileId)
	if err != nil || profile == nil {
		t.Fatalf("GetByID behavior: profile=%v err=%v", profile, err)
	}
	if profile.Name != seedBehaviorName || profile.RobotName != "猴屁股" || profile.DanmuLen != 40 || !profile.CronDanmu || len(profile.CronDanmuList) == 0 {
		t.Fatalf("unexpected seeded behavior: %+v", profile)
	}

	templates, err := aiStore.List()
	if err != nil || len(templates) != 1 {
		t.Fatalf("expected one unbound AI template, count=%d err=%v", len(templates), err)
	}
	template, err := aiStore.GetByIDUnmasked(templates[0].ID)
	if err != nil || template == nil {
		t.Fatalf("GetByIDUnmasked AI: template=%v err=%v", template, err)
	}
	if template.Name != seedAITemplateName || template.Provider != "openai" || template.APIUrl != "" || !strings.Contains(template.Prompt, "猴屁股") {
		t.Fatalf("unexpected seeded AI template: %+v", template)
	}
}

func TestEnsureInstanceResourcesUpgradesUntouchedLegacySeedDanmuLen(t *testing.T) {
	manager, aiStore, behaviorStore := newBootstrapTestFixture(t, `RoomId: 517861
WsServerUrl: wss://broadcastlv.chat.bilibili.com:2245/sub
DBPath: ./db
DBName: sqliteDataBase.db
SendEnabled: true
`)

	seed, err := loadSeedConfig()
	if err != nil {
		t.Fatal(err)
	}
	seed.DanmuLen = 20
	profile := behaviorprofile.FromConfig(seedBehaviorName, seed)
	if err := behaviorStore.Create(profile); err != nil {
		t.Fatal(err)
	}
	if err := manager.SetBehaviorProfileId(seedRoomID, profile.ID); err != nil {
		t.Fatal(err)
	}

	if err := EnsureInstanceResources(manager, aiStore, behaviorStore); err != nil {
		t.Fatalf("EnsureInstanceResources: %v", err)
	}
	got, err := behaviorStore.GetByID(profile.ID)
	if err != nil || got == nil {
		t.Fatalf("GetByID: profile=%v err=%v", got, err)
	}
	if got.DanmuLen != 40 {
		t.Fatalf("legacy seed DanmuLen = %d, want 40", got.DanmuLen)
	}
}

func TestEnsureInstanceResourcesUpgradesLegacySeedPrompt(t *testing.T) {
	manager, aiStore, behaviorStore := newBootstrapTestFixture(t, `RoomId: 517861
WsServerUrl: wss://broadcastlv.chat.bilibili.com:2245/sub
DBPath: ./db
DBName: sqliteDataBase.db
SendEnabled: true
`)
	seed, err := loadSeedConfig()
	if err != nil {
		t.Fatal(err)
	}
	template := seedAITemplate(seed)
	template.Prompt = strings.ReplaceAll(template.Prompt, "超过40个字符", "超过20个字符")
	id, err := aiStore.Create(template)
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.SetAiTemplateId(seedRoomID, id); err != nil {
		t.Fatal(err)
	}

	if err := EnsureInstanceResources(manager, aiStore, behaviorStore); err != nil {
		t.Fatalf("EnsureInstanceResources: %v", err)
	}
	got, err := aiStore.GetByIDUnmasked(id)
	if err != nil || got == nil {
		t.Fatalf("GetByIDUnmasked: template=%v err=%v", got, err)
	}
	if !strings.Contains(got.Prompt, "超过40个字符") || strings.Contains(got.Prompt, "超过20个字符") {
		t.Fatalf("legacy prompt was not upgraded: %q", got.Prompt)
	}
}

func TestEnsureInstanceResourcesPreservesExistingBindings(t *testing.T) {
	manager, aiStore, behaviorStore := newBootstrapTestFixture(t, `RoomId: 517861
RobotMode: ChatGPT
ChatGPT:
  APIToken: should-not-be-imported
DBPath: ./db
`)

	aiID, err := aiStore.Create(&aitemplate.AITemplate{Name: "用户 AI", Provider: "custom-provider"})
	if err != nil {
		t.Fatalf("create existing AI: %v", err)
	}
	profile := behaviorprofile.FromConfig("用户话术", config.Config{RobotName: "用户机器人"})
	if err := behaviorStore.Create(profile); err != nil {
		t.Fatalf("create existing behavior: %v", err)
	}
	if err := manager.SetAiTemplateId(seedRoomID, aiID); err != nil {
		t.Fatalf("bind existing AI: %v", err)
	}
	if err := manager.SetBehaviorProfileId(seedRoomID, profile.ID); err != nil {
		t.Fatalf("bind existing behavior: %v", err)
	}

	if err := EnsureInstanceResources(manager, aiStore, behaviorStore); err != nil {
		t.Fatalf("EnsureInstanceResources: %v", err)
	}
	status := instanceStatus(t, manager)
	if status.AiTemplateId != aiID || status.BehaviorProfileId != profile.ID {
		t.Fatalf("existing bindings were overwritten: %+v", status)
	}
	templates, _ := aiStore.List()
	profiles, _ := behaviorStore.List()
	if len(templates) != 1 || len(profiles) != 1 {
		t.Fatalf("seed resources should not be created for fully bound room: AI=%d behavior=%d", len(templates), len(profiles))
	}
}

func newBootstrapTestFixture(t *testing.T, instanceYAML string) (*runner.InstanceManager, *aitemplate.Store, *behaviorprofile.Store) {
	t.Helper()
	root := t.TempDir()
	instancesDir := filepath.Join(root, "etc", "instances")
	if err := os.MkdirAll(instancesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	defaultPath := filepath.Join(root, "etc", "default.yaml")
	if err := os.WriteFile(defaultPath, []byte(testDefaultYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(instancesDir, "517861.yaml"), []byte(instanceYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	indexData, err := json.Marshal(map[string]any{"instances": []map[string]any{{
		"roomId":  seedRoomID,
		"alias":   "猴屁股",
		"enabled": false,
	}}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(instancesDir, "index.json"), indexData, 0o644); err != nil {
		t.Fatal(err)
	}

	dbPath := filepath.Join(root, "db", "resources.db")
	aiStore, err := aitemplate.Open(dbPath)
	if err != nil {
		t.Fatalf("open AI store: %v", err)
	}
	t.Cleanup(func() { _ = aiStore.Close() })
	behaviorStore, err := behaviorprofile.Open(dbPath)
	if err != nil {
		t.Fatalf("open behavior store: %v", err)
	}
	t.Cleanup(func() { _ = behaviorStore.Close() })

	return runner.NewInstanceManager(defaultPath, instancesDir), aiStore, behaviorStore
}

func instanceStatus(t *testing.T, manager *runner.InstanceManager) runner.InstanceStatus {
	t.Helper()
	items := manager.ListAll()
	if len(items) != 1 {
		t.Fatalf("expected one instance, got %d", len(items))
	}
	return items[0]
}
