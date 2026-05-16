package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	middleware "github.com/22MIS0340/notification_app_be/logging_middleware"
	"github.com/22MIS0340/notification_app_be/service"
)

type NotificationHandler struct {
	svc *service.NotificationService
}

func NewNotificationHandler(svc *service.NotificationService) *NotificationHandler {
	middleware.Log("backend", "info", "handler", "initialising notification handler")
	return &NotificationHandler{svc: svc}
}

// GET /notifications
// Optional query params:
//   - ?type=Placement|Event|Result  — filter by type
//   - ?priority=true&limit=10|20|50 — priority inbox
func (h *NotificationHandler) GetNotifications(w http.ResponseWriter, r *http.Request) {
	middleware.Log("backend", "info", "handler", fmt.Sprintf("GET /notifications — query: %s", r.URL.RawQuery))

	w.Header().Set("Content-Type", "application/json")

	priorityParam := r.URL.Query().Get("priority")
	limitParam := r.URL.Query().Get("limit")
	typeParam := r.URL.Query().Get("type")

	if priorityParam == "true" {
		limit := 10
		if limitParam != "" {
			if l, err := strconv.Atoi(limitParam); err == nil {
				limit = l
			}
		}
		middleware.Log("backend", "info", "handler", fmt.Sprintf("priority inbox requested with limit=%d", limit))
		notifications, err := h.svc.GetTopN(limit)
		if err != nil {
			middleware.Log("backend", "error", "handler", fmt.Sprintf("GetTopN failed: %v", err))
			http.Error(w, `{"error":"failed to fetch priority notifications"}`, http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"notifications": notifications, "limit": limit})
		return
	}

	if typeParam != "" {
		middleware.Log("backend", "debug", "handler", fmt.Sprintf("filtering notifications by type=%s", typeParam))
		notifications, err := h.svc.GetByType(typeParam)
		if err != nil {
			middleware.Log("backend", "error", "handler", fmt.Sprintf("GetByType failed: %v", err))
			http.Error(w, `{"error":"failed to fetch notifications"}`, http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(map[string]interface{}{"notifications": notifications})
		return
	}

	notifications, err := h.svc.GetAll()
	if err != nil {
		middleware.Log("backend", "error", "handler", fmt.Sprintf("GetAll failed: %v", err))
		http.Error(w, `{"error":"failed to fetch notifications"}`, http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"notifications": notifications})
}

// POST /notifications/sync  — fetch from evaluation service and persist
func (h *NotificationHandler) SyncNotifications(w http.ResponseWriter, r *http.Request) {
	middleware.Log("backend", "info", "handler", "POST /notifications/sync triggered")
	w.Header().Set("Content-Type", "application/json")

	notifications, err := h.svc.FetchAndStore()
	if err != nil {
		middleware.Log("backend", "error", "handler", fmt.Sprintf("FetchAndStore failed: %v", err))
		http.Error(w, `{"error":"sync failed"}`, http.StatusInternalServerError)
		return
	}

	middleware.Log("backend", "info", "handler", fmt.Sprintf("sync complete, %d notifications stored", len(notifications)))
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "sync complete",
		"count":   len(notifications),
	})
}
