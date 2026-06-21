package api

import (
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	_ "github.com/glebarez/go-sqlite"
)

// aiStatsRoom is the per-room AI call statistics entry.
type aiStatsRoom struct {
	RoomId       int64 `json:"roomId"`
	Total        int64 `json:"total"`
	Success      int64 `json:"success"`
	Errors       int64 `json:"errors"`
	AvgLatencyMs int64 `json:"avgLatencyMs"`
	Tokens       int64 `json:"tokens"`
}

// aiStatsGlobal is the cross-room aggregate of AI call statistics.
type aiStatsGlobal struct {
	Total        int64 `json:"total"`
	Success      int64 `json:"success"`
	Errors       int64 `json:"errors"`
	AvgLatencyMs int64 `json:"avgLatencyMs"`
	Tokens       int64 `json:"tokens"`
}

// aiStatsResponse is the aggregate AI call statistics payload. The frontend
// (frontend-v2/src/api/aiStats.ts + views/Dashboard.vue) reads the nested
// shape { global: {...}, rooms: [...] }.
type aiStatsResponse struct {
	Global aiStatsGlobal `json:"global"`
	Rooms  []aiStatsRoom `json:"rooms"`
}

// handleAIStats aggregates AI call statistics across all worker SQLite
// databases under <dataDir>/db/ai/*.db. Worker DBs are opened strictly
// read-only and never written to. Missing/corrupt DBs and DBs without the
// ai_call_stats table are skipped silently. GET /api/ai/stats.
func (c *ControlServer) handleAIStats(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}

	dataDir := strings.TrimSpace(os.Getenv(envDataDir))
	if dataDir == "" {
		if wd, err := os.Getwd(); err == nil {
			dataDir = wd
		}
	}

	// Optional ?roomId= filter to a single room.
	var filterRoomId int64
	hasFilter := false
	if raw := strings.TrimSpace(r.URL.Query().Get("roomId")); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid roomId"})
			return
		}
		filterRoomId = id
		hasFilter = true
	}

	resp := aiStatsResponse{Rooms: []aiStatsRoom{}}

	paths, err := filepath.Glob(filepath.Join(dataDir, "db", "ai", "*.db"))
	if err != nil {
		// A bad glob pattern should never happen with a static pattern; treat
		// as "no DBs" rather than failing the request.
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: resp})
		return
	}

	// Accumulate weighted latency so the aggregate average reflects per-call
	// counts rather than a naive mean of per-room averages.
	var latencyWeightedSum int64

	for _, p := range paths {
		roomId, ok := roomIdFromDBPath(p)
		if !ok {
			continue
		}
		if hasFilter && roomId != filterRoomId {
			continue
		}

		room, ok := readRoomStats(p, roomId)
		if !ok {
			continue
		}

		resp.Global.Total += room.Total
		resp.Global.Success += room.Success
		resp.Global.Errors += room.Errors
		resp.Global.Tokens += room.Tokens
		latencyWeightedSum += room.AvgLatencyMs * room.Total
		resp.Rooms = append(resp.Rooms, room)
	}

	if resp.Global.Total > 0 {
		resp.Global.AvgLatencyMs = latencyWeightedSum / resp.Global.Total
	}

	writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: resp})
}

// roomIdFromDBPath extracts the roomId from a worker DB path such as
// ".../db/ai/12345.db" → 12345.
func roomIdFromDBPath(p string) (int64, bool) {
	base := filepath.Base(p)
	name := strings.TrimSuffix(base, filepath.Ext(base))
	id, err := strconv.ParseInt(name, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// readRoomStats opens the worker DB read-only and reads aggregate stats from
// the ai_call_stats table if present. Returns ok=false when the DB cannot be
// opened/queried or the table does not exist (skip silently).
func readRoomStats(path string, roomId int64) (aiStatsRoom, bool) {
	db, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		return aiStatsRoom{}, false
	}
	defer db.Close()

	// Check the stats table exists before querying it.
	var tableName string
	err = db.QueryRow(
		"SELECT name FROM sqlite_master WHERE type='table' AND name='ai_call_stats'",
	).Scan(&tableName)
	if err != nil {
		// sql.ErrNoRows (table missing) or any read error → skip.
		return aiStatsRoom{}, false
	}

	room := aiStatsRoom{RoomId: roomId}
	err = db.QueryRow(
		"SELECT COUNT(*), " +
			"COALESCE(SUM(CASE WHEN success=1 THEN 1 ELSE 0 END), 0), " +
			"COALESCE(SUM(CASE WHEN success=0 THEN 1 ELSE 0 END), 0), " +
			"COALESCE(AVG(latency_ms), 0), " +
			"COALESCE(SUM(total_tokens), 0) " +
			"FROM ai_call_stats",
	).Scan(&room.Total, &room.Success, &room.Errors, &room.AvgLatencyMs, &room.Tokens)
	if err != nil {
		return aiStatsRoom{}, false
	}

	return room, true
}
