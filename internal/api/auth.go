package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	coreentity "github.com/xbclub/BilibiliDanmuRobot-Core/entity"
	corehttp "github.com/xbclub/BilibiliDanmuRobot-Core/http"
)

const (
	envAdminUser = "BDR_ADMIN_USER"
	envAdminPass = "BDR_ADMIN_PASS"
	biliLoginUA  = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/101.0.4951.64 Safari/537.36"
)

func resolveDataDir() string {
	dataDir := strings.TrimSpace(os.Getenv(envDataDir))
	if dataDir != "" {
		return dataDir
	}
	wd, err := os.Getwd()
	if err != nil {
		return ""
	}
	return wd
}

func generateBiliQRCode(ctx context.Context) (string, string, error) {
	genURL := "https://passport.bilibili.com/x/passport-login/web/qrcode/generate"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, genURL, nil)
	if err != nil {
		return "", "", err
	}
	// Keep UA consistent with poll handler to avoid Bili-side UA quirks.
	req.Header.Set("user-agent", biliLoginUA)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", err
	}

	loginURL := &coreentity.LoginUrl{}
	if err := json.Unmarshal(body, loginURL); err != nil {
		return "", "", err
	}
	if strings.TrimSpace(loginURL.Data.Url) == "" || strings.TrimSpace(loginURL.Data.OauthKey) == "" {
		return "", "", errors.New("empty qrcode response")
	}
	return loginURL.Data.Url, loginURL.Data.OauthKey, nil
}

type pollResult struct {
	State   string
	Code    int
	Message string
	Profile biliProfile
}

type biliProfile struct {
	UID       int64
	Username  string
	AvatarURL string
}

func biliProfileFromCookies(cookieList map[string]string) biliProfile {
	uid, _ := strconv.ParseInt(strings.TrimSpace(cookieList["DedeUserID"]), 10, 64)
	return biliProfile{UID: uid}
}

func fetchBiliProfile(ctx context.Context, cookie string) (biliProfile, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.bilibili.com/x/web-interface/nav", nil)
	if err != nil {
		return biliProfile{}, err
	}
	req.Header.Set("user-agent", biliLoginUA)
	req.Header.Set("cookie", cookie)

	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return biliProfile{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return biliProfile{}, errors.New("bilibili profile request failed")
	}

	var info coreentity.UserInfo
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&info); err != nil {
		return biliProfile{}, err
	}
	if info.Code != 0 || !info.Data.IsLogin || info.Data.Mid <= 0 {
		return biliProfile{}, errors.New("bilibili profile is not logged in")
	}
	return biliProfile{
		UID:       info.Data.Mid,
		Username:  strings.TrimSpace(info.Data.Uname),
		AvatarURL: strings.TrimSpace(info.Data.Face),
	}, nil
}

func pollBiliQRCode(ctx context.Context, key string, cookieDir string) (pollResult, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return pollResult{}, errors.New("invalid key")
	}

	pollURL := "https://passport.bilibili.com/x/passport-login/web/qrcode/poll?qrcode_key=" + url.QueryEscape(key)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pollURL, nil)
	if err != nil {
		return pollResult{}, err
	}
	// Match the GUI flow to minimize Bili-side UA issues.
	req.Header.Set("user-agent", biliLoginUA)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return pollResult{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return pollResult{}, err
	}

	pre := &coreentity.LoginInfoPre{}
	if err := json.Unmarshal(body, pre); err != nil {
		return pollResult{}, err
	}
	if pre.Code != 0 {
		return pollResult{State: "error", Code: pre.Code, Message: strings.TrimSpace(pre.Message)}, nil
	}

	data := &coreentity.LoginInfoData{}
	if err := json.Unmarshal(body, data); err != nil {
		return pollResult{}, err
	}

	pollCode := data.Data.Code
	message := strings.TrimSpace(data.Data.Message)
	state := "error"
	switch pollCode {
	case 86101:
		state = "pending"
	case 86090:
		state = "scanning"
	case 86038:
		state = "expired"
	case 0:
		state = "success"
	}

	if pollCode == 0 {
		cookieStr := ""
		cookieList := make(map[string]string)
		for _, v := range resp.Header.Values("Set-Cookie") {
			pair := strings.Split(v, ";")
			if len(pair) == 0 {
				continue
			}
			kv := strings.SplitN(pair[0], "=", 2)
			if len(kv) != 2 {
				continue
			}
			cookieList[kv[0]] = kv[1]
			cookieStr += pair[0] + ";"
		}
		if err := writeBiliCookies(cookieDir, cookieStr, cookieList); err != nil {
			return pollResult{}, err
		}
		profile := biliProfileFromCookies(cookieList)
		// Profile enrichment is best-effort: the durable login cookies and UID
		// from DedeUserID remain sufficient when the nav endpoint is unavailable.
		if remote, err := fetchBiliProfile(ctx, cookieStr); err == nil {
			profile = remote
		}
		return pollResult{State: state, Code: pollCode, Message: message, Profile: profile}, nil
	}

	return pollResult{State: state, Code: pollCode, Message: message}, nil
}

func writeBiliCookies(cookieDir, cookieStr string, cookieList map[string]string) error {
	cookieDir = strings.TrimSpace(cookieDir)
	if cookieDir == "" {
		return errors.New("empty cookieDir")
	}
	if err := os.MkdirAll(cookieDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(cookieDir, "bili_token.txt"), []byte(cookieStr), 0o666); err != nil {
		return err
	}
	tokenBytes, err := json.Marshal(cookieList)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(cookieDir, "bili_token.json"), tokenBytes, 0o666); err != nil {
		return err
	}
	return nil
}

func (c *ControlServer) handleAuthQRCode(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	loginURL, key, err := generateBiliQRCode(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to get login url"})
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: map[string]string{
		"url": loginURL,
		"key": key,
	}})
}

func (c *ControlServer) handleAuthQRCodePoll(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	key := strings.TrimSpace(r.URL.Query().Get("key"))
	if key == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid key"})
		return
	}

	dataDir := resolveDataDir()
	cookieDir := filepath.Join(dataDir, "token")
	res, err := pollBiliQRCode(r.Context(), key, cookieDir)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to poll login status"})
		return
	}
	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: map[string]interface{}{
		"state":   res.State,
		"code":    res.Code,
		"message": res.Message,
	}})
}

func (c *ControlServer) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	// v1.7: auth/status reflects backend session validity, not Bilibili cookie state.
	type resp struct {
		LoggedIn bool   `json:"loggedIn"`
		Username string `json:"username,omitempty"`
	}

	var out resp
	if bearer := parseBearerToken(r.Header.Get("Authorization")); bearer != "" {
		if info, ok := sessions.Validate(bearer); ok {
			out.LoggedIn = true
			out.Username = strings.TrimSpace(info.Username)
		} else {
			// Backward compatibility: allow legacy API token to count as logged in.
			legacy := strings.TrimSpace(os.Getenv(envToken))
			if legacy != "" && bearer == legacy {
				out.LoggedIn = true
			}
		}
	} else {
		legacy := strings.TrimSpace(os.Getenv(envToken))
		if legacy != "" && strings.TrimSpace(r.Header.Get("X-Auth-Token")) == legacy {
			out.LoggedIn = true
		}
	}

	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: out})
}

func (c *ControlServer) handleAuthUserInfo(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	info := corehttp.GetUserInfo()
	if info == nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to get user info"})
		return
	}
	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: info})
}

func (c *ControlServer) handleAuthLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	// v1.7: logout only invalidates the backend session token.
	if bearer := parseBearerToken(r.Header.Get("Authorization")); bearer != "" {
		_ = sessions.Invalidate(bearer)
		writeJSON(w, http.StatusOK, apiResponse{Code: true})
		return
	}
	// Backward compatibility: allow legacy token-based clients to call logout as a no-op.
	if checkAuth(r) {
		writeJSON(w, http.StatusOK, apiResponse{Code: true})
		return
	}
	writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
}

func (c *ControlServer) handleAuthLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	var req struct {
		Mode     string `json:"mode"`
		Token    string `json:"token,omitempty"`
		Username string `json:"username,omitempty"`
		Password string `json:"password,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid json"})
		return
	}

	mode := strings.TrimSpace(req.Mode)
	switch mode {
	case "token":
		legacy := strings.TrimSpace(os.Getenv(envToken))
		if legacy == "" {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "token mode disabled: BDR_API_TOKEN is not set"})
			return
		}
		posted := strings.TrimSpace(req.Token)
		if posted == "" {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "missing token"})
			return
		}
		if posted != legacy {
			writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "invalid token"})
			return
		}
		sessionToken, err := sessions.Create("token")
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to create session"})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: struct {
			SessionToken string `json:"sessionToken"`
		}{SessionToken: sessionToken}})
		return
	case "password":
		adminUser := strings.TrimSpace(os.Getenv(envAdminUser))
		adminPass := os.Getenv(envAdminPass)
		if adminUser == "" || strings.TrimSpace(adminPass) == "" {
			missing := make([]string, 0, 2)
			if adminUser == "" {
				missing = append(missing, envAdminUser)
			}
			if strings.TrimSpace(adminPass) == "" {
				missing = append(missing, envAdminPass)
			}
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "password mode disabled: missing " + strings.Join(missing, ", ")})
			return
		}
		user := strings.TrimSpace(req.Username)
		pass := req.Password
		if user == "" || pass == "" {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "missing username or password"})
			return
		}
		if user != adminUser || pass != adminPass {
			writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "invalid username or password"})
			return
		}
		sessionToken, err := sessions.Create(adminUser)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to create session"})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: struct {
			SessionToken string `json:"sessionToken"`
		}{SessionToken: sessionToken}})
		return
	default:
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid mode"})
		return
	}
}
