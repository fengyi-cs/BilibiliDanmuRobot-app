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
	"time"

	"bili_danmaku/internal/startup"
)

type Program struct {
	running    bool
	roomID     int
	workCtx    context.Context
	workCancel context.CancelFunc
	cls        runtimeHandler
	mutex      *sync.Mutex
}

type runtimeHandler interface {
	InitStartWsClient()
	StopWsClient()
	SayGoodbye()
	StartWsClient() error
	ReloadConfigWithConfig(c config.Config) error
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
	if p.running {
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
	p.workCtx, p.workCancel = context.WithCancel(context.Background())
	p.running = true
	go p.Bili_danmaku_Start(p.workCtx)
	return true
}

func (p *Program) Stop() bool {
	if p.workCancel != nil {
		p.workCancel()
	}
	p.running = false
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
	return p.running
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
	for l.running {
		select {

		case <-workctx.Done():
			if l.cls != nil {
				l.cls.StopWsClient()
			}
			l.running = false
			logx.Info("弹幕姬进程停止")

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
				l.mutex.Unlock()
			} else if info.Data.LiveStatus != entity.Live && preStatus == entity.Live {
				logx.Info("下播啦！")
				preStatus = entity.NotStarted
				l.cls.SayGoodbye()
				l.cls.StopWsClient()
			}
			t.Reset(interval)
		}
	}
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
