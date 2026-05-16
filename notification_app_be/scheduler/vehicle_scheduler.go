package scheduler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/22MIS0340/notification_app_be/domain"
	middleware "github.com/22MIS0340/notification_app_be/logging_middleware"
)

type ScheduleResult struct {
	SelectedTasks []string
	TotalImpact   int
	TotalDuration int
}

// FetchDepots retrieves depot data from the evaluation service.
func FetchDepots(baseURL, token string) ([]domain.Depot, error) {
	middleware.Log("backend", "info", "service", "fetching depots from evaluation service")

	req, err := http.NewRequest(http.MethodGet, baseURL+"/depots", nil)
	if err != nil {
		middleware.Log("backend", "error", "service", fmt.Sprintf("failed to create depots request: %v", err))
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		middleware.Log("backend", "fatal", "service", fmt.Sprintf("depots API call failed: %v", err))
		return nil, err
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	var result struct {
		Depots []domain.Depot `json:"depots"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		middleware.Log("backend", "error", "service", fmt.Sprintf("failed to unmarshal depots: %v", err))
		return nil, err
	}
	middleware.Log("backend", "info", "service", fmt.Sprintf("fetched %d depots", len(result.Depots)))
	return result.Depots, nil
}

// FetchVehicles retrieves vehicle/task data from the evaluation service.
func FetchVehicles(baseURL, token string) ([]domain.Vehicle, error) {
	middleware.Log("backend", "info", "service", "fetching vehicles from evaluation service")

	req, err := http.NewRequest(http.MethodGet, baseURL+"/vehicles", nil)
	if err != nil {
		middleware.Log("backend", "error", "service", fmt.Sprintf("failed to create vehicles request: %v", err))
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		middleware.Log("backend", "fatal", "service", fmt.Sprintf("vehicles API call failed: %v", err))
		return nil, err
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	var result struct {
		Vehicles []domain.Vehicle `json:"vehicles"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		middleware.Log("backend", "error", "service", fmt.Sprintf("failed to unmarshal vehicles: %v", err))
		return nil, err
	}
	middleware.Log("backend", "info", "service", fmt.Sprintf("fetched %d vehicles", len(result.Vehicles)))
	return result.Vehicles, nil
}

// Schedule solves the 0/1 knapsack problem to maximise total Impact
// within the total mechanic-hour capacity across all depots (capped at 2500).
func Schedule(depots []domain.Depot, vehicles []domain.Vehicle) ScheduleResult {
	middleware.Log("backend", "info", "service", "running vehicle maintenance scheduler (0/1 knapsack)")

	totalCapacity := 0
	for _, d := range depots {
		totalCapacity += d.MechanicHours
	}
	if totalCapacity > 2500 {
		totalCapacity = 2500
	}
	middleware.Log("backend", "debug", "service", fmt.Sprintf("total mechanic-hours capacity: %d", totalCapacity))

	n := len(vehicles)
	// dp[i][w] = max impact using first i tasks with capacity w
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, totalCapacity+1)
	}

	for i := 1; i <= n; i++ {
		v := vehicles[i-1]
		for w := 0; w <= totalCapacity; w++ {
			dp[i][w] = dp[i-1][w]
			if v.Duration <= w && dp[i-1][w-v.Duration]+v.Impact > dp[i][w] {
				dp[i][w] = dp[i-1][w-v.Duration] + v.Impact
			}
		}
	}

	// Backtrack to find selected tasks
	selected := []string{}
	w := totalCapacity
	totalDuration := 0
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
		TotalImpact:   dp[n][totalCapacity],
		TotalDuration: totalDuration,
	}

	middleware.Log("backend", "info", "service", fmt.Sprintf(
		"scheduler complete: selected %d tasks, total impact=%d, total duration=%d",
		len(selected), result.TotalImpact, result.TotalDuration,
	))
	return result
}
