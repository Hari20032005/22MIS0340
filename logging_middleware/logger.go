package logging_middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

const logEndpoint = "http://4.224.186.213/evaluation-service/logs"

// BearerToken must be set after authentication before calling Log.
var BearerToken string

// Log ships a structured log entry to the evaluation log service.
//
// stack:   "backend" | "frontend"
// level:   "debug" | "info" | "warn" | "error" | "fatal"
// pkg:     allowed package name (backend/frontend/shared — see constraints)
// message: descriptive context about what is happening at this point
func Log(stack, level, pkg, message string) {
	if BearerToken == "" {
		fmt.Printf("[LOG] [%s] [%s] [%s] %s\n", stack, level, pkg, message)
		return
	}

	payload := map[string]string{
		"stack":   stack,
		"level":   level,
		"package": pkg,
		"message": message,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		fmt.Printf("[LOG-ERROR] marshal failed: %v\n", err)
		return
	}

	req, err := http.NewRequest(http.MethodPost, logEndpoint, bytes.NewBuffer(body))
	if err != nil {
		fmt.Printf("[LOG-ERROR] request creation failed: %v\n", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+BearerToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Printf("[LOG-ERROR] request failed: %v\n", err)
		return
	}
	defer resp.Body.Close()
}
