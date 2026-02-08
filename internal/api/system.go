package api

import (
	"net/http"
	"os"
	"runtime"
	"strings"
	"time"
)

var startTime time.Time

// systemInfoResponse represents system information response.
type systemInfoResponse struct {
	Version        string `json:"version"`
	GoVersion      string `json:"go_version"`
	OS             string `json:"os"`
	Arch           string `json:"arch"`
	NumCPU         int    `json:"num_cpu"`
	NumGoroutine   int    `json:"num_goroutine"`
	MemAlloc       uint64 `json:"mem_alloc"`  // bytes
	MemSys         uint64 `json:"mem_sys"`    // bytes
	Uptime         int64  `json:"uptime"`     // seconds
	StartTime      int64  `json:"start_time"` // Unix timestamp
	DataDir        string `json:"data_dir"`
	SMTPConfigured bool   `json:"smtp_configured"`
}

// handleSystemInfo serves /api/system/info (GET) - returns system runtime information.
func (c *ControlServer) handleSystemInfo(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	// Collect memory stats
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	// Calculate uptime
	uptime := int64(0)
	if !startTime.IsZero() {
		uptime = int64(time.Since(startTime).Seconds())
	}

	// Check SMTP configuration
	smtpHost := strings.TrimSpace(os.Getenv("BDR_SMTP_HOST"))
	smtpConfigured := smtpHost != ""

	// Get version
	version := os.Getenv(envVersion)
	if strings.TrimSpace(version) == "" {
		version = "unknown"
	}

	// Get data directory
	dataDir := os.Getenv(envDataDir)
	if dataDir == "" {
		dataDir = "."
	}

	info := systemInfoResponse{
		Version:        version,
		GoVersion:      runtime.Version(),
		OS:             runtime.GOOS,
		Arch:           runtime.GOARCH,
		NumCPU:         runtime.NumCPU(),
		NumGoroutine:   runtime.NumGoroutine(),
		MemAlloc:       memStats.Alloc,
		MemSys:         memStats.Sys,
		Uptime:         uptime,
		StartTime:      startTime.Unix(),
		DataDir:        dataDir,
		SMTPConfigured: smtpConfigured,
	}

	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: info})
}
