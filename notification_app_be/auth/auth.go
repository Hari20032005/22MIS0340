package auth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/22MIS0340/notification_app_be/config"
	middleware "github.com/22MIS0340/notification_app_be/logging_middleware"
)

type tokenResponse struct {
	TokenType   string `json:"token_type"`
	AccessToken string `json:"access_token"`
}

// FetchToken authenticates with the evaluation service and returns a Bearer token.
func FetchToken(cfg *config.Config) (string, error) {
	middleware.Log("backend", "info", "auth", "fetching bearer token from evaluation service")

	payload := map[string]string{
		"rollNo":       cfg.RollNo,
		"email":        cfg.Email,
		"name":         cfg.Name,
		"accessCode":   cfg.AccessCode,
		"mobileNo":     cfg.MobileNo,
		"githubUsername": cfg.GitHubUser,
		"clientID":     cfg.ClientID,
		"clientSecret": cfg.ClientSecret,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		middleware.Log("backend", "error", "auth", fmt.Sprintf("failed to marshal auth payload: %v", err))
		return "", err
	}

	resp, err := http.Post(cfg.BaseURL+"/auth", "application/json", bytes.NewBuffer(body))
	if err != nil {
		middleware.Log("backend", "fatal", "auth", fmt.Sprintf("auth request failed: %v", err))
		return "", err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		middleware.Log("backend", "error", "auth", fmt.Sprintf("failed to read auth response: %v", err))
		return "", err
	}

	var tr tokenResponse
	if err := json.Unmarshal(data, &tr); err != nil {
		middleware.Log("backend", "error", "auth", fmt.Sprintf("failed to unmarshal token response: %v", err))
		return "", err
	}

	middleware.Log("backend", "info", "auth", "bearer token obtained successfully")
	return tr.AccessToken, nil
}
