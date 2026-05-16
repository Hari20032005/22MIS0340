# Campus Hiring Evaluation — Backend Track

## Repository Structure

```
├── logging_middleware/              # Reusable Log(stack, level, pkg, msg) package
├── vehicle_maintenance_scheduler/  # 0/1 Knapsack maintenance scheduler (Go)
├── notification_app_be/            # Campus notification microservice (Go)
├── notification_system_design.md   # API design + JSON schema (Stage 1–6)
├── outputs/                        # API output screenshots
└── .gitignore
```

---

## Logging Middleware

A reusable `Log(stack, level, package, message)` function integrated as the **first call** in every layer. Ships structured logs to the evaluation service via authenticated POST requests.

```go
Log("backend", "info", "handler", "GET /notifications called")
Log("backend", "error", "db", "query execution failed")
Log("backend", "fatal", "auth", "token fetch failed")
```

---

## Running

```bash
# Campus Notification Microservice
cd notification_app_be
go run main.go
# Starts on http://localhost:8080

# Vehicle Maintenance Scheduler
cd vehicle_maintenance_scheduler
go run main.go

# Tests
cd notification_app_be && go test ./... -v
cd vehicle_maintenance_scheduler && go test ./... -v
```

---

## API Output Screenshots

### GET /health
![GET /health — 200 OK, 108ms](outputs/health.png)

---

### GET /notifications
![GET /notifications — 200 OK, 375ms, 20 results](outputs/notifications_all.png)

---

### GET /notifications?type=Placement
![GET /notifications?type=Placement — 200 OK, 487ms](outputs/notifications_type_placement.png)

---

### GET /notifications?priority=true&limit=10
![GET /notifications?priority=true&limit=10 — 200 OK, 519ms](outputs/notifications_priority_limit10.png)

---

### POST /notifications/sync
![POST /notifications/sync — 200 OK, sync complete, count=20](outputs/notifications_sync.png)

---

### Vehicle Maintenance Scheduler — Terminal Output
![Vehicle Scheduler — totalImpact=169, totalDuration=156](outputs/vehicle_scheduler_result.png)
