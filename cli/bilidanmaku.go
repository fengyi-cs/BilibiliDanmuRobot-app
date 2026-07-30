package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/xbclub/BilibiliDanmuRobot-Core/config"
	"github.com/xbclub/BilibiliDanmuRobot-Core/entity"
	corehttp "github.com/xbclub/BilibiliDanmuRobot-Core/http"
	"github.com/xbclub/BilibiliDanmuRobot-Core/logic"
	"github.com/xbclub/BilibiliDanmuRobot-Core/utiles"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"bili_danmaku/internal/aitemplate"
	"bili_danmaku/internal/alert"
	controlapi "bili_danmaku/internal/api"
	"bili_danmaku/internal/behaviorprofile"
	"bili_danmaku/internal/bootstrap"
	"bili_danmaku/internal/runner"
	"bili_danmaku/internal/startup"
)

var configFile = flag.String("f", "etc/bilidanmaku-api.yaml", "the config file")
var apiAddr = flag.String("api-addr", "127.0.0.1:9876", "control API address")
var apiToken = flag.String("api-token", "", "control API token")
var serveAddr = flag.String("serve-addr", "", "control API listen address (api serve)")
var webDir = flag.String("web-dir", "", "web console directory (api serve)")
var dataDir = flag.String("data-dir", "", "data directory (api serve / workers)")
var autoStart = flag.Bool("auto-start", true, "auto start enabled instances (api serve)")
var Version string

func main() {
	flag.Parse()
	if handled := handleControlCommands(); handled {
		return
	}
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
	corehttp.InitHttpClient()
	// 判断是否存在历史cookie
	if corehttp.FileExists("token/bili_token.txt") && corehttp.FileExists("token/bili_token.json") {
		err = corehttp.SetHistoryCookie()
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

	sig := make(chan os.Signal, 1)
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

func handleControlCommands() bool {
	args := flag.Args()
	if len(args) == 0 {
		return false
	}
	if args[0] != "instance" && args[0] != "config" && args[0] != "diag" && args[0] != "api" && args[0] != "robot" {
		return false
	}
	if args[0] == "instance" {
		return handleInstanceCommand(args[1:])
	}
	if args[0] == "config" {
		return handleConfigCommand(args[1:])
	}
	if args[0] == "diag" {
		return handleDiagCommand(args[1:])
	}
	if args[0] == "api" {
		return handleAPICommand(args[1:])
	}
	if args[0] == "robot" {
		return handleRobotCommand(args[1:])
	}
	return false
}

func handleRobotCommand(args []string) bool {
	if len(args) == 0 {
		printRobotUsage()
		return true
	}
	switch args[0] {
	case "run":
		cfgPath := ""
		dryRun := false
		debugStart := false
		runDataDir := ""
		for i := 1; i < len(args); i++ {
			arg := args[i]
			if arg == "--dry-run" {
				dryRun = true
				continue
			}
			if arg == "--debug-start" {
				debugStart = true
				continue
			}
			if arg == "--data-dir" {
				if i+1 < len(args) {
					runDataDir = args[i+1]
					i++
				}
				continue
			}
			if strings.HasPrefix(arg, "--data-dir=") {
				runDataDir = strings.TrimPrefix(arg, "--data-dir=")
				continue
			}
			if arg == "--config" || arg == "-c" {
				if i+1 < len(args) {
					cfgPath = args[i+1]
					i++
				}
				continue
			}
			if strings.HasPrefix(arg, "--config=") {
				cfgPath = strings.TrimPrefix(arg, "--config=")
				continue
			}
			if cfgPath == "" {
				cfgPath = arg
			}
		}
		if cfgPath == "" {
			fmt.Println("config required")
			printRobotUsage()
			return true
		}
		code := runRobotWorker(runDataDir, cfgPath, dryRun, debugStart)
		os.Exit(code)
		return true
	default:
		printRobotUsage()
		return true
	}
}

// Worker mode: run a single-room robot process.
// This is intentionally non-interactive: it requires existing login tokens.
func runRobotWorker(runDataDir, cfgPath string, dryRun, debugStart bool) int {
	data := runDataDir
	if data == "" {
		data = os.Getenv("BDR_DATA_DIR")
	}
	if data != "" {
		_ = os.Setenv("BDR_DATA_DIR", data)
		if err := os.Chdir(data); err != nil {
			logx.Errorf("[worker] chdir data-dir failed: %v", err)
			return 6
		}
	}

	var c config.Config
	if err := startup.LoadConfigFrom(cfgPath, &c); err != nil {
		logx.Error(err)
		return 2
	}
	startup.SetupLog(c)
	logx.Infof("[worker] 当前版本: %s", Version)
	logx.Infof("[worker] 监听直播间: %d", c.RoomId)
	if err := startup.EnsureDir("./token"); err != nil {
		logx.Errorf("[worker] token dir failed: %v", err)
		return 6
	}
	if err := startup.EnsureDbDir(c); err != nil {
		logx.Errorf("[worker] db dir failed: %v", err)
		return 6
	}
	if dryRun {
		logx.Info("[worker] dry-run: 跳过登录校验与B站连接，仅用于进程管理联调")
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		return 0
	}
	corehttp.InitHttpClient()
	if !corehttp.FileExists("token/bili_token.txt") || !corehttp.FileExists("token/bili_token.json") {
		logx.Error("[worker] 登录信息缺失：需要预先提供 token/bili_token.txt 和 token/bili_token.json")
		return 3
	}
	if err := corehttp.SetHistoryCookie(); err != nil {
		logx.Errorf("[worker] 读取登录信息失败：%v", err)
		return 4
	}

	program := runner.NewProgram()
	runtimeDir := filepath.Join(startup.InstancesDir, "_runtime")
	if !program.StartWithOptions(c, runner.ProgramStartOptions{
		DebugMode: debugStart,
		PersistConfigChange: func(_ config.Config, source string) error {
			return persistWorkerRuntimeCommand(c.RoomId, source)
		},
		RuntimeChange: func(state runner.RuntimeState) {
			if err := runner.WriteRuntimeState(runtimeDir, state); err != nil {
				logx.Errorf("[worker] 写入运行态失败：%v", err)
			}
		},
	}) {
		return 5
	}
	defer func() {
		if err := runner.RemoveRuntimeState(runtimeDir, c.RoomId); err != nil {
			logx.Errorf("[worker] 清理运行态失败：%v", err)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	_ = program.Stop()
	return 0
}

func persistWorkerRuntimeCommand(roomID int, source string) error {
	const sourcePrefix = "live_danmu_command:"
	command, ok := strings.CutPrefix(source, sourcePrefix)
	if !ok || strings.TrimSpace(command) == "" {
		return fmt.Errorf("unsupported runtime config source %q", source)
	}
	endpoint := strings.TrimSpace(os.Getenv("BDR_WORKER_CONTROL_URL"))
	token := strings.TrimSpace(os.Getenv("BDR_WORKER_CONTROL_TOKEN"))
	if endpoint == "" || token == "" {
		return fmt.Errorf("worker control callback is unavailable")
	}
	body, err := json.Marshal(map[string]any{"roomId": roomID, "command": command})
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-BDR-Worker-Token", token)
	resp, err := (&http.Client{Timeout: 3 * time.Second}).Do(req)
	if err != nil {
		return fmt.Errorf("persist live command: %w", err)
	}
	defer resp.Body.Close()
	var result struct {
		Code bool   `json:"code"`
		Msg  string `json:"msg"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&result); err != nil {
		return fmt.Errorf("persist live command response: %w", err)
	}
	if resp.StatusCode != http.StatusOK || !result.Code {
		if result.Msg == "" {
			result.Msg = resp.Status
		}
		return fmt.Errorf("persist live command: %s", result.Msg)
	}
	return nil
}

func handleAPICommand(args []string) bool {
	if len(args) == 0 {
		printAPIUsage()
		return true
	}
	switch args[0] {
	case "serve":
		parseAPIServeArgs(args[1:])
		return serveControlAPI()
	default:
		printAPIUsage()
		return true
	}
}

func parseAPIServeArgs(args []string) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--serve-addr" {
			if i+1 < len(args) {
				*serveAddr = args[i+1]
				i++
			}
			continue
		}
		if strings.HasPrefix(arg, "--serve-addr=") {
			*serveAddr = strings.TrimPrefix(arg, "--serve-addr=")
			continue
		}
		if arg == "--web-dir" {
			if i+1 < len(args) {
				*webDir = args[i+1]
				i++
			}
			continue
		}
		if strings.HasPrefix(arg, "--web-dir=") {
			*webDir = strings.TrimPrefix(arg, "--web-dir=")
			continue
		}
		if arg == "--api-token" {
			if i+1 < len(args) {
				*apiToken = args[i+1]
				i++
			}
			continue
		}
		if strings.HasPrefix(arg, "--api-token=") {
			*apiToken = strings.TrimPrefix(arg, "--api-token=")
			continue
		}
		if arg == "--data-dir" {
			if i+1 < len(args) {
				*dataDir = args[i+1]
				i++
			}
			continue
		}
		if strings.HasPrefix(arg, "--data-dir=") {
			*dataDir = strings.TrimPrefix(arg, "--data-dir=")
			continue
		}
		if arg == "--auto-start" {
			*autoStart = true
			continue
		}
		if strings.HasPrefix(arg, "--auto-start=") {
			v := strings.TrimPrefix(arg, "--auto-start=")
			*autoStart = v != "false" && v != "0"
			continue
		}
	}
}

func serveControlAPI() bool {
	if strings.TrimSpace(Version) != "" {
		_ = os.Setenv("BDR_VERSION", Version)
	}
	if *dataDir != "" {
		_ = os.Setenv("BDR_DATA_DIR", *dataDir)
		_ = os.Chdir(*dataDir)
	}
	if *serveAddr != "" {
		_ = os.Setenv("BDR_API_ADDR", *serveAddr)
	}
	if *apiToken != "" {
		_ = os.Setenv("BDR_API_TOKEN", *apiToken)
	}
	if *webDir != "" {
		_ = os.Setenv("BDR_WEB_DIR", *webDir)
	}
	manager := runner.NewInstanceManager("", filepath.Join("etc", "instances"))

	// Optional alerting engine wiring (best-effort).
	var alertStore *alert.Store
	var alertEngine *alert.Engine
	store, err := alert.OpenStore(filepath.Join("db", "alerts.db"))
	if err != nil {
		logx.Errorf("alert store open failed (disabled): %v", err)
	} else {
		cfg := alert.SMTPConfigFromEnv()
		notifier := alert.NewSMTPNotifier(cfg)
		engine, err := alert.NewEngine(store, manager, notifier)
		if err != nil {
			logx.Errorf("alert engine init failed (disabled): %v", err)
			_ = store.Close()
		} else {
			alertStore = store
			alertEngine = engine
			alertEngine.OnError = func(err error) {
				if err != nil {
					logx.Errorf("alert engine error: %v", err)
				}
			}
		}
	}

	// Optional AI template store wiring (best-effort).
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
	if err := bootstrap.EnsureInstanceResources(manager, aiTemplateStore, behaviorProfileStore); err != nil {
		logx.Errorf("seed instance resource migration failed (continuing): %v", err)
	}

	control := controlapi.NewControlServer(manager, alertStore, alertEngine, aiTemplateStore, behaviorProfileStore)
	if err := control.Start(); err != nil {
		logx.Errorf("control server start failed: %v", err)
		return true
	}
	logx.Info("control server started")
	if alertEngine != nil {
		alertEngine.Start(context.Background())
		logx.Info("alert engine started")
	}
	if *autoStart {
		_ = manager.StartAll()
		logx.Info("auto-start enabled instances")
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	// Shutdown ordering:
	// 1) stop alert engine, 2) close alert store, 3) stop workers, 4) shutdown control server.
	if alertEngine != nil {
		alertEngine.Stop()
	}
	if alertStore != nil {
		_ = alertStore.Close()
	}
	if aiTemplateStore != nil {
		_ = aiTemplateStore.Close()
	}
	if behaviorProfileStore != nil {
		_ = behaviorProfileStore.Close()
	}

	// Stop running workers but keep index enabled state.
	_ = manager.StopAllRunning()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = control.Shutdown(ctx)
	return true
}

func handleInstanceCommand(args []string) bool {
	if len(args) == 0 {
		printInstanceUsage()
		return true
	}
	verb := args[0]
	switch verb {
	case "list":
		return callAPI("GET", "/api/instances", nil)
	case "index":
		if len(args) > 1 {
			return handleIndexCommand(args[1:])
		}
		return callAPI("GET", "/api/instances/index", nil)
	case "start-all":
		return callAPI("POST", "/api/instances/start-all", nil)
	case "stop-all":
		return callAPI("POST", "/api/instances/stop-all", nil)
	case "status", "start", "stop", "restart":
		if len(args) < 2 {
			fmt.Println("roomId required")
			return true
		}
		roomId := args[1]
		endpoint := fmt.Sprintf("/api/instances/%s", roomId)
		if verb == "status" {
			return callAPI("GET", endpoint, nil)
		}
		return callAPI("POST", endpoint+"/"+verb, nil)
	default:
		printInstanceUsage()
		return true
	}
}

func handleConfigCommand(args []string) bool {
	if len(args) == 0 {
		printConfigUsage()
		return true
	}
	verb := args[0]
	switch verb {
	case "get":
		if len(args) < 2 {
			fmt.Println("roomId required")
			return true
		}
		endpoint := fmt.Sprintf("/api/instances/%s/config", args[1])
		return callAPI("GET", endpoint, nil)
	case "set":
		if len(args) < 3 {
			fmt.Println("roomId and file required")
			return true
		}
		body, err := os.ReadFile(filepath.Clean(args[2]))
		if err != nil {
			fmt.Println("read config failed:", err)
			return true
		}
		var cfg config.Config
		if err := yamlToJSON(body, &cfg); err != nil {
			fmt.Println("invalid yaml:", err)
			return true
		}
		payload, _ := json.Marshal(cfg)
		endpoint := fmt.Sprintf("/api/instances/%s/config", args[1])
		return callAPI("PUT", endpoint, payload)
	case "validate":
		if len(args) < 2 {
			fmt.Println("roomId required")
			return true
		}
		if len(args) == 2 {
			fmt.Println("config file required")
			return true
		}
		body, err := os.ReadFile(filepath.Clean(args[2]))
		if err != nil {
			fmt.Println("read config failed:", err)
			return true
		}
		var cfg config.Config
		if err := yamlToJSON(body, &cfg); err != nil {
			fmt.Println("invalid yaml:", err)
			return true
		}
		payload, _ := json.Marshal(cfg)
		endpoint := fmt.Sprintf("/api/instances/%s/validate", args[1])
		return callAPI("POST", endpoint, payload)
	case "history":
		if len(args) < 2 {
			fmt.Println("roomId required (use 'default' for default config)")
			return true
		}
		return callConfigHistory(args[1])
	case "rollback":
		if len(args) < 3 {
			fmt.Println("roomId and history name required")
			return true
		}
		return callConfigRollback(args[1], args[2])
	default:
		printConfigUsage()
		return true
	}
}

func handleIndexCommand(args []string) bool {
	if len(args) == 0 {
		printIndexUsage()
		return true
	}
	switch args[0] {
	case "add":
		if len(args) < 2 {
			fmt.Println("roomId required")
			return true
		}
		roomId := args[1]
		alias := ""
		enabled := true
		if len(args) >= 3 {
			alias = args[2]
		}
		payload, _ := json.Marshal(map[string]interface{}{
			"roomId":  roomId,
			"alias":   alias,
			"enabled": enabled,
		})
		return callAPI("POST", "/api/instances/index", payload)
	case "update":
		if len(args) < 2 {
			fmt.Println("roomId required")
			return true
		}
		roomId := args[1]
		alias := ""
		enabled := true
		if len(args) >= 3 {
			alias = args[2]
		}
		if len(args) >= 4 {
			enabled = args[3] != "false"
		}
		payload, _ := json.Marshal(map[string]interface{}{
			"roomId":  roomId,
			"alias":   alias,
			"enabled": enabled,
		})
		return callAPI("PUT", "/api/instances/index", payload)
	case "remove":
		if len(args) < 2 {
			fmt.Println("roomId required")
			return true
		}
		endpoint := fmt.Sprintf("/api/instances/index?roomId=%s", args[1])
		return callAPI("DELETE", endpoint, nil)
	default:
		printIndexUsage()
		return true
	}
}

func callAPI(method, path string, payload []byte) bool {
	client := &http.Client{Timeout: 10 * time.Second}
	url := fmt.Sprintf("http://%s%s", *apiAddr, path)
	var body io.Reader
	if payload != nil {
		body = bytes.NewReader(payload)
	}
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		fmt.Println("request failed:", err)
		return true
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token := *apiToken; token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("request failed:", err)
		return true
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	fmt.Println(string(data))
	return true
}

func yamlToJSON(data []byte, out *config.Config) error {
	var cfg config.Config
	if err := conf.LoadFromYamlBytes([]byte(os.ExpandEnv(string(data))), &cfg); err != nil {
		return err
	}
	*out = cfg
	return nil
}

func printInstanceUsage() {
	fmt.Println("instance commands: list | index | status <roomId> | start <roomId> | stop <roomId> | restart <roomId> | start-all | stop-all")
}

func printConfigUsage() {
	fmt.Println("config commands: get <roomId> | set <roomId> <file.yaml> | validate <roomId> <file.yaml> | history <roomId|default> | rollback <roomId|default> <history.yaml>")
}

func printIndexUsage() {
	fmt.Println("index commands: add <roomId> [alias] | update <roomId> [alias] [enabled] | remove <roomId>")
}

func handleDiagCommand(args []string) bool {
	if len(args) == 0 {
		printDiagUsage()
		return true
	}
	switch args[0] {
	case "export":
		return callAPI("GET", "/api/diag/export", nil)
	default:
		printDiagUsage()
		return true
	}
}

func printDiagUsage() {
	fmt.Println("diag commands: export")
}

func printAPIUsage() {
	fmt.Println("api commands: serve [--data-dir <path>] [--serve-addr <addr>] [--web-dir <path>] [--api-token <token>] [--auto-start=<true|false>]")
}

func printRobotUsage() {
	fmt.Println("robot commands: run --config <path> [--data-dir <path>] [--dry-run] [--debug-start]")
}

func callConfigHistory(target string) bool {
	if target == "default" {
		return callAPI("GET", "/api/config/default/history", nil)
	}
	endpoint := fmt.Sprintf("/api/instances/%s/history", target)
	return callAPI("GET", endpoint, nil)
}

func callConfigRollback(target, name string) bool {
	payload, _ := json.Marshal(map[string]string{"name": name})
	if target == "default" {
		return callAPI("POST", "/api/config/default/rollback", payload)
	}
	endpoint := fmt.Sprintf("/api/instances/%s/rollback", target)
	return callAPI("POST", endpoint, payload)
}
func userlogin() error {
	var err error
	corehttp.InitHttpClient()
	var loginUrl *entity.LoginUrl
	if loginUrl, err = corehttp.GetLoginUrl(); err != nil {
		logx.Error(err)
		return err
	}

	if err = utiles.GenerateQr(loginUrl.Data.Url); err != nil {
		logx.Error(err)
		return err
	}

	if _, err = corehttp.GetLoginInfo(loginUrl.Data.OauthKey); err != nil {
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
