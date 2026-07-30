package runner

import (
	"context"
	"github.com/xbclub/BilibiliDanmuRobot-Core/config"
	"github.com/xbclub/BilibiliDanmuRobot-Core/entity"
	"github.com/xbclub/BilibiliDanmuRobot-Core/handler"
	"github.com/xbclub/BilibiliDanmuRobot-Core/http"
	"github.com/xbclub/BilibiliDanmuRobot-Core/utiles"
	"github.com/zeromicro/go-zero/core/logx"
	"sync"
	"sync/atomic"
	"time"

	"bili_danmaku/internal/startup"
)

type Program struct {
	running    atomic.Bool
	roomID     int
	workCtx    context.Context
	workCancel context.CancelFunc
	cls        runtimeHandler
	mutex      *sync.Mutex
	stateMu    sync.Mutex
	runtime    RuntimeState
	configured config.Config
	onRuntime  func(RuntimeState)
	debugMode  bool
}

type runtimeHandler interface {
	InitStartWsClient()
	StopWsClient()
	SayGoodbye()
	StartWsClient() error
	ReloadConfigWithConfig(c config.Config) error
	SetRuntimeConfigChanged(func(config.Config, string) error)
}

type ProgramStartOptions struct {
	DebugMode           bool
	RuntimeChange       func(RuntimeState)
	PersistConfigChange func(config.Config, string) error
}

var newRuntimeHandler = func(c config.Config) (runtimeHandler, error) {
	return handler.NewWsHandlerWithConfig(c)
}

func NewProgram() *Program {
	return &Program{mutex: new(sync.Mutex)}
}

func (p *Program) Start() bool {
	var c config.Config
	defaultPath := startup.ResolveDefaultConfigPath()
	if err := startup.LoadConfigFrom(defaultPath, &c); err != nil {
		logx.Error(err)
		return false
	}
	return p.StartWithConfig(c)
}

func (p *Program) StartWithConfig(c config.Config) bool {
	return p.StartWithOptions(c, ProgramStartOptions{})
}

func (p *Program) StartWithOptions(c config.Config, options ProgramStartOptions) bool {
	if p.running.Load() {
		logx.Info("已启动跳过")
		return true
	}
	if !http.FileExists("token/bili_token.txt") || !http.FileExists("token/bili_token.json") {
		logx.Error("登录信息缺失，请先完成登录")
		return false
	}
	startup.SetupLog(c)
	if err := startup.EnsureDbDir(c); err != nil {
		logx.Errorf("数据库文件夹创建失败：%s", err)
		return false
	}
	cls, err := newRuntimeHandler(c)
	if err != nil {
		logx.Errorf("初始化运行时配置失败：%v", err)
		return false
	}
	p.cls = cls
	p.roomID = c.RoomId
	p.configured = c
	p.debugMode = options.DebugMode
	p.onRuntime = options.RuntimeChange
	p.runtime = RuntimeState{
		RoomId:     c.RoomId,
		Phase:      RuntimePhaseWaitingLive,
		LiveStatus: RuntimeLiveUnknown,
		DebugMode:  options.DebugMode,
		UpdatedAt:  time.Now(),
	}
	cls.SetRuntimeConfigChanged(func(effective config.Config, source string) error {
		persisted := options.PersistConfigChange != nil
		if persisted {
			if err := options.PersistConfigChange(effective, source); err != nil {
				return err
			}
		}
		p.updateRuntimeConfig(effective, source, persisted)
		return nil
	})
	p.workCtx, p.workCancel = context.WithCancel(context.Background())
	p.running.Store(true)
	p.publishRuntime(func(*RuntimeState) {})
	go p.Bili_danmaku_Start(p.workCtx)
	return true
}

func (p *Program) Stop() bool {
	if p.workCancel != nil {
		p.workCancel()
	}
	p.running.Store(false)
	p.publishRuntime(func(state *RuntimeState) {
		state.Phase = RuntimePhaseStopped
	})
	logx.Info("停止请求已处理")
	return true
}

func (p *Program) Restart() bool {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.cls != nil {
		var c config.Config
		if err := startup.LoadConfigFrom(startup.ResolveDefaultConfigPath(), &c); err != nil {
			logx.Error(err)
			return false
		}
		if err := startup.EnsureDbDir(c); err != nil {
			logx.Error(err)
			return false
		}
		err := p.cls.ReloadConfigWithConfig(c)
		if err != nil {
			logx.Error(err)
			return false
		}
		p.roomID = c.RoomId
		logx.Info("重载配置已完成")
	}
	return true
}

func (p *Program) Monitor() bool {
	return p.running.Load()
}

func (l *Program) Bili_danmaku_Start(workctx context.Context) {
	if !http.FileExists("token/bili_token.txt") || !http.FileExists("token/bili_token.json") {
		return
	}
	var err error
	http.InitHttpClient()

	var interval = 10 * time.Second
	t := time.NewTimer(interval)
	defer t.Stop()
	var info *entity.RoomInitInfo
	var preStatus int

	logx.Info("正在检测直播间是否开播...")
	if l.cls == nil {
		logx.Error("运行时弹幕处理器未初始化")
		return
	}
	l.cls.InitStartWsClient()
	if l.debugMode {
		logx.Infof("调试启动模式：跳过直播状态检查并连接直播间 %d", l.roomID)
		if err := l.cls.StartWsClient(); err != nil {
			logx.Errorf("调试启动连接失败：%v", err)
		} else {
			l.publishRuntime(func(state *RuntimeState) {
				state.Phase = RuntimePhaseDebug
				state.LiveStatus = RuntimeLiveBypassed
			})
		}
		<-workctx.Done()
		l.cls.StopWsClient()
		l.running.Store(false)
		l.publishRuntime(func(state *RuntimeState) {
			state.Phase = RuntimePhaseStopped
		})
		logx.Info("弹幕姬进程停止")
		return
	}
	for {
		select {

		case <-workctx.Done():
			if l.cls != nil {
				l.cls.StopWsClient()
			}
			l.running.Store(false)
			l.publishRuntime(func(state *RuntimeState) {
				state.Phase = RuntimePhaseStopped
			})
			logx.Info("弹幕姬进程停止")
			return

		case <-t.C:
			if info, err = http.RoomInit(l.roomID); err != nil {
				logx.Infof("RoomInit错误：%v", err)
				t.Reset(interval)
				continue
			}
			if info.Data.LiveStatus == entity.Live && preStatus == entity.NotStarted {
				logx.Infof("开播啦！%v", l.roomID)
				l.mutex.Lock()
				l.cls.StopWsClient()
				err := l.cls.StartWsClient()
				if err != nil {
					logx.Error(err)
					t.Reset(interval)
					continue
				}
				preStatus = entity.Live
				l.publishRuntime(func(state *RuntimeState) {
					state.Phase = RuntimePhaseLive
					state.LiveStatus = RuntimeLiveOnline
				})
				l.mutex.Unlock()
			} else if info.Data.LiveStatus != entity.Live && preStatus == entity.Live {
				logx.Info("下播啦！")
				preStatus = entity.NotStarted
				l.cls.SayGoodbye()
				l.cls.StopWsClient()
				l.publishRuntime(func(state *RuntimeState) {
					state.Phase = RuntimePhaseWaitingLive
					state.LiveStatus = RuntimeLiveOffline
				})
			} else if info.Data.LiveStatus != entity.Live {
				l.publishRuntime(func(state *RuntimeState) {
					state.Phase = RuntimePhaseWaitingLive
					state.LiveStatus = RuntimeLiveOffline
				})
			}
			t.Reset(interval)
		}
	}
}

func (p *Program) updateRuntimeConfig(effective config.Config, source string, persisted bool) {
	p.publishRuntime(func(state *RuntimeState) {
		if persisted {
			p.configured = effective
		}
		state.Overrides = runtimeBoolOverrides(p.configured, effective)
		state.LastConfigSource = source
		state.LastConfigChange = time.Now()
	})
}

func (p *Program) publishRuntime(update func(*RuntimeState)) {
	p.stateMu.Lock()
	update(&p.runtime)
	p.runtime.UpdatedAt = time.Now()
	state := p.runtime
	state.Overrides = cloneRuntimeOverrides(p.runtime.Overrides)
	listener := p.onRuntime
	p.stateMu.Unlock()
	if listener != nil {
		listener(state)
	}
}

func runtimeBoolOverrides(configured, effective config.Config) map[string]RuntimeBoolOverride {
	values := map[string]RuntimeBoolOverride{}
	add := func(name string, before, after bool) {
		if before != after {
			values[name] = RuntimeBoolOverride{Configured: before, Effective: after}
		}
	}
	add("InteractWord", configured.InteractWord, effective.InteractWord)
	add("EntryEffect", configured.EntryEffect, effective.EntryEffect)
	add("WelcomeHighWealthy", configured.WelcomeHighWealthy, effective.WelcomeHighWealthy)
	add("ThanksGift", configured.ThanksGift, effective.ThanksGift)
	add("KeywordReply", configured.KeywordReply, effective.KeywordReply)
	add("CronDanmu", configured.CronDanmu, effective.CronDanmu)
	if len(values) == 0 {
		return nil
	}
	return values
}

func cloneRuntimeOverrides(source map[string]RuntimeBoolOverride) map[string]RuntimeBoolOverride {
	if len(source) == 0 {
		return nil
	}
	result := make(map[string]RuntimeBoolOverride, len(source))
	for key, value := range source {
		result[key] = value
	}
	return result
}

func (l *Program) userlogin() error {
	var err error
	http.InitHttpClient()
	var loginUrl *entity.LoginUrl
	if loginUrl, err = http.GetLoginUrl(); err != nil {
		logx.Error(err)
		return err
	}

	if err = utiles.GenerateQr(loginUrl.Data.Url); err != nil {
		logx.Error(err)
		return err
	}

	if _, err = http.GetLoginInfo(loginUrl.Data.OauthKey); err != nil {
		logx.Error(err)
		return err
	}

	return err
}
