package domain

// Notification represents a campus notification from the evaluation service.
// JSON Schema:
//
//	{
//	  "ID":        string  (UUID, primary key),
//	  "Type":      string  ("Placement" | "Event" | "Result"),
//	  "Message":   string  (human-readable notification text),
//	  "Timestamp": string  (datetime string, e.g. "2026-04-22 17:51:18")
//	}
type Notification struct {
	ID        string `json:"ID" db:"id"`
	Type      string `json:"Type" db:"type"`
	Message   string `json:"Message" db:"message"`
	Timestamp string `json:"Timestamp" db:"timestamp"`
}

// Depot represents a maintenance depot with available mechanic-hours.
type Depot struct {
	ID           int `json:"ID"`
	MechanicHours int `json:"MechanicHours"`
}

// Vehicle represents a maintenance task with duration and impact score.
type Vehicle struct {
	TaskID   string `json:"TaskID"`
	Duration int    `json:"Duration"`
	Impact   int    `json:"Impact"`
}
