# Campus Notification System — Design Document

## Overview

A backend microservice that delivers real-time campus notifications (Placements, Events, Results) to students, backed by a persistent SQLite store with deduplication, bulk query optimisation, and a priority inbox.

---

## Stage 1

### All API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/notifications` | List all stored notifications, newest first |
| GET | `/notifications?type=Placement` | Filter by type: `Placement`, `Event`, `Result` |
| GET | `/notifications?priority=true&limit=10` | Priority inbox — top 10 / 20 / 50 unread |
| POST | `/notifications/sync` | Pull latest from upstream evaluation API and persist |
| GET | `/health` | Health check |

### Notification JSON Schema

```json
{
  "ID":        "string  — UUID, primary key",
  "Type":      "string  — Placement | Event | Result",
  "Message":   "string  — human-readable notification body",
  "Timestamp": "string  — datetime, e.g. 2026-04-22 17:51:18"
}
```

**Type values**: `Placement` (company hiring notices), `Event` (campus events like tech-fest, induction, cult-fest), `Result` (academic results like mid-sem, external, project-review).

---

## Stage 2

### Database Schema (SQLite, raw SQL — no ORM)

```sql
CREATE TABLE IF NOT EXISTS notifications (
    id        TEXT PRIMARY KEY,
    type      TEXT NOT NULL,
    message   TEXT NOT NULL,
    timestamp TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS student_notifications (
    student_id      TEXT NOT NULL,
    notification_id TEXT NOT NULL,
    sent_at         DATETIME DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (student_id, notification_id)
);
```

### Fetching and Storing Notifications

On startup, the service calls the upstream evaluation API and upserts all records:

```go
// Fetch from upstream
GET http://4.224.186.213/evaluation-service/notifications
Authorization: Bearer <token>

// Persist with raw SQL — INSERT OR IGNORE is idempotent
INSERT OR IGNORE INTO notifications (id, type, message, timestamp)
VALUES (?, ?, ?, ?)
```

### Querying All Notifications

```sql
SELECT id, type, message, timestamp
FROM notifications
ORDER BY timestamp DESC
```

---

## Stage 3

### Bug: Wrong Column Name in Query

**Buggy query reported:**

```sql
SELECT * FROM notifications WHERE notificationStatus = 'Placement'
```

**Problem**: The column is named `type`, not `notificationStatus`. This query will fail at runtime with a "no such column" error, returning no results or crashing the handler.

**Fix applied:**

```sql
SELECT id, type, message, timestamp
FROM notifications
WHERE type = ?
ORDER BY timestamp DESC
```

The column is consistently named `type` throughout the schema and all queries. Parameterised queries (`?` placeholder) are used to prevent SQL injection.

---

## Stage 4

### Bug: `sendNotification` Blasts All 50,000 Students

**Buggy implementation (pseudocode):**

```go
func sendNotification(notifications []Notification) {
    for _, student := range getAllStudents() {           // 50,000 students
        for _, n := range notifications {
            send(student.ID, n)                          // sends every time, no dedup
        }
    }
}
```

**Problems:**
1. Every notification is sent to every student on every invocation — 50K × N messages each call
2. No deduplication — students receive the same notification repeatedly
3. A DB query is issued per-student inside the loop (N+1 pattern)

**Fix applied — bulk query + deduplication:**

```go
// 1. Single bulk SELECT loads all already-sent pairs into memory
sent := map[string]map[string]bool{}
rows, _ := db.Query(`SELECT student_id, notification_id FROM student_notifications`)
for rows.Next() {
    var sid, nid string
    rows.Scan(&sid, &nid)
    sent[sid][nid] = true
}

// 2. In-memory set lookup — no additional DB queries
for _, student := range students {
    for _, n := range notifications {
        if !sent[student.ID][n.ID] {
            deliver(student.ID, n)
            // 3. Mark sent — prevents future re-delivery
            db.Exec(`INSERT OR IGNORE INTO student_notifications
                     (student_id, notification_id) VALUES (?, ?)`,
                     student.ID, n.ID)
        }
    }
}
```

**Result**: One read query regardless of student count. Each notification is delivered to each student exactly once.

---

## Stage 5

### Priority Notifications — Top 10 / 20 / 50

Students can request the most recent N unread notifications via query parameter.

**Endpoint:**

```
GET /notifications?priority=true&limit=10
GET /notifications?priority=true&limit=20
GET /notifications?priority=true&limit=50
```

**SQL:**

```sql
SELECT id, type, message, timestamp
FROM notifications
ORDER BY timestamp DESC
LIMIT ?
```

**Validation**: `limit` is validated to only accept `10`, `20`, or `50`. Any other value defaults to `10`.

**Response:**

```json
{
  "notifications": [
    {
      "ID": "uuid",
      "Type": "Placement",
      "Message": "CSX Corporation hiring",
      "Timestamp": "2026-05-16 05:21:55"
    }
  ],
  "limit": 10
}
```

---

## Stage 6

### Priority Inbox API

Full priority inbox endpoint returning top-N notifications sorted by recency.

**Endpoint:**

```
GET /notifications?priority=true&limit=<10|20|50>
```

**Handler logic:**

```go
func (h *NotificationHandler) GetNotifications(w http.ResponseWriter, r *http.Request) {
    if r.URL.Query().Get("priority") == "true" {
        limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
        notifications, _ := h.svc.GetTopN(limit)
        json.NewEncoder(w).Encode(map[string]interface{}{
            "notifications": notifications,
            "limit":         limit,
        })
        return
    }
    // ... other filters
}
```

**Architecture:**

```
notification_app_be/
├── main.go                    ← entry point, Log() called first
├── logging_middleware/        ← reusable Log(stack, level, pkg, msg)
├── auth/                      ← token fetch
├── config/                    ← credentials and base URL
├── db/                        ← SQLite init, raw SQL only
├── domain/                    ← Notification, Depot, Vehicle structs
├── repository/                ← data access, raw SQL queries
├── service/                   ← business logic
├── handler/                   ← HTTP handlers
├── route/                     ← router setup
└── scheduler/                 ← vehicle maintenance knapsack
```

---

## Vehicle Maintenance Scheduler

Uses **0/1 Knapsack dynamic programming** to select maintenance tasks that maximise total Impact score without exceeding total mechanic-hours capacity across all depots (hard cap: 2500 hours/day).

**Algorithm:**

```go
// dp[i][w] = max impact using first i tasks with capacity w
for i := 1; i <= n; i++ {
    for w := 0; w <= capacity; w++ {
        dp[i][w] = dp[i-1][w]
        if v.Duration <= w && dp[i-1][w-v.Duration]+v.Impact > dp[i][w] {
            dp[i][w] = dp[i-1][w-v.Duration] + v.Impact
        }
    }
}
```

**Time complexity**: O(n × capacity) — handles thousands of tasks efficiently without external algorithm libraries.
