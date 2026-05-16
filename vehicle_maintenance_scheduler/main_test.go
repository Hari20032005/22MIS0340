package main

import "testing"

func TestSchedulerBasic(t *testing.T) {
	depots := []Depot{{ID: 1, MechanicHours: 10}}
	vehicles := []Vehicle{
		{TaskID: "t1", Duration: 3, Impact: 5},
		{TaskID: "t2", Duration: 4, Impact: 6},
		{TaskID: "t3", Duration: 5, Impact: 4},
	}
	result := schedule(depots, vehicles)
	if result.TotalDuration > 10 {
		t.Errorf("duration %d exceeds capacity 10", result.TotalDuration)
	}
	if result.TotalImpact != 11 {
		t.Errorf("expected impact 11 (t1+t2), got %d", result.TotalImpact)
	}
}

func TestSchedulerCapCap2500(t *testing.T) {
	depots := []Depot{
		{ID: 1, MechanicHours: 2000},
		{ID: 2, MechanicHours: 1000},
	}
	vehicles := []Vehicle{
		{TaskID: "v1", Duration: 2500, Impact: 100},
		{TaskID: "v2", Duration: 2501, Impact: 200},
	}
	result := schedule(depots, vehicles)
	if result.TotalDuration > 2500 {
		t.Errorf("duration %d exceeds hard cap 2500", result.TotalDuration)
	}
}

func TestLogDoesNotPanic(t *testing.T) {
	Log("backend", "info", "middleware", "test log entry")
}
