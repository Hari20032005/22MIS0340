# Campus Notification System — Design Document

## Overview

A microservice that delivers real-time campus notifications (Placements, Events, Results) to students, backed by a persistent store with deduplication and a priority inbox.

---

## Notification JSON Schema

```json
{
  "ID":        "string  — UUID, primary key",
  "Type":      "string  — Placement | Event | Result",
  "Message":   "string  — human-readable notification body",
  "Timestamp": "string  — datetime, e.g. 2026-04-22 17:51:18"
}
```

---

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/notifications` | List all stored notifications (newest first) |
| GET | `/notifications?type=Placement` | Filter by type: Placement, Event, or Result |
| GET | `/notifications?priority=true&limit=10` | Priority inbox — top 10 / 20 / 50 |
| POST | `/notifications/sync` | Pull latest from upstream and persist |
| GET | `/health` | Health check |

---

## Database Schema (SQLite, raw SQL — no ORM)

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

---

## Stage Implementations

### Stage 1 — Schema + Endpoint Design
Defined the Notification schema and all API routes above.

### Stage 2 — Persist to Database
On startup, the service calls the upstream notifications API and upserts all records into SQLite using `INSERT OR IGNORE` (idempotent).

### Stage 3 — N+1 Bug Fix (Notification Blast)
**Problem**: A naive loop sent one DB query per student per notification. With 50,000 students, this generates millions of queries and sends duplicate notifications.

**Fix**:
- Single `SELECT` loads all already-sent `(student_id, notification_id)` pairs into memory
- In-memory set lookup determines which notifications each student hasn't yet received
- `INSERT OR IGNORE` into `student_notifications` marks delivery (dedup guard)

### Stage 4 — `sendNotification` Bug Fix
The original `sendNotification` queried per-student inside the notification loop (nested N+1). Replaced with the bulk approach above — one read query, then batch writes.

### Stage 5 — Priority Filtering
`GET /notifications?priority=true&limit=10|20|50` returns the N most recent notifications. Limit is validated to 10, 20, or 50; defaults to 10 for any other value.

### Stage 6 — Priority Inbox API
Full priority inbox endpoint returns top-N unread notifications sorted by `timestamp DESC`.

---

## Architecture

```
notification_app_be/
├── main.go                  ← entry point, Log() called first
├── logging_middleware/      ← reusable Log(stack, level, pkg, msg)
├── auth/                    ← token fetch
├── config/                  ← credentials and base URL
├── db/                      ← SQLite init, raw SQL only
├── domain/                  ← Notification struct
├── repository/              ← data access layer
├── service/                 ← business logic
├── handler/                 ← HTTP handlers
└── route/                   ← router setup
```
