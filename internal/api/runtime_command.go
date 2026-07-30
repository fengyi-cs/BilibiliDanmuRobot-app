package api

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"

	"bili_danmaku/internal/behaviorprofile"
)

const workerControlHeader = "X-BDR-Worker-Token"

func newWorkerControlToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func workerControlURL(addr net.Addr) string {
	tcpAddr, ok := addr.(*net.TCPAddr)
	if !ok {
		return ""
	}
	host := "127.0.0.1"
	if tcpAddr.IP != nil && tcpAddr.IP.To4() == nil {
		host = "::1"
	}
	if tcpAddr.IP != nil && !tcpAddr.IP.IsUnspecified() && !tcpAddr.IP.IsLoopback() {
		host = tcpAddr.IP.String()
	}
	return "http://" + net.JoinHostPort(host, strconv.Itoa(tcpAddr.Port)) + "/api/internal/runtime-command"
}

func (c *ControlServer) handleWorkerRuntimeCommand(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}
	providedToken := strings.TrimSpace(r.Header.Get(workerControlHeader))
	expectedToken := strings.TrimSpace(c.workerControlToken)
	if providedToken == "" || expectedToken == "" || subtle.ConstantTimeCompare([]byte(providedToken), []byte(expectedToken)) != 1 {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized worker"})
		return
	}
	if c.manager == nil || c.behaviorProfileStore == nil {
		writeJSON(w, http.StatusServiceUnavailable, apiResponse{Code: false, Msg: "behavior profile store unavailable"})
		return
	}
	var req struct {
		RoomId  int    `json:"roomId"`
		Command string `json:"command"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	if err := decoder.Decode(&req); err != nil || req.RoomId <= 0 || strings.TrimSpace(req.Command) == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid runtime command request"})
		return
	}
	profileID := c.manager.BehaviorProfileID(req.RoomId)
	if profileID <= 0 {
		writeJSON(w, http.StatusConflict, apiResponse{Code: false, Msg: "room has no bound behavior profile"})
		return
	}
	if err := c.behaviorProfileStore.ApplyLiveCommand(profileID, req.Command); err != nil {
		if errors.Is(err, behaviorprofile.ErrUnsupportedLiveCommand) {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: err.Error()})
		return
	}
	c.manager.MarkBehaviorProfilePendingRestartExcept(profileID, req.RoomId)
	writeJSON(w, http.StatusOK, apiResponse{Code: true})
}
