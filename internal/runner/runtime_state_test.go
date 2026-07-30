package runner

import (
	"testing"
	"time"
)

func TestRuntimeStateRoundTrip(t *testing.T) {
	runtimeDir := t.TempDir()
	want := RuntimeState{
		RoomId:     12345,
		Phase:      RuntimePhaseWaitingLive,
		LiveStatus: RuntimeLiveOffline,
		Overrides: map[string]RuntimeBoolOverride{
			"ThanksGift": {Configured: true, Effective: false},
		},
		LastConfigSource: "live_danmu_command:关闭礼物感谢",
		UpdatedAt:        time.Now().UTC().Truncate(time.Millisecond),
	}
	if err := WriteRuntimeState(runtimeDir, want); err != nil {
		t.Fatal(err)
	}
	got, err := ReadRuntimeState(runtimeDir, want.RoomId)
	if err != nil {
		t.Fatal(err)
	}
	if got.Phase != want.Phase || got.LiveStatus != want.LiveStatus {
		t.Fatalf("unexpected runtime state: %+v", got)
	}
	if override := got.Overrides["ThanksGift"]; !override.Configured || override.Effective {
		t.Fatalf("unexpected runtime override: %+v", override)
	}
	if err := RemoveRuntimeState(runtimeDir, want.RoomId); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadRuntimeState(runtimeDir, want.RoomId); err == nil {
		t.Fatal("runtime state still exists after removal")
	}
}

func TestDebugModePersistsInInstanceIndex(t *testing.T) {
	root := t.TempDir()
	manager := NewInstanceManager("", root)
	if err := manager.AddInstance(12345, "debug room", false, "", 0, 0, true); err != nil {
		t.Fatal(err)
	}
	items := manager.ListAll()
	if len(items) != 1 || !items[0].DebugMode {
		t.Fatalf("debug mode was not returned from index: %+v", items)
	}

	reloaded := NewInstanceManager("", root)
	items = reloaded.ListAll()
	if len(items) != 1 || !items[0].DebugMode {
		t.Fatalf("debug mode was not persisted: %+v", items)
	}
}

func TestRuntimeConfigChangesAreMarkedPendingRestart(t *testing.T) {
	manager := NewInstanceManager("", t.TempDir())
	inst := manager.getOrCreate(12345)
	inst.setState(InstanceRunning, "", time.Time{})

	manager.markConfigPendingRestart(12345)
	status, ok := manager.Status(12345)
	if !ok || !status.ConfigPendingRestart {
		t.Fatalf("running instance was not marked pending restart: %+v", status)
	}

	inst.recordReload()
	status, _ = manager.Status(12345)
	if status.ConfigPendingRestart {
		t.Fatalf("pending restart was not cleared after reload: %+v", status)
	}
}

func TestBehaviorProfileLiveCommandMarksOtherRoomsPendingRestart(t *testing.T) {
	manager := NewInstanceManager("", t.TempDir())
	for _, roomID := range []int{101, 202} {
		if err := manager.AddInstance(roomID, "room", false, "", 0, 9, false); err != nil {
			t.Fatal(err)
		}
		manager.getOrCreate(roomID).setState(InstanceRunning, "", time.Time{})
	}

	manager.MarkBehaviorProfilePendingRestartExcept(9, 101)
	source, _ := manager.Status(101)
	other, _ := manager.Status(202)
	if source.ConfigPendingRestart {
		t.Fatal("room that applied the live command was marked pending restart")
	}
	if !other.ConfigPendingRestart {
		t.Fatal("other running room sharing the profile was not marked pending restart")
	}
}
