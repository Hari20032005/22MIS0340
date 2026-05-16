# Campus Hiring Evaluation — Backend Track

## Repository Structure

```
├── logging_middleware/              # Reusable Log(stack, level, pkg, msg) package
├── vehicle_maintenance_scheduler/  # 0/1 Knapsack maintenance scheduler (Go)
├── notification_app_be/            # Campus notification microservice (Go)
├── notification_system_design.md   # API design + JSON schema document
└── .gitignore
```

---

## Logging Middleware

A reusable `Log(stack, level, package, message)` function integrated as the **first call** in every layer of the application. Ships structured logs to the evaluation service via authenticated POST requests.

```go
Log("backend", "info", "handler", "GET /notifications called")
Log("backend", "error", "db", "query execution failed")
Log("backend", "fatal", "auth", "token fetch failed")
```

---

## Vehicle Maintenance Scheduler

Solves the daily maintenance scheduling problem using **0/1 Knapsack dynamic programming**. Maximises total impact score across tasks without exceeding the total mechanic-hours capacity (hard cap: 2500 hours/day).

```bash
cd vehicle_maintenance_scheduler
go run main.go
```

---

## Campus Notification Microservice (`notification_app_be`)

Backend service for delivering campus notifications (Placements, Events, Results) with SQLite persistence, deduplication, and a priority inbox.

### Running

```bash
cd notification_app_be
go run main.go
# Starts on http://localhost:8080
```

### API Reference

| Method | Path | Description |
|--------|------|-------------|
| GET | `/notifications` | All notifications |
| GET | `/notifications?type=Placement` | Filter by type |
| GET | `/notifications?priority=true&limit=10` | Priority inbox (10/20/50) |
| POST | `/notifications/sync` | Sync from upstream |
| GET | `/health` | Health check |

### Testing

```bash
cd notification_app_be && go test ./... -v
cd vehicle_maintenance_scheduler && go test ./... -v
```
