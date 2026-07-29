package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func (c *ControlServer) handleBotAccounts(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if c.botAccountStore == nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "bot account store not initialized"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		items := c.botAccountStore.List()
		// Accounts bound by older releases have valid cookies but no identity
		// fields in bot_accounts.json. Surface the UID directly from the durable
		// cookie file so upgrading fixes their status without another QR scan.
		dataDir := resolveDataDir()
		for i := range items {
			if items[i].BiliUID != 0 || items[i].CookieStatus != "bound" {
				continue
			}
			items[i].BiliUID = readBiliUID(filepath.Join(dataDir, "token", "bot_accounts", items[i].ID, "bili_token.json"))
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: items})
		return
	case http.MethodPost:
		var req struct {
			Alias string `json:"alias"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid json"})
			return
		}
		acc, err := c.botAccountStore.Create(req.Alias)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: acc})
		return
	default:
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}
}

func readBiliUID(path string) int64 {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	var cookies map[string]string
	if err := json.Unmarshal(data, &cookies); err != nil {
		return 0
	}
	uid, _ := strconv.ParseInt(strings.TrimSpace(cookies["DedeUserID"]), 10, 64)
	return uid
}

func (c *ControlServer) handleBotAccount(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if c.botAccountStore == nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "bot account store not initialized"})
		return
	}

	// Extract path after prefix: /api/bot-accounts/{id}[/{action}...]
	p := strings.TrimPrefix(r.URL.Path, "/api/bot-accounts/")
	p = strings.Trim(p, "/")
	if p == "" {
		// Treat trailing slash as the collection endpoint.
		c.handleBotAccounts(w, r)
		return
	}
	parts := strings.Split(p, "/")
	id := parts[0]
	if !isSafeBotAccountID(id) {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid id"})
		return
	}

	dataDir := resolveDataDir()
	if strings.TrimSpace(dataDir) == "" {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "data dir not available"})
		return
	}

	// /api/bot-accounts/{id}
	if len(parts) == 1 {
		if r.Method != http.MethodDelete {
			writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
			return
		}

		// Deletion constraint: reject if referenced by any instance in etc/instances/index.json.
		inUse, err := isBotAccountInUse(filepath.Join(dataDir, "etc", "instances", "index.json"), id)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("check in-use failed: %v", err)})
			return
		}
		if inUse {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "bot account in use"})
			return
		}

		deleted, err := c.botAccountStore.Delete(id)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		if !deleted {
			writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "bot account not found"})
			return
		}

		// Best-effort cleanup: remove cookie dir if present.
		_ = os.RemoveAll(filepath.Join(dataDir, "token", "bot_accounts", id))

		writeJSON(w, http.StatusOK, apiResponse{Code: true})
		return
	}

	// /api/bot-accounts/{id}/bind
	if parts[1] == "bind" {
		if _, ok := c.botAccountStore.Get(id); !ok {
			writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "not found"})
			return
		}
		if len(parts) == 2 {
			if r.Method != http.MethodPost {
				writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
				return
			}
			loginURL, key, err := generateBiliQRCode(r.Context())
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to get login url"})
				return
			}
			writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: map[string]string{"url": loginURL, "key": key}})
			return
		}
		// /api/bot-accounts/{id}/bind/poll?key=...
		if len(parts) == 3 && parts[2] == "poll" {
			if r.Method != http.MethodGet {
				writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
				return
			}
			key := strings.TrimSpace(r.URL.Query().Get("key"))
			if key == "" {
				writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid key"})
				return
			}
			cookieDir := filepath.Join(dataDir, "token", "bot_accounts", id)
			res, err := pollBiliQRCode(r.Context(), key, cookieDir)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "failed to poll login status"})
				return
			}
			if res.Code == 0 {
				if _, ok, err := c.botAccountStore.MarkBound(id, res.Profile.UID, res.Profile.Username, res.Profile.AvatarURL); err != nil {
					writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: err.Error()})
					return
				} else if !ok {
					writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "not found"})
					return
				}
			}
			writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: map[string]interface{}{
				"state":   res.State,
				"code":    res.Code,
				"message": res.Message,
			}})
			return
		}
		writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "not found"})
		return
	}

	writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "not found"})
}

func isSafeBotAccountID(id string) bool {
	if id == "" {
		return false
	}
	if strings.Contains(id, "/") || strings.Contains(id, "\\") || strings.Contains(id, "..") {
		return false
	}
	// Current generator uses hex; keep validation strict to avoid path tricks.
	if len(id) != 32 {
		return false
	}
	for _, r := range id {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') {
			continue
		}
		return false
	}
	return true
}

func isBotAccountInUse(indexPath, id string) (bool, error) {
	data, err := os.ReadFile(indexPath)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	var idx struct {
		Instances []json.RawMessage `json:"instances"`
	}
	if err := json.Unmarshal(data, &idx); err != nil {
		return false, err
	}
	for _, raw := range idx.Instances {
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(raw, &obj); err != nil {
			// Ignore malformed entry, but keep scanning.
			continue
		}
		v, ok := obj["botAccountId"]
		if !ok {
			continue
		}
		var got string
		if err := json.Unmarshal(v, &got); err != nil {
			continue
		}
		if got == id {
			return true, nil
		}
	}
	return false, nil
}
