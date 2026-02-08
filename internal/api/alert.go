package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"bili_danmaku/internal/alert"
)

// handleAlertRules serves /api/alert/rules (GET/POST).
func (c *ControlServer) handleAlertRules(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if c == nil || c.alertStore == nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "alert store not initialized"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		rules, err := c.alertStore.ListRules()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("list rules: %v", err)})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: rules})
		return
	case http.MethodPost:
		var rule alert.Rule
		if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid json"})
			return
		}
		rule.Normalize()
		if err := rule.Validate(); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		if _, err := c.alertStore.CreateRule(&rule); err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("create rule: %v", err)})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: rule})
		return
	default:
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}
}

// handleAlertRule serves /api/alert/rules/{id} (PUT/DELETE).
func (c *ControlServer) handleAlertRule(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if c == nil || c.alertStore == nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "alert store not initialized"})
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/alert/rules/")
	path = strings.Trim(path, "/")
	if path == "" || strings.Contains(path, "/") {
		writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "rule not found"})
		return
	}
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid rule id"})
		return
	}

	switch r.Method {
	case http.MethodPut:
		var rule alert.Rule
		if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid json"})
			return
		}
		rule.ID = id
		rule.Normalize()
		if err := rule.Validate(); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		if err := c.alertStore.UpdateRule(&rule); err != nil {
			if errorsIsNoRows(err) {
				writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "rule not found"})
				return
			}
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("update rule: %v", err)})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: rule})
		return
	case http.MethodDelete:
		if err := c.alertStore.DeleteRule(id); err != nil {
			if errorsIsNoRows(err) {
				writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "rule not found"})
				return
			}
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("delete rule: %v", err)})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true})
		return
	default:
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}
}

// handleAlerts serves /api/alert/alerts (GET).
func (c *ControlServer) handleAlerts(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if c == nil || c.alertStore == nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "alert store not initialized"})
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	limit := 100
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid limit"})
			return
		}
		limit = v
	}

	items, err := c.alertStore.ListAlerts(limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("list alerts: %v", err)})
		return
	}
	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: items})
}

// handleAlertAck serves /api/alert/alerts/{id}/ack (POST).
func (c *ControlServer) handleAlertAck(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if c == nil || c.alertStore == nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "alert store not initialized"})
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/alert/alerts/")
	path = strings.Trim(path, "/")
	if !strings.HasSuffix(path, "/ack") {
		writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "unknown action"})
		return
	}
	idStr := strings.TrimSuffix(path, "/ack")
	idStr = strings.Trim(idStr, "/")
	if idStr == "" || strings.Contains(idStr, "/") {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid alert id"})
		return
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid alert id"})
		return
	}

	acked, err := c.alertStore.AckAlert(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("ack alert: %v", err)})
		return
	}
	if !acked {
		writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "alert not found or already acknowledged"})
		return
	}
	writeJSON(w, http.StatusOK, apiResponse{Code: true})
}

func errorsIsNoRows(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}
