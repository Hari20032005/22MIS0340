package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/22MIS0340/notification_app_be/domain"
	middleware "github.com/22MIS0340/notification_app_be/logging_middleware"
	"github.com/22MIS0340/notification_app_be/repository"
)

type NotificationService struct {
	repo    *repository.NotificationRepo
	baseURL string
	token   string
}

func NewNotificationService(repo *repository.NotificationRepo, baseURL, token string) *NotificationService {
	middleware.Log("backend", "info", "service", "initialising notification service")
	return &NotificationService{repo: repo, baseURL: baseURL, token: token}
}

// FetchAndStore pulls notifications from the evaluation API and persists them.
func (s *NotificationService) FetchAndStore() ([]domain.Notification, error) {
	middleware.Log("backend", "info", "service", "fetching notifications from evaluation service")

	req, err := http.NewRequest(http.MethodGet, s.baseURL+"/notifications", nil)
	if err != nil {
		middleware.Log("backend", "error", "service", fmt.Sprintf("failed to create request: %v", err))
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		middleware.Log("backend", "fatal", "service", fmt.Sprintf("notifications API call failed: %v", err))
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		middleware.Log("backend", "error", "service", fmt.Sprintf("failed to read response body: %v", err))
		return nil, err
	}

	var result struct {
		Notifications []domain.Notification `json:"notifications"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		middleware.Log("backend", "error", "service", fmt.Sprintf("failed to unmarshal notifications: %v", err))
		return nil, err
	}

	for _, n := range result.Notifications {
		if err := s.repo.Upsert(n); err != nil {
			middleware.Log("backend", "warn", "service", fmt.Sprintf("upsert failed for notification %s: %v", n.ID, err))
		}
	}

	middleware.Log("backend", "info", "service", fmt.Sprintf("stored %d notifications", len(result.Notifications)))
	return result.Notifications, nil
}

// GetAll returns all notifications from the local DB.
func (s *NotificationService) GetAll() ([]domain.Notification, error) {
	middleware.Log("backend", "debug", "service", "getting all notifications from db")
	return s.repo.GetAll()
}

// GetTopN returns the top N most recent notifications (priority inbox).
// Supports limit values: 10, 20, 50.
func (s *NotificationService) GetTopN(limit int) ([]domain.Notification, error) {
	middleware.Log("backend", "info", "service", fmt.Sprintf("getting top %d priority notifications", limit))
	if limit != 10 && limit != 20 && limit != 50 {
		middleware.Log("backend", "warn", "service", fmt.Sprintf("invalid limit %d, defaulting to 10", limit))
		limit = 10
	}
	return s.repo.GetTopN(limit)
}

// GetByType returns notifications of a specific type.
func (s *NotificationService) GetByType(notifType string) ([]domain.Notification, error) {
	middleware.Log("backend", "debug", "service", fmt.Sprintf("getting notifications by type=%s", notifType))
	return s.repo.GetByType(notifType)
}

// SendNotificationsToStudents sends notifications to only students who haven't received them.
// Fixes the N+1 blast bug: uses a single bulk query instead of per-student queries.
func (s *NotificationService) SendNotificationsToStudents(studentIDs []string) error {
	middleware.Log("backend", "info", "service", fmt.Sprintf("sending notifications to %d students (batch mode)", len(studentIDs)))

	unsentMap, err := s.repo.GetUnsentNotificationIDs(studentIDs)
	if err != nil {
		middleware.Log("backend", "error", "service", fmt.Sprintf("failed to get unsent notifications: %v", err))
		return err
	}

	totalSent := 0
	for studentID, notifIDs := range unsentMap {
		for _, nid := range notifIDs {
			if err := s.repo.MarkSent(studentID, nid); err != nil {
				middleware.Log("backend", "warn", "service", fmt.Sprintf("failed to mark sent for student=%s notif=%s", studentID, nid))
				continue
			}
			totalSent++
		}
	}

	middleware.Log("backend", "info", "service", fmt.Sprintf("dispatched %d new notification deliveries", totalSent))
	return nil
}
