package runner

import (
	"context"
	"github.com/xbclub/BilibiliDanmuRobot-Core/config"
	"github.com/xbclub/BilibiliDanmuRobot-Core/entity"
	"github.com/xbclub/BilibiliDanmuRobot-Core/handler"
	"github.com/xbclub/BilibiliDanmuRobot-Core/http"
	"github.com/xbclub/BilibiliDanmuRobot-Core/svc"
	"github.com/xbclub/BilibiliDanmuRobot-Core/utiles"
	"github.com/zeromicro/go-zero/core/logx"
	"sync"
	"time"

	"bili_danmaku/internal/startup"
)

type Program struct {
	running    bool
	svcCtx     *svc.ServiceContext
	workCtx    context.Context
	workCancel context.CancelFunc
	cls        handler.WsHandler
	mutex      *sync.Mutex
}

func NewProgram() *Program {
	return &Program{cls: handler.NewWsHandler(),
		mutex: new(sync.Mutex),
	}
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
	p.cls = handler.NewWsHandler()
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
	p.svcCtx = svc.NewServiceContext(c)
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
	if p.cls != nil {
		err := p.cls.ReloadConfig()
		if err != nil {
			logx.Error(err)
			return false
		}
		logx.Info("重载配置已完成")
	}
	p.mutex.Unlock()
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
	l.cls = handler.NewWsHandler()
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
			if info, err = http.RoomInit(l.cls.GetSvc().Config.RoomId); err != nil {
				logx.Infof("RoomInit错误：%v", err)
				t.Reset(interval)
				continue
			}
			if info.Data.LiveStatus == entity.Live && preStatus == entity.NotStarted {
				logx.Infof("开播啦！%v", l.svcCtx.Config.RoomId)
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
