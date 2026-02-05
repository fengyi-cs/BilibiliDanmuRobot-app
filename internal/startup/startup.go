package startup

import (
	"errors"
	"fmt"
	"os"

	"github.com/xbclub/BilibiliDanmuRobot-Core/config"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
)

func EnsureDir(path string) error {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := os.MkdirAll(path, 0755); err != nil {
			return fmt.Errorf("无法创建目录: %w", err)
		}
	}
	return nil
}

func EnsureDbDir(c config.Config) error {
	dbdir, err := os.Stat(c.DBPath)
	if os.IsNotExist(err) || !dbdir.IsDir() {
		if err := os.MkdirAll(c.DBPath, 0777); err != nil {
			return fmt.Errorf("无法创建数据库文件夹: %w", err)
		}
	}
	return nil
}

func SetupLog(c config.Config) {
	logx.MustSetup(c.Log)
	logx.DisableStat()
}

func LoadConfigFrom(path string, c *config.Config) (err error) {
	defer func() {
		if r := recover(); r != nil {
			errMsg := fmt.Sprintf("发生了panic错误：%v", r)
			err = errors.New(errMsg)
		}
	}()
	conf.MustLoad(path, c, conf.UseEnv())
	return nil
}
