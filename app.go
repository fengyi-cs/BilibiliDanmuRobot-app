package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/go-resty/resty/v2"
	"github.com/xbclub/BilibiliDanmuRobot-Core/config"
	"github.com/xbclub/BilibiliDanmuRobot-Core/entity"
	"github.com/xbclub/BilibiliDanmuRobot-Core/http"
	"github.com/zeromicro/go-zero/core/logx"
	"gopkg.in/yaml.v3"
	"io"
	httpx "net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"bili_danmaku/internal/aitemplate"
	"bili_danmaku/internal/api"
	"bili_danmaku/internal/behaviorprofile"
	"bili_danmaku/internal/runner"
	"bili_danmaku/internal/startup"
)

// App struct
type App struct {
	Vserion      string
	ctx          context.Context
	login        chan bool
	loginurl     *entity.LoginUrl
	loginstatus  int
	channelisrun bool
	loginCtx     context.Context
	loginCancel  context.CancelFunc
	program      *Program
	instances    *runner.InstanceManager
	control      *api.ControlServer

	aiTemplateStore      *aitemplate.Store
	behaviorProfileStore *behaviorprofile.Store
}

// NewApp creates a new App application struct
func NewApp(version string, program *Program) *App {
	http.InitHttpClient()
	manager := runner.NewInstanceManager("", filepath.Join("etc", "instances"))

	// Optional AI template store wiring (best-effort), mirroring the CLI path so
	// the embedded control plane can serve and merge bound templates too.
	var aiTemplateStore *aitemplate.Store
	if ts, err := aitemplate.Open(filepath.Join("db", "sqliteDataBase.db")); err != nil {
		logx.Errorf("ai template store open failed (disabled): %v", err)
	} else {
		aiTemplateStore = ts
	}

	// Optional behavior profile store wiring (best-effort).
	var behaviorProfileStore *behaviorprofile.Store
	if bs, err := behaviorprofile.Open(filepath.Join("db", "sqliteDataBase.db")); err != nil {
		logx.Errorf("behavior profile store open failed (disabled): %v", err)
	} else {
		behaviorProfileStore = bs
	}

	control := api.NewControlServer(manager, nil, nil, aiTemplateStore, behaviorProfileStore)
	return &App{Vserion: version, program: program, instances: manager, control: control, aiTemplateStore: aiTemplateStore, behaviorProfileStore: behaviorProfileStore}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if a.control != nil {
		if err := a.control.Start(); err != nil {
			logx.Error(err)
		}
	}
}

func (a *App) shutdown(ctx context.Context) {
	if a.control != nil {
		_ = a.control.Shutdown(ctx)
	}
	if a.behaviorProfileStore != nil {
		_ = a.behaviorProfileStore.Close()
	}
	if a.aiTemplateStore != nil {
		_ = a.aiTemplateStore.Close()
	}
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}
func (l *App) Userlogin() *entity.LoginUrl {
	if l.GetloginStatus() {
		return nil
	}
	var err error
	if l.login != nil && l.channelisrun {
		l.Stopwork()
	}
	l.login = make(chan bool)
	if l.loginurl, err = http.GetLoginUrl(); err != nil {
		logx.Error(err)
		return nil
	}
	l.loginstatus = 0
	l.loginCtx, l.loginCancel = context.WithCancel(context.Background())
	go l.work(l.loginCtx)
	l.channelisrun = true
	return l.loginurl
	//if err = utiles.GenerateQr(loginUrl.Data.Url); err != nil {
	//	logx.Error(err)
	//	return err
	//}
}
func (l *App) Getlogin() int {
	if l.loginstatus == 1 {
		l.Stopwork()
		return 1
	} else if l.loginstatus == 3 {
		l.Stopwork()
		return 3
	}
	return 2
}
func (l *App) work(ctx context.Context) {
	var err error
	var url = "https://passport.bilibili.com/x/passport-login/web/qrcode/poll?qrcode_key=" + l.loginurl.Data.OauthKey
	var resp *resty.Response
	var data *entity.LoginInfoData
	var file *os.File
	var CookieStr string
	var CookieList = make(map[string]string)
	cli := resty.New()
	pre := &entity.LoginInfoPre{}
	logx.Info("等待扫码登录...")
	nologin := true
	var w = 1 * time.Second
	var t = time.NewTimer(w)
	defer t.Stop()
	for nologin {
		select {
		case <-ctx.Done():
			//l.channelisrun = false
			logx.Info("登录线程退出")
			nologin = false
		case <-t.C:
			logx.Info("等待扫码中")

			if resp, err = cli.R().
				SetHeader("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/101.0.4951.64 Safari/537.36").
				Get(url); err != nil {
				logx.Error("请求getLoginInfo失败：", err)
				l.loginstatus = 3
			}

			if err = json.Unmarshal(resp.Body(), pre); err != nil {
				logx.Error("Unmarshal失败：", err, "body:", string(resp.Body()))
				l.loginstatus = 3
			}

			if pre.Code == 0 {

				data = &entity.LoginInfoData{}
				if err = json.Unmarshal(resp.Body(), data); err != nil {
					logx.Error("Unmarshal失败：", err, "body:", string(resp.Body()))
					l.loginstatus = 3
				}
				if data.Data.Code == 86038 {
					logx.Error(data.Data.Message)
				}
				if data.Data.Code == 0 {
					logx.Info("登录成功！")

					for _, v := range resp.Header().Values("Set-Cookie") {
						pair := strings.Split(v, ";")
						kv := strings.Split(pair[0], "=")
						CookieList[kv[0]] = kv[1]
						CookieStr += pair[0] + ";"
					}
					//使用追加模式打开文件
					file, err = os.OpenFile("token/bili_token.txt", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0666)
					if err != nil {
						logx.Errorf("打开文件错误：%v", err)
					}
					file.WriteString(CookieStr)
					file.Close()
					//使用追加模式打开文件
					file, err = os.OpenFile("token/bili_token.json", os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0666)
					if err != nil {
						logx.Errorf("打开文件错误：%v", err)
						l.loginstatus = 3
					}
					tokenstr, _ := json.Marshal(CookieList)
					file.WriteString(string(tokenstr))
					file.Close()
					l.loginstatus = 1
					l.Stopwork()
				}
				//l.Stopwork()
			}
			t.Reset(w)
		}
	}
}
func (l *App) Stopwork() {
	if l.loginCancel != nil {
		l.loginCancel()
	}
}

func (l *App) Onstop() bool {
	return true
}
func (l *App) GetloginStatus() bool {
	if http.FileExists("token/bili_token.txt") && http.FileExists("token/bili_token.json") {
		err := http.SetHistoryCookie()
		if err != nil {
			logx.Error(err)
			return false
		}
		status := http.GetUserInfo()
		return status.Islogin
	} else {
		return false
	}

}
func (l *App) GetUserInfo() *entity.UserinfoLite {
	return http.GetUserInfo()
}
func (l *App) WriteConfig(data string) *ConfigResponse {
	var c config.Config
	resp := new(ConfigResponse)
	err := json.Unmarshal([]byte(data), &c)
	if err != nil {
		logx.Error(err)
		resp.Code = false
		resp.Msg = err.Error()
		return resp
	}
	c.Log = logx.LogConf{
		ServiceName:         "",
		Mode:                "file",
		Encoding:            "plain",
		Path:                fmt.Sprintf("./logs/%v", c.RoomId),
		TimeFormat:          "",
		Level:               "info",
		MaxContentLength:    0,
		Compress:            false,
		Stat:                true,
		KeepDays:            0,
		StackCooldownMillis: 100,
		MaxBackups:          0,
		MaxSize:             0,
		Rotation:            "daily",
	}
	if err = startup.ValidateConfig(c); err != nil {
		logx.Error(err)
		resp.Code = false
		resp.Msg = err.Error()
		return resp
	}
	yamlBytes, err := yaml.Marshal(&c)
	if err != nil {
		logx.Errorf("Failed to marshal YAML: %v", err)
		resp.Code = false
		resp.Msg = err.Error()
		return resp
	}
	configPath := startup.ResolveDefaultConfigPath()
	if err = startup.WriteConfigWithHistory(configPath, yamlBytes, 10); err != nil {
		logx.Errorf("文件写入错误：%v", err)
		resp.Code = false
		resp.Msg = "文件写入错误：" + err.Error()
		return resp
	}

	err = Mustload(&c)
	if err != nil {
		logx.Error(err)
		resp.Code = false
		resp.Msg = err.Error()
		return resp
	}
	if l.program != nil && l.program.Monitor() {
		if !l.program.Restart() {
			resp.Code = false
			resp.Msg = "重载配置失败"
			return resp
		}
	}
	resp.Code = true
	return resp
}
func Mustload(c *config.Config) (err error) {
	return startup.LoadConfigFrom(startup.ResolveDefaultConfigPath(), c)
}
func (l *App) ReadConfig() *ConfigResponse {
	resp := new(ConfigResponse)
	var c config.Config
	err := Mustload(&c)
	if err != nil {
		logx.Error(err)
		resp.Code = false
		resp.Msg = err.Error()
		return resp
	}
	resp.Code = true
	resp.Form = c
	return resp
}

type UpdateResponse struct {
	Version   string `json:"version"`
	Link      string `json:"link"`
	ChangeLog string `json:"changeLog"`
}

type githubRelease struct {
	TagName string `json:"tag_name"`
	Name    string `json:"name"`
	Body    string `json:"body"`
	Assets  []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

const githubRepo = "fengyi-cs/BilibiliDanmuRobot-app"
const githubLatestReleaseURL = "https://api.github.com/repos/" + githubRepo + "/releases/latest"
const upgraderAssetName = "upgrader.exe"

func (l *App) GetVersion() string {
	return l.Vserion
}

func normalizeVersion(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	return v
}

func getGitHubToken() string {
	return strings.TrimSpace(os.Getenv("GITHUB_TOKEN"))
}

func fetchGitHubRelease() (*githubRelease, int, error) {
	req, err := httpx.NewRequest(httpx.MethodGet, githubLatestReleaseURL, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "BilibiliDanmuRobot")
	if token := getGitHubToken(); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := httpx.DefaultClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != httpx.StatusOK {
		return nil, resp.StatusCode, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}
	release := &githubRelease{}
	if err := json.NewDecoder(resp.Body).Decode(release); err != nil {
		return nil, resp.StatusCode, err
	}
	return release, resp.StatusCode, nil
}
func (l *App) CheckUpdate() *VersionResponse {
	versionresp := VersionResponse{Code: 2}

	release, status, err := fetchGitHubRelease()
	if err != nil {
		logx.Error(err)
		if status == httpx.StatusUnauthorized || status == httpx.StatusForbidden || status == httpx.StatusNotFound {
			versionresp.Msg = "更新仓库不可访问，请检查权限或设置 GITHUB_TOKEN"
		} else {
			versionresp.Msg = "获取更新信息失败"
		}
		return &versionresp
	}
	if release.TagName == "" {
		versionresp.Msg = "更新信息缺少版本号"
		return &versionresp
	}
	if normalizeVersion(l.Vserion) == normalizeVersion(release.TagName) {
		versionresp.Code = 0
		versionresp.Msg = "无需更新"
		return &versionresp
	}
	versionresp.Code = 1
	versionresp.Msg = release.TagName
	versionresp.Content = release.Body
	return &versionresp
}
func (l *App) GetUpdateUpgrader() string {
	release, status, err := fetchGitHubRelease()
	if err != nil {
		logx.Error(err)
		if status == httpx.StatusUnauthorized || status == httpx.StatusForbidden || status == httpx.StatusNotFound {
			return "更新仓库不可访问，请检查权限或设置 GITHUB_TOKEN"
		}
		return "获取更新信息失败"
	}
	var upgraderURL string
	for _, asset := range release.Assets {
		if strings.EqualFold(asset.Name, upgraderAssetName) {
			upgraderURL = asset.BrowserDownloadURL
			break
		}
	}
	if upgraderURL == "" {
		return "未找到升级程序下载项"
	}
	token := getGitHubToken()
	if token == "" {
		return "未设置 GITHUB_TOKEN，无法下载更新"
	}
	if err := downloadAndExtract(upgraderURL, token); err != nil {
		logx.Error("Error:", err)
		return "下载更新程序失败"
	}
	go func() {
		// 唤起upgrade.exe start是非阻塞 /B是隐藏窗口
		cmd := exec.Command("cmd.exe", "/C", "start", "upgrader.exe")
		if err := cmd.Start(); err != nil {
			fmt.Println(err)
		}
		fmt.Println("exit")
		os.Exit(0)
	}()
	return "升级程序初始化成功，即将开始升级"
}

//	func (l *App) StartProgram() bool {
//		err := l.program.Start()
//		if err != nil {
//			return false
//		}
//		return true
//	}
//
//	func (l *App) GetProgramStatus() bool {
//		return l.GetProgramStatus()
//	}
type ConfigResponse struct {
	Code bool
	Msg  string
	Form config.Config
}
type InstanceListResponse struct {
	Code  bool                    `json:"code"`
	Msg   string                  `json:"msg,omitempty"`
	Items []runner.InstanceStatus `json:"items"`
}
type InstanceActionResponse struct {
	Code   bool                  `json:"code"`
	Msg    string                `json:"msg,omitempty"`
	Status runner.InstanceStatus `json:"status"`
}
type VersionResponse struct {
	Code    int
	Msg     string
	Content string
}

func downloadAndExtract(link, token string) error {
	req, err := httpx.NewRequest(httpx.MethodGet, link, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/octet-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := httpx.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	logx.Info(link)
	defer resp.Body.Close()
	extractedFile, err := os.OpenFile(filepath.Base("upgrader.exe"), os.O_WRONLY|os.O_CREATE, 0755)
	defer extractedFile.Close()
	if err != nil {
		return err
	}
	_, err = io.Copy(extractedFile, resp.Body)
	if err != nil {
		return err
	}
	return nil
}

func (l *App) ListInstances() *InstanceListResponse {
	resp := &InstanceListResponse{Code: true}
	if l.instances == nil {
		resp.Code = false
		resp.Msg = "instance manager not initialized"
		return resp
	}
	resp.Items = l.instances.List()
	return resp
}

func (l *App) InstanceStatus(roomId int) *InstanceActionResponse {
	resp := &InstanceActionResponse{Code: true}
	if l.instances == nil {
		resp.Code = false
		resp.Msg = "instance manager not initialized"
		return resp
	}
	status, ok := l.instances.Status(roomId)
	if !ok {
		resp.Code = false
		resp.Msg = "instance not found"
		return resp
	}
	resp.Status = status
	return resp
}

func (l *App) StartInstance(roomId int) *InstanceActionResponse {
	resp := &InstanceActionResponse{Code: true}
	if l.instances == nil {
		resp.Code = false
		resp.Msg = "instance manager not initialized"
		return resp
	}
	status, err := l.instances.Start(roomId)
	if err != nil {
		resp.Code = false
		resp.Msg = err.Error()
		return resp
	}
	resp.Status = status
	return resp
}

func (l *App) StopInstance(roomId int) *InstanceActionResponse {
	resp := &InstanceActionResponse{Code: true}
	if l.instances == nil {
		resp.Code = false
		resp.Msg = "instance manager not initialized"
		return resp
	}
	status, err := l.instances.Stop(roomId)
	if err != nil {
		resp.Code = false
		resp.Msg = err.Error()
		return resp
	}
	resp.Status = status
	return resp
}
