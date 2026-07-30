package runner

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const roomConfigTestDefaults = `RoomId: 0
WsServerUrl: wss://broadcastlv.chat.bilibili.com:2245/sub
DanmuLen: 40
EntryMsg: "off"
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

func TestRoomConfigStripsFieldsOwnedByBoundResources(t *testing.T) {
	manager, instancesDir := newRoomConfigTestManager(t)
	const roomID = 123
	writeRoomConfigTestFile(t, instancesDir, roomID, `RoomId: 123
DanmuLen: 17
EntryMsg: stale room copy
AI:
  Enabled: true
LotteryEnable: true
`)
	if err := manager.AddInstance(roomID, "room", false, "", 9, 7, false); err != nil {
		t.Fatal(err)
	}

	visible, err := manager.GetRoomConfig(roomID)
	if err != nil {
		t.Fatal(err)
	}
	assertMissingConfigKeys(t, visible, "DanmuLen", "EntryMsg", "AI")
	if visible["LotteryEnable"] != true {
		t.Fatalf("room setting was lost: %+v", visible)
	}

	normalized, err := manager.SaveRoomConfig(roomID, map[string]any{
		"roomid":        999,
		"danmulen":      88,
		"ENTRYMSG":      "must not persist",
		"ai":            map[string]any{"Enabled": true},
		"LotteryEnable": false,
	})
	if err != nil {
		t.Fatal(err)
	}
	assertMissingConfigKeys(t, normalized, "DanmuLen", "EntryMsg", "AI")
	if normalized["RoomId"] != roomID {
		t.Fatalf("room id was not canonicalized: %+v", normalized)
	}

	persistedData, err := os.ReadFile(filepath.Join(instancesDir, "123.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var persisted map[string]any
	if err := yaml.Unmarshal(persistedData, &persisted); err != nil {
		t.Fatal(err)
	}
	assertMissingConfigKeys(t, persisted, "DanmuLen", "EntryMsg", "AI")

	merged, err := manager.GetConfig(roomID)
	if err != nil {
		t.Fatal(err)
	}
	if merged.DanmuLen != 40 || merged.EntryMsg != "off" {
		t.Fatalf("resource fields should fall back to defaults before runtime injection: %+v", merged)
	}
	if merged.LotteryEnable {
		t.Fatal("room-only setting was not persisted")
	}
}

func TestRoomConfigKeepsInlineBehaviorWithoutProfileBinding(t *testing.T) {
	manager, instancesDir := newRoomConfigTestManager(t)
	const roomID = 456
	writeRoomConfigTestFile(t, instancesDir, roomID, "RoomId: 456\nDanmuLen: 23\n")
	if err := manager.AddInstance(roomID, "legacy", false, "", 0, 0, false); err != nil {
		t.Fatal(err)
	}

	visible, err := manager.GetRoomConfig(roomID)
	if err != nil {
		t.Fatal(err)
	}
	if visible["DanmuLen"] != float64(23) {
		t.Fatalf("unbound inline behavior should remain editable: %+v", visible)
	}

	if _, err := manager.SaveRoomConfig(roomID, visible); err != nil {
		t.Fatal(err)
	}
	persistedData, err := os.ReadFile(filepath.Join(instancesDir, "456.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(string(persistedData)), "danmulen: 23") {
		t.Fatalf("inline behavior was unexpectedly removed:\n%s", persistedData)
	}
}

func TestRoomConfigKeepsCommandControllerUIDsOutsideBehaviorProfile(t *testing.T) {
	manager, instancesDir := newRoomConfigTestManager(t)
	const roomID = 789
	writeRoomConfigTestFile(t, instancesDir, roomID, "RoomId: 789\nCommandAllowedUIDs: [12345]\n")
	if err := manager.AddInstance(roomID, "room", false, "", 0, 7, false); err != nil {
		t.Fatal(err)
	}

	visible, err := manager.GetRoomConfig(roomID)
	if err != nil {
		t.Fatal(err)
	}
	uids, ok := visible["CommandAllowedUIDs"].([]any)
	if !ok || len(uids) != 1 || uids[0] != float64(12345) {
		t.Fatalf("room command controllers were not preserved: %+v", visible)
	}

	normalized, err := manager.SaveRoomConfig(roomID, map[string]any{
		"CommandAllowedUIDs": []any{float64(12345), float64(67890)},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := normalized["CommandAllowedUIDs"]; !ok {
		t.Fatalf("room command controllers were stripped: %+v", normalized)
	}

	persistedData, err := os.ReadFile(filepath.Join(instancesDir, "789.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(string(persistedData)), "commandalloweduids:") {
		t.Fatalf("room command controllers were not persisted:\n%s", persistedData)
	}
}

func TestRoomConfigRejectsInvalidCommandControllerUIDs(t *testing.T) {
	manager, _ := newRoomConfigTestManager(t)
	for name, uids := range map[string][]any{
		"zero":      {float64(0)},
		"negative":  {float64(-1)},
		"duplicate": {float64(12345), float64(12345)},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := manager.SaveRoomConfig(321, map[string]any{"CommandAllowedUIDs": uids}); err == nil {
				t.Fatal("invalid command controller UIDs were accepted")
			}
		})
	}
}

func newRoomConfigTestManager(t *testing.T) (*InstanceManager, string) {
	t.Helper()
	root := t.TempDir()
	defaultPath := filepath.Join(root, "etc", "default.yaml")
	instancesDir := filepath.Join(root, "etc", "instances")
	if err := os.MkdirAll(instancesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(defaultPath, []byte(roomConfigTestDefaults), 0o644); err != nil {
		t.Fatal(err)
	}
	return NewInstanceManager(defaultPath, instancesDir), instancesDir
}

func writeRoomConfigTestFile(t *testing.T, instancesDir string, roomID int, content string) {
	t.Helper()
	path := filepath.Join(instancesDir, strconv.Itoa(roomID)+".yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertMissingConfigKeys(t *testing.T, values map[string]any, names ...string) {
	t.Helper()
	for key := range values {
		for _, name := range names {
			if strings.EqualFold(key, name) {
				t.Fatalf("managed field %q was exposed or persisted: %+v", key, values)
			}
		}
	}
}
