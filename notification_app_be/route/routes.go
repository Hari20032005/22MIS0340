package route

import (
	"net/http"

	"github.com/22MIS0340/notification_app_be/handler"
	middleware "github.com/22MIS0340/notification_app_be/logging_middleware"
)

// Setup registers all HTTP routes and returns the configured ServeMux.
func Setup(nh *handler.NotificationHandler) *http.ServeMux {
	middleware.Log("backend", "info", "route", "registering application routes")

	mux := http.NewServeMux()

	// Notification routes
	mux.HandleFunc("/notifications", nh.GetNotifications)      // GET  — list/filter/priority
	mux.HandleFunc("/notifications/sync", nh.SyncNotifications) // POST — sync from eval service

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		middleware.Log("backend", "debug", "route", "health check called")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	middleware.Log("backend", "info", "route", "routes registered: /notifications, /notifications/sync, /health")
	return mux
}
