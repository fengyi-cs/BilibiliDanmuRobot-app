package runner

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/xbclub/BilibiliDanmuRobot-Core/config"
	"github.com/zeromicro/go-zero/core/logx"
)

type fakeRuntimeHandler struct {
	started        chan struct{}
	clientStarted  chan struct{}
	stopped        chan struct{}
	startOne       sync.Once
	clientStartOne sync.Once
	stopOne        sync.Once
	configChanged  func(config.Config, string) error
}

func (f *fakeRuntimeHandler) InitStartWsClient() {
	f.startOne.Do(func() { close(f.started) })
}

func (f *fakeRuntimeHandler) StopWsClient() {
	f.stopOne.Do(func() { close(f.stopped) })
}

func (*fakeRuntimeHandler) SayGoodbye() {}

func (f *fakeRuntimeHandler) StartWsClient() error {
	if f.clientStarted != nil {
		f.clientStartOne.Do(func() { close(f.clientStarted) })
	}
	return nil
}

func (*fakeRuntimeHandler) ReloadConfigWithConfig(config.Config) error { return nil }

func (f *fakeRuntimeHandler) SetRuntimeConfigChanged(observer func(config.Config, string) error) {
	f.configChanged = observer
}

func TestPersistedRuntimeConfigChangeUpdatesBaseline(t *testing.T) {
	program := NewProgram()
	program.configured = config.Config{ThanksGift: true, CronDanmu: true}
	program.runtime = RuntimeState{}
	effective := program.configured
	effective.ThanksGift = false

	program.updateRuntimeConfig(effective, "live_danmu_command:关闭礼物感谢", true)
	if program.configured.ThanksGift {
		t.Fatal("persisted runtime value did not become the configured baseline")
	}
	if len(program.runtime.Overrides) != 0 {
		t.Fatalf("persisted command was reported as a temporary override: %+v", program.runtime.Overrides)
	}
}

func TestStartWithConfigPassesResolvedRuntimeConfigOnce(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	if err := os.MkdirAll("token", 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"bili_token.txt", "bili_token.json"} {
		if err := os.WriteFile(filepath.Join("token", name), []byte("test"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	originalFactory := newRuntimeHandler
	t.Cleanup(func() { newRuntimeHandler = originalFactory })
	fake := &fakeRuntimeHandler{started: make(chan struct{}), stopped: make(chan struct{})}
	var received config.Config
	calls := 0
	newRuntimeHandler = func(c config.Config) (runtimeHandler, error) {
		calls++
		received = c
		return fake, nil
	}

	program := NewProgram()
	if calls != 0 {
		t.Fatalf("NewProgram initialized a handler before runtime config was available")
	}
	runtimeConfig := config.Config{
		RoomId:    517861,
		RobotName: "房间用户配置",
		DBPath:    filepath.Join(root, "db"),
		DBName:    "runtime.db",
		Log: logx.LogConf{
			Mode:     "console",
			Encoding: "plain",
			Level:    "error",
		},
	}
	if !program.StartWithConfig(runtimeConfig) {
		t.Fatal("StartWithConfig returned false")
	}
	select {
	case <-fake.started:
	case <-time.After(time.Second):
		t.Fatal("runtime handler did not start")
	}
	if calls != 1 {
		t.Fatalf("runtime handler initialized %d times, want 1", calls)
	}
	if received.RoomId != runtimeConfig.RoomId || received.RobotName != runtimeConfig.RobotName {
		t.Fatalf("runtime config was replaced: room=%d robot=%q", received.RoomId, received.RobotName)
	}

	program.Stop()
	select {
	case <-fake.stopped:
	case <-time.After(time.Second):
		t.Fatal("runtime handler did not stop")
	}
}

func TestDebugStartConnectsWithoutWaitingForLiveStatus(t *testing.T) {
	root := t.TempDir()
	t.Chdir(root)
	if err := os.MkdirAll("token", 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"bili_token.txt", "bili_token.json"} {
		if err := os.WriteFile(filepath.Join("token", name), []byte("test"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	originalFactory := newRuntimeHandler
	t.Cleanup(func() { newRuntimeHandler = originalFactory })
	fake := &fakeRuntimeHandler{
		started:       make(chan struct{}),
		clientStarted: make(chan struct{}),
		stopped:       make(chan struct{}),
	}
	newRuntimeHandler = func(config.Config) (runtimeHandler, error) { return fake, nil }

	states := make(chan RuntimeState, 8)
	program := NewProgram()
	if !program.StartWithOptions(config.Config{
		RoomId: 123,
		DBPath: filepath.Join(root, "db"),
		DBName: "runtime.db",
		Log:    logx.LogConf{Mode: "console", Encoding: "plain", Level: "error"},
	}, ProgramStartOptions{
		DebugMode:     true,
		RuntimeChange: func(state RuntimeState) { states <- state },
	}) {
		t.Fatal("StartWithOptions returned false")
	}
	select {
	case <-fake.clientStarted:
	case <-time.After(time.Second):
		t.Fatal("debug start waited for the live-status polling interval")
	}

	foundDebug := false
	deadline := time.After(time.Second)
	for !foundDebug {
		select {
		case state := <-states:
			foundDebug = state.Phase == RuntimePhaseDebug && state.LiveStatus == RuntimeLiveBypassed
		case <-deadline:
			t.Fatal("debug runtime state was not published")
		}
	}
	program.Stop()
}

func TestRuntimeConfigChangePublishesOnlyEffectiveOverrides(t *testing.T) {
	configured := config.Config{InteractWord: true, ThanksGift: true}
	effective := configured
	effective.InteractWord = false

	overrides := runtimeBoolOverrides(configured, effective)
	if len(overrides) != 1 {
		t.Fatalf("override count = %d, want 1", len(overrides))
	}
	got := overrides["InteractWord"]
	if !got.Configured || got.Effective {
		t.Fatalf("unexpected override: %+v", got)
	}
}
