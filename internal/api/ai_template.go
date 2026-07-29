package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"bili_danmaku/internal/aitemplate"
)

// handleAITemplates serves /api/ai/templates (GET/POST).
func (c *ControlServer) handleAITemplates(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if c == nil || c.aiTemplateStore == nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "ai template store not initialized"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		items, err := c.aiTemplateStore.List()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("list templates: %v", err)})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: items})
		return
	case http.MethodPost:
		var t aitemplate.AITemplate
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid json"})
			return
		}
		t.ID = 0
		id, err := c.aiTemplateStore.Create(&t)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		created, err := c.aiTemplateStore.GetByID(id)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("get template: %v", err)})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: created})
		return
	default:
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}
}

// handleAITemplate serves /api/ai/templates/{id} (GET/PUT/DELETE).
func (c *ControlServer) handleAITemplate(w http.ResponseWriter, r *http.Request) {
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, apiResponse{Code: false, Msg: "unauthorized"})
		return
	}
	if c == nil || c.aiTemplateStore == nil {
		writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: "ai template store not initialized"})
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/ai/templates/")
	path = strings.Trim(path, "/")
	if path == "" || strings.Contains(path, "/") {
		writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "template not found"})
		return
	}
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid template id"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		t, err := c.aiTemplateStore.GetByID(id)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("get template: %v", err)})
			return
		}
		if t == nil {
			writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "template not found"})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: t})
		return
	case http.MethodPut:
		var t aitemplate.AITemplate
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: "invalid json"})
			return
		}
		t.ID = id
		if err := c.aiTemplateStore.Update(&t); err != nil {
			if errorsIsNoRows(err) {
				writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "template not found"})
				return
			}
			writeJSON(w, http.StatusBadRequest, apiResponse{Code: false, Msg: err.Error()})
			return
		}
		c.manager.MarkAITemplatePendingRestart(id)
		updated, err := c.aiTemplateStore.GetByID(id)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("get template: %v", err)})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true, Data: updated})
		return
	case http.MethodDelete:
		// Refuse delete while any instance references this template.
		var refs []int
		for _, inst := range c.manager.ListAll() {
			if inst.AiTemplateId == id {
				refs = append(refs, inst.RoomId)
			}
		}
		if len(refs) > 0 {
			writeJSON(w, http.StatusConflict, apiResponse{
				Code: false,
				Msg:  "template is referenced by instances",
				Data: map[string]interface{}{"roomIds": refs},
			})
			return
		}
		if err := c.aiTemplateStore.Delete(id); err != nil {
			if errorsIsNoRows(err) {
				writeJSON(w, http.StatusNotFound, apiResponse{Code: false, Msg: "template not found"})
				return
			}
			writeJSON(w, http.StatusInternalServerError, apiResponse{Code: false, Msg: fmt.Sprintf("delete template: %v", err)})
			return
		}
		writeJSON(w, http.StatusOK, apiResponse{Code: true})
		return
	default:
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{Code: false, Msg: "method not allowed"})
		return
	}
}
