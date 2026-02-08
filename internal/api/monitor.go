package api

import (
	"net/http"
	"strconv"
	"strings"
)

// MonitorOverview contains aggregated instance statistics
type MonitorOverview struct {
	Total   int `json:"total"`
	Running int `json:"running"`
	Stopped int `json:"stopped"`
	Error   int `json:"error"`
}

// handleMonitorOverview returns aggregated instance statistics
func (c *ControlServer) handleMonitorOverview(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	items := c.manager.ListAll()
	overview := MonitorOverview{
		Total:   len(items),
		Running: 0,
		Stopped: 0,
		Error:   0,
	}

	for _, item := range items {
		switch item.State {
		case "running":
			overview.Running++
		case "stopped":
			overview.Stopped++
		case "failed", "backoff":
			overview.Error++
		}
	}

	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: overview})
}

// handleMonitorInstances returns list of all instances with their status
func (c *ControlServer) handleMonitorInstances(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	items := c.manager.ListAll()
	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: items})
}

// handleMonitorInstance returns status of a specific instance
func (c *ControlServer) handleMonitorInstance(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	// Extract roomId from query parameter
	roomIdStr := strings.TrimSpace(r.URL.Query().Get("id"))
	if roomIdStr == "" {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "missing id parameter"})
		return
	}

	roomId, err := strconv.Atoi(roomIdStr)
	if err != nil || roomId <= 0 {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid id parameter"})
		return
	}

	status, ok := c.manager.Status(roomId)
	if !ok {
		writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "instance not found"})
		return
	}

	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: status})
}
