package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

const baseURL = "http://4.224.186.213/evaluation-service"

// BearerToken is set at startup after authentication.
var BearerToken string

// --- Logging Middleware (integrated from first function) ---

// Log ships a structured entry to the evaluation log service.
func Log(stack, level, pkg, message string) {
	if BearerToken == "" {
		fmt.Printf("[LOG] [%s] [%s] [%s] %s\n", stack, level, pkg, message)
		return
	}
	payload := map[string]string{
		"stack": stack, "level": level, "package": pkg, "message": message,
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, baseURL+"/logs", bytes.NewBuffer(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+BearerToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return
	}
	resp.Body.Close()
}

// --- Domain ---

type Depot struct {
	ID            int `json:"ID"`
	MechanicHours int `json:"MechanicHours"`
}

type Vehicle struct {
	TaskID   string `json:"TaskID"`
	Duration int    `json:"Duration"`
	Impact   int    `json:"Impact"`
}

type ScheduleResult struct {
	SelectedTasks []string `json:"selectedTasks"`
	TotalImpact   int      `json:"totalImpact"`
	TotalDuration int      `json:"totalDuration"`
}

// --- Auth ---

func fetchToken() (string, error) {
	Log("backend", "info", "auth", "fetching bearer token")
	payload := map[string]string{
		"rollNo":         "22MIS0340",
		"email":          "hariharan.s2022d@vitstudent.ac.in",
		"name":           "Hariharan S",
		"accessCode":     "SfFuWg",
		"mobileNo":       "7418758902",
		"githubUsername": "Hari20032005",
		"clientID":       "b0218a7e-3596-4e6a-8bd3-5db0fe94428a",
		"clientSecret":   "PvzmqDeDWzYUhSHg",
	}
	body, _ := json.Marshal(payload)
	resp, err := http.Post(baseURL+"/auth", "application/json", bytes.NewBuffer(body))
	if err != nil {
		Log("backend", "fatal", "auth", fmt.Sprintf("auth request failed: %v", err))
		return "", err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	var tr struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(data, &tr); err != nil {
		Log("backend", "fatal", "auth", fmt.Sprintf("failed to parse token: %v", err))
		return "", err
	}
	Log("backend", "info", "auth", "token obtained successfully")
	return tr.AccessToken, nil
}

// --- Service: Fetch from evaluation APIs ---

func fetchDepots() ([]Depot, error) {
	Log("backend", "info", "service", "fetching depots")
	req, _ := http.NewRequest(http.MethodGet, baseURL+"/depots", nil)
	req.Header.Set("Authorization", "Bearer "+BearerToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		Log("backend", "fatal", "service", fmt.Sprintf("depots fetch failed: %v", err))
		return nil, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	var result struct {
		Depots []Depot `json:"depots"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		Log("backend", "error", "service", fmt.Sprintf("failed to parse depots: %v", err))
		return nil, err
	}
	Log("backend", "info", "service", fmt.Sprintf("fetched %d depots", len(result.Depots)))
	return result.Depots, nil
}

func fetchVehicles() ([]Vehicle, error) {
	Log("backend", "info", "service", "fetching vehicles")
	req, _ := http.NewRequest(http.MethodGet, baseURL+"/vehicles", nil)
	req.Header.Set("Authorization", "Bearer "+BearerToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		Log("backend", "fatal", "service", fmt.Sprintf("vehicles fetch failed: %v", err))
		return nil, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	var result struct {
		Vehicles []Vehicle `json:"vehicles"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		Log("backend", "error", "service", fmt.Sprintf("failed to parse vehicles: %v", err))
		return nil, err
	}
	Log("backend", "info", "service", fmt.Sprintf("fetched %d vehicles", len(result.Vehicles)))
	return result.Vehicles, nil
}

// --- Scheduler: 0/1 Knapsack DP ---

// schedule selects tasks that maximise total Impact without exceeding
// total mechanic-hours capacity across all depots (hard cap: 2500).
func schedule(depots []Depot, vehicles []Vehicle) ScheduleResult {
	Log("backend", "info", "service", "running 0/1 knapsack scheduler")

	capacity := 0
	for _, d := range depots {
		capacity += d.MechanicHours
	}
	if capacity > 2500 {
		capacity = 2500
	}
	Log("backend", "debug", "service", fmt.Sprintf("total capacity: %d mechanic-hours", capacity))

	n := len(vehicles)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, capacity+1)
	}
	for i := 1; i <= n; i++ {
		v := vehicles[i-1]
		for w := 0; w <= capacity; w++ {
			dp[i][w] = dp[i-1][w]
			if v.Duration <= w && dp[i-1][w-v.Duration]+v.Impact > dp[i][w] {
				dp[i][w] = dp[i-1][w-v.Duration] + v.Impact
			}
		}
	}

	// Backtrack to identify selected tasks
	selected := []string{}
	totalDuration := 0
	w := capacity
	for i := n; i > 0; i-- {
		if dp[i][w] != dp[i-1][w] {
			v := vehicles[i-1]
			selected = append(selected, v.TaskID)
			totalDuration += v.Duration
			w -= v.Duration
		}
	}

	result := ScheduleResult{
		SelectedTasks: selected,
		TotalImpact:   dp[n][capacity],
		TotalDuration: totalDuration,
	}
	Log("backend", "info", "service", fmt.Sprintf(
		"scheduler complete: %d tasks selected, impact=%d, duration=%d",
		len(selected), result.TotalImpact, result.TotalDuration,
	))
	return result
}

// --- Entry Point ---

func main() {
	// Logging middleware integrated as the very first call.
	Log("backend", "info", "middleware", "vehicle maintenance scheduler starting up")

	token, err := fetchToken()
	if err != nil {
		log.Fatalf("auth failed: %v", err)
	}
	BearerToken = token

	depots, err := fetchDepots()
	if err != nil {
		log.Fatalf("failed to fetch depots: %v", err)
	}

	vehicles, err := fetchVehicles()
	if err != nil {
		log.Fatalf("failed to fetch vehicles: %v", err)
	}

	result := schedule(depots, vehicles)

	out, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println("\n=== Maintenance Schedule Result ===")
	fmt.Println(string(out))
}
