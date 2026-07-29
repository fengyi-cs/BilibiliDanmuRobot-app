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
	started  chan struct{}
	stopped  chan struct{}
	startOne sync.Once
	stopOne  sync.Once
}

func (f *fakeRuntimeHandler) InitStartWsClient() {
	f.startOne.Do(func() { close(f.started) })
}

func (f *fakeRuntimeHandler) StopWsClient() {
	f.stopOne.Do(func() { close(f.stopped) })
}

func (*fakeRuntimeHandler) SayGoodbye() {}

func (*fakeRuntimeHandler) StartWsClient() error { return nil }

func (*fakeRuntimeHandler) ReloadConfigWithConfig(config.Config) error { return nil }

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
