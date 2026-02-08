package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	coreentity "github.com/xbclub/BilibiliDanmuRobot-Core/entity"
	corehttp "github.com/xbclub/BilibiliDanmuRobot-Core/http"
)

func (c *ControlServer) handleAuthQRCode(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	genURL := "https://passport.bilibili.com/x/passport-login/web/qrcode/generate"
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, genURL, nil)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to get login url"})
		return
	}
	// Keep UA consistent with poll handler to avoid Bili-side UA quirks.
	req.Header.Set("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/101.0.4951.64 Safari/537.36")

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to get login url"})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to get login url"})
		return
	}

	loginURL := &coreentity.LoginUrl{}
	if err := json.Unmarshal(body, loginURL); err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to get login url"})
		return
	}
	if strings.TrimSpace(loginURL.Data.Url) == "" || strings.TrimSpace(loginURL.Data.OauthKey) == "" {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to get login url"})
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: map[string]string{
		"url": loginURL.Data.Url,
		"key": loginURL.Data.OauthKey,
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

	pollURL := "https://passport.bilibili.com/x/passport-login/web/qrcode/poll?qrcode_key=" + url.QueryEscape(key)
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, pollURL, nil)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to poll login status"})
		return
	}
	// Match the GUI flow to minimize Bili-side UA issues.
	req.Header.Set("user-agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/101.0.4951.64 Safari/537.36")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to poll login status"})
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to poll login status"})
		return
	}

	pre := &coreentity.LoginInfoPre{}
	if err := json.Unmarshal(body, pre); err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to poll login status"})
		return
	}
	if pre.Code != 0 {
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: map[string]interface{}{
			"state":   "error",
			"code":    pre.Code,
			"message": strings.TrimSpace(pre.Message),
		}})
		return
	}

	data := &coreentity.LoginInfoData{}
	if err := json.Unmarshal(body, data); err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to poll login status"})
		return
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
		if err := os.MkdirAll("token", 0o755); err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to poll login status"})
			return
		}
		if err := os.WriteFile("token/bili_token.txt", []byte(cookieStr), 0o666); err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to poll login status"})
			return
		}
		tokenBytes, err := json.Marshal(cookieList)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to poll login status"})
			return
		}
		if err := os.WriteFile("token/bili_token.json", tokenBytes, 0o666); err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to poll login status"})
			return
		}
	}

	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: map[string]interface{}{
		"state":   state,
		"code":    pollCode,
		"message": message,
	}})
}

func (c *ControlServer) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	loggedIn := false
	if corehttp.FileExists("token/bili_token.txt") && corehttp.FileExists("token/bili_token.json") {
		if err := corehttp.SetHistoryCookie(); err == nil {
			info := corehttp.GetUserInfo()
			if info != nil {
				loggedIn = info.Islogin
			}
		}
	}

	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: map[string]bool{"loggedIn": loggedIn}})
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
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	if err := os.Remove("token/bili_token.txt"); err != nil && !os.IsNotExist(err) {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to logout"})
		return
	}
	if err := os.Remove("token/bili_token.json"); err != nil && !os.IsNotExist(err) {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to logout"})
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{Code: true})
}
