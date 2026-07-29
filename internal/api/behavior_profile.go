package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"bili_danmaku/internal/behaviorprofile"
)

// handleBehaviorProfiles serves /api/behavior/profiles (GET/POST).
func (c *ControlServer) handleBehaviorProfiles(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if c == nil || c.behaviorProfileStore == nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "behavior profile store not initialized"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		items, err := c.behaviorProfileStore.List()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("list behavior profiles: %v", err)})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: items})
		return
	case http.MethodPost:
		var p behaviorprofile.BehaviorProfile
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid json"})
			return
		}
		if err := behaviorprofile.ValidateForRuntime(&p); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		p.ID = 0
		if err := c.behaviorProfileStore.Create(&p); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		created, err := c.behaviorProfileStore.GetByID(p.ID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("get behavior profile: %v", err)})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: created})
		return
	default:
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}
}

// handleBehaviorProfile serves /api/behavior/profiles/{id} (GET/PUT/DELETE).
func (c *ControlServer) handleBehaviorProfile(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if c == nil || c.behaviorProfileStore == nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "behavior profile store not initialized"})
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/behavior/profiles/")
	path = strings.Trim(path, "/")
	if path == "" || strings.Contains(path, "/") {
		writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "behavior profile not found"})
		return
	}
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid behavior profile id"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		p, err := c.behaviorProfileStore.GetByID(id)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("get behavior profile: %v", err)})
			return
		}
		if p == nil {
			writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "behavior profile not found"})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: p})
		return
	case http.MethodPut:
		var p behaviorprofile.BehaviorProfile
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid json"})
			return
		}
		p.ID = id
		if err := behaviorprofile.ValidateForRuntime(&p); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		if err := c.behaviorProfileStore.Update(&p); err != nil {
			if errorsIsNoRows(err) {
				writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "behavior profile not found"})
				return
			}
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		c.manager.MarkBehaviorProfilePendingRestart(id)
		updated, err := c.behaviorProfileStore.GetByID(id)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("get behavior profile: %v", err)})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: updated})
		return
	case http.MethodDelete:
		// Refuse delete while any instance references this profile.
		var refs []int
		for _, inst := range c.manager.ListAll() {
			if inst.BehaviorProfileId == id {
				refs = append(refs, inst.RoomId)
			}
		}
		if len(refs) > 0 {
			writeJSON(w, http.StatusConflict, apiResponse{
				Code: false,
				Msg:  "profile is referenced by instance(s)",
				Data: map[string]interface{}{"roomIds": refs},
			})
			return
		}
		if err := c.behaviorProfileStore.Delete(id); err != nil {
			if errorsIsNoRows(err) {
				writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "behavior profile not found"})
				return
			}
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("delete behavior profile: %v", err)})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true})
		return
	default:
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}
}
