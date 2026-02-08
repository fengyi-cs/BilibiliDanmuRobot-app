package api

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const envDataDir = "BDR_DATA_DIR"

// logFileInfo represents a log file metadata.
type logFileInfo struct {
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	ModTime int64  `json:"modTime"` // Unix timestamp
}

// logContentResponse represents log file content response.
type logContentResponse struct {
	Name    string `json:"name"`
	Content string `json:"content"`
	Lines   int    `json:"lines"`
}

// handleLogFiles serves /api/logs (GET) - list all .log files in logs directory.
func (c *ControlServer) handleLogFiles(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	dataDir := os.Getenv(envDataDir)
	if dataDir == "" {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "BDR_DATA_DIR not set"})
		return
	}

	logsDir := filepath.Join(dataDir, "logs")
	entries, err := os.ReadDir(logsDir)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("read logs directory: %v", err)})
		return
	}

	var files []logFileInfo
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !strings.HasSuffix(entry.Name(), ".log") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		files = append(files, logFileInfo{
			Name:    entry.Name(),
			Size:    info.Size(),
			ModTime: info.ModTime().Unix(),
		})
	}

	// Sort by modTime descending (newest first)
	sort.Slice(files, func(i, j int) bool {
		return files[i].ModTime > files[j].ModTime
	})

	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: files})
}

// handleLogContent serves /api/logs/ (GET) - read single log file content.
// Supports ?tail=N query parameter (default: all lines, max: 1000).
func (c *ControlServer) handleLogContent(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	// Extract filename from path: /api/logs/{filename}
	path := strings.TrimPrefix(r.URL.Path, "/api/logs/")
	path = strings.Trim(path, "/")
	if path == "" || strings.Contains(path, "/") || strings.Contains(path, "\\") || strings.Contains(path, "..") {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid filename"})
		return
	}

	dataDir := os.Getenv(envDataDir)
	if dataDir == "" {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "BDR_DATA_DIR not set"})
		return
	}

	logPath := filepath.Join(dataDir, "logs", path)

	// Verify file exists and is within logs directory
	absLogPath, err := filepath.Abs(logPath)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("resolve path: %v", err)})
		return
	}
	absLogsDir, err := filepath.Abs(filepath.Join(dataDir, "logs"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("resolve logs dir: %v", err)})
		return
	}
	if !strings.HasPrefix(absLogPath, absLogsDir+string(filepath.Separator)) {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid filename"})
		return
	}

	content, err := os.ReadFile(logPath)
	if err != nil {
		if os.IsNotExist(err) {
			writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "log file not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("read log file: %v", err)})
		return
	}

	// Parse tail parameter
	tailParam := strings.TrimSpace(r.URL.Query().Get("tail"))
	var tailLines int
	if tailParam != "" {
		tail, err := strconv.Atoi(tailParam)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid tail parameter"})
			return
		}
		if tail <= 0 {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "tail must be positive"})
			return
		}
		if tail > 1000 {
			tail = 1000
		}
		tailLines = tail
	}

	// Split content into lines
	lines := strings.Split(string(content), "\n")
	totalLines := len(lines)

	// Apply tail if specified
	if tailLines > 0 && tailLines < totalLines {
		lines = lines[totalLines-tailLines:]
	}

	finalContent := strings.Join(lines, "\n")

	writeJSON(w, http.StatusOK, apiResponse{
		Code: true,
		Data: logContentResponse{
			Name:    path,
			Content: finalContent,
			Lines:   len(lines),
		},
	})
}
