package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/22MIS0340/notification_app_be/auth"
	"github.com/22MIS0340/notification_app_be/config"
	appdb "github.com/22MIS0340/notification_app_be/db"
	"github.com/22MIS0340/notification_app_be/handler"
	middleware "github.com/22MIS0340/notification_app_be/logging_middleware"
	"github.com/22MIS0340/notification_app_be/repository"
	"github.com/22MIS0340/notification_app_be/route"
	"github.com/22MIS0340/notification_app_be/scheduler"
	"github.com/22MIS0340/notification_app_be/service"
)

func main() {
	// Logging middleware integrated as the very first call in the application.
	middleware.Log("backend", "info", "middleware", "campus notification service starting up")

	cfg := config.Load()

	token, err := auth.FetchToken(cfg)
	if err != nil {
		middleware.Log("backend", "fatal", "auth", fmt.Sprintf("failed to obtain bearer token: %v", err))
		log.Fatalf("auth failed: %v", err)
	}
	middleware.BearerToken = token
	middleware.Log("backend", "info", "auth", "authentication successful")

	if err := appdb.Init("notifications.db"); err != nil {
		middleware.Log("backend", "fatal", "db", fmt.Sprintf("database init failed: %v", err))
		log.Fatalf("db init failed: %v", err)
	}
	defer appdb.DB.Close()

	repo := repository.NewNotificationRepo(appdb.DB)
	svc := service.NewNotificationService(repo, cfg.BaseURL, token)
	nh := handler.NewNotificationHandler(svc)

	middleware.Log("backend", "info", "service", "syncing notifications from upstream on startup")
	if _, err := svc.FetchAndStore(); err != nil {
		middleware.Log("backend", "warn", "service", fmt.Sprintf("initial sync failed (non-fatal): %v", err))
	}

	runScheduler(cfg.BaseURL, token)

	mux := route.Setup(nh)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	middleware.Log("backend", "info", "route", fmt.Sprintf("server listening on :%s", port))
	fmt.Printf("Server running on http://localhost:%s\n", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		middleware.Log("backend", "fatal", "route", fmt.Sprintf("server failed to start: %v", err))
		log.Fatalf("server error: %v", err)
	}
}

func runScheduler(baseURL, token string) {
	middleware.Log("backend", "info", "service", "starting vehicle maintenance scheduler")

	depots, err := scheduler.FetchDepots(baseURL, token)
	if err != nil {
		middleware.Log("backend", "error", "service", fmt.Sprintf("failed to fetch depots: %v", err))
		return
	}
	vehicles, err := scheduler.FetchVehicles(baseURL, token)
	if err != nil {
		middleware.Log("backend", "error", "service", fmt.Sprintf("failed to fetch vehicles: %v", err))
		return
	}

	result := scheduler.Schedule(depots, vehicles)
	out, _ := json.MarshalIndent(map[string]interface{}{
		"selectedTasks": result.SelectedTasks,
		"totalImpact":   result.TotalImpact,
		"totalDuration": result.TotalDuration,
	}, "", "  ")
	fmt.Println("=== Vehicle Maintenance Scheduler Result ===")
	fmt.Println(string(out))

	middleware.Log("backend", "info", "service", fmt.Sprintf(
		"scheduler complete: impact=%d duration=%d tasks=%d",
		result.TotalImpact, result.TotalDuration, len(result.SelectedTasks),
	))
}
