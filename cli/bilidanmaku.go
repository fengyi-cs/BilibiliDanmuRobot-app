package main

import (
	"bufio"
	"flag"
	"fmt"
	"github.com/xbclub/BilibiliDanmuRobot-Core/config"
	"github.com/xbclub/BilibiliDanmuRobot-Core/entity"
	"github.com/xbclub/BilibiliDanmuRobot-Core/http"
	"github.com/xbclub/BilibiliDanmuRobot-Core/logic"
	"github.com/xbclub/BilibiliDanmuRobot-Core/utiles"
	"github.com/zeromicro/go-zero/core/logx"
	"os"
	"os/signal"
	"syscall"

	"bili_danmaku/internal/runner"
	"bili_danmaku/internal/startup"
)

var configFile = flag.String("f", "etc/bilidanmaku-api.yaml", "the config file")
var Version string

func main() {
	flag.Parse()
	var err error
	var c config.Config
	if err = startup.LoadConfigFrom(*configFile, &c); err != nil {
		logx.Error(err)
		return
	}
	startup.SetupLog(c)

	logx.Infof("当前版本: %s", Version)
	logx.Infof("监听直播间: %d", c.RoomId)
	if err = startup.EnsureDir("./token"); err != nil {
		panic(fmt.Sprintf("无法创建token文件夹 请手动创建:%s", err))
	}
	if err = startup.EnsureDbDir(c); err != nil {
		logx.Errorf("数据库文件夹创建失败：%s", err)
		panic(fmt.Sprintf("无法创建数据库文件夹 请手动创建:%s", err))
	}
	http.InitHttpClient()
	// 判断是否存在历史cookie
	if http.FileExists("token/bili_token.txt") && http.FileExists("token/bili_token.json") {
		err = http.SetHistoryCookie()
		if err != nil {
			if err = userlogin(); err != nil {
				logx.Errorf("用户登录失败：%v", err)
				return
			}
		}
		logx.Info("用户登录成功")
	} else {
		if err = userlogin(); err != nil {
			logx.Errorf("用户登录失败：%v", err)
			return
		}
		logx.Info("用户登录成功")
	}
	program := runner.NewProgram()
	if !program.StartWithConfig(c) {
		return
	}

	input := make(chan string)
	if c.CustomizeBullet {
		logx.Info("启动命令行输入线程...")
		go getTerminalInput(input)
	}

	sig := make(chan os.Signal)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	for {
		select {
		case <-sig:
			program.Stop()
			return
		case ta := <-input:
			if c.CustomizeBullet {
				logic.PushToBulletSender(ta)
			}
		}
	}
}
func userlogin() error {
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
func getTerminalInput(input chan string) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		scanner.Scan()
		input <- scanner.Text()
	}
}
