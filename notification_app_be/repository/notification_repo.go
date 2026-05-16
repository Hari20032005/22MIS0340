package repository

import (
	"database/sql"
	"fmt"

	"github.com/22MIS0340/notification_app_be/domain"
	middleware "github.com/22MIS0340/notification_app_be/logging_middleware"
)

type NotificationRepo struct {
	db *sql.DB
}

func NewNotificationRepo(db *sql.DB) *NotificationRepo {
	middleware.Log("backend", "debug", "repository", "initialising notification repository")
	return &NotificationRepo{db: db}
}

// Upsert inserts or ignores a notification (idempotent).
func (r *NotificationRepo) Upsert(n domain.Notification) error {
	middleware.Log("backend", "debug", "repository", fmt.Sprintf("upserting notification id=%s", n.ID))
	_, err := r.db.Exec(
		`INSERT OR IGNORE INTO notifications (id, type, message, timestamp) VALUES (?, ?, ?, ?)`,
		n.ID, n.Type, n.Message, n.Timestamp,
	)
	if err != nil {
		middleware.Log("backend", "error", "repository", fmt.Sprintf("upsert failed for id=%s: %v", n.ID, err))
	}
	return err
}

// GetAll returns all stored notifications ordered by timestamp descending.
func (r *NotificationRepo) GetAll() ([]domain.Notification, error) {
	middleware.Log("backend", "debug", "repository", "querying all notifications")
	rows, err := r.db.Query(`SELECT id, type, message, timestamp FROM notifications ORDER BY timestamp DESC`)
	if err != nil {
		middleware.Log("backend", "error", "repository", fmt.Sprintf("GetAll query failed: %v", err))
		return nil, err
	}
	defer rows.Close()
	return scanNotifications(rows)
}

// GetTopN returns the top N notifications by timestamp (most recent first).
func (r *NotificationRepo) GetTopN(limit int) ([]domain.Notification, error) {
	middleware.Log("backend", "debug", "repository", fmt.Sprintf("querying top %d notifications", limit))
	rows, err := r.db.Query(
		`SELECT id, type, message, timestamp FROM notifications ORDER BY timestamp DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		middleware.Log("backend", "error", "repository", fmt.Sprintf("GetTopN query failed: %v", err))
		return nil, err
	}
	defer rows.Close()
	return scanNotifications(rows)
}

// GetByType returns notifications filtered by type.
func (r *NotificationRepo) GetByType(notifType string) ([]domain.Notification, error) {
	middleware.Log("backend", "debug", "repository", fmt.Sprintf("querying notifications by type=%s", notifType))
	rows, err := r.db.Query(
		`SELECT id, type, message, timestamp FROM notifications WHERE type = ? ORDER BY timestamp DESC`,
		notifType,
	)
	if err != nil {
		middleware.Log("backend", "error", "repository", fmt.Sprintf("GetByType query failed: %v", err))
		return nil, err
	}
	defer rows.Close()
	return scanNotifications(rows)
}

// HasStudentReceived checks if a student already received a specific notification.
func (r *NotificationRepo) HasStudentReceived(studentID, notificationID string) (bool, error) {
	var count int
	err := r.db.QueryRow(
		`SELECT COUNT(*) FROM student_notifications WHERE student_id = ? AND notification_id = ?`,
		studentID, notificationID,
	).Scan(&count)
	if err != nil {
		middleware.Log("backend", "error", "repository", fmt.Sprintf("HasStudentReceived query failed: %v", err))
		return false, err
	}
	return count > 0, nil
}

// MarkSent records that a student received a notification (prevents N+1 re-sends).
func (r *NotificationRepo) MarkSent(studentID, notificationID string) error {
	_, err := r.db.Exec(
		`INSERT OR IGNORE INTO student_notifications (student_id, notification_id) VALUES (?, ?)`,
		studentID, notificationID,
	)
	if err != nil {
		middleware.Log("backend", "error", "repository", fmt.Sprintf("MarkSent failed: %v", err))
	}
	return err
}

// GetUnsentForStudents returns notification IDs not yet sent to any of the given students.
// Uses a single bulk query to avoid the N+1 problem.
func (r *NotificationRepo) GetUnsentNotificationIDs(studentIDs []string) (map[string][]string, error) {
	middleware.Log("backend", "debug", "repository", "bulk querying unsent notifications to avoid N+1")

	result := make(map[string][]string)

	rows, err := r.db.Query(`SELECT student_id, notification_id FROM student_notifications`)
	if err != nil {
		middleware.Log("backend", "error", "repository", fmt.Sprintf("GetUnsentNotificationIDs failed: %v", err))
		return nil, err
	}
	defer rows.Close()

	sent := make(map[string]map[string]bool)
	for rows.Next() {
		var sid, nid string
		if err := rows.Scan(&sid, &nid); err != nil {
			continue
		}
		if sent[sid] == nil {
			sent[sid] = make(map[string]bool)
		}
		sent[sid][nid] = true
	}

	allNotifs, err := r.GetAll()
	if err != nil {
		return nil, err
	}

	for _, sid := range studentIDs {
		for _, n := range allNotifs {
			if !sent[sid][n.ID] {
				result[sid] = append(result[sid], n.ID)
			}
		}
	}
	return result, nil
}

func scanNotifications(rows *sql.Rows) ([]domain.Notification, error) {
	var notifications []domain.Notification
	for rows.Next() {
		var n domain.Notification
		if err := rows.Scan(&n.ID, &n.Type, &n.Message, &n.Timestamp); err != nil {
			middleware.Log("backend", "error", "repository", fmt.Sprintf("scan error: %v", err))
			return nil, err
		}
		notifications = append(notifications, n)
	}
	return notifications, rows.Err()
}
