package tug

import "time"

// TugTask is one tug assignment for a vessel movement.
type TugTask struct {
	ID        string    `json:"id"`
	VesselID  string    `json:"vessel_id"`
	BerthCode string    `json:"berth_code"`
	Kind      string    `json:"kind"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// DispatchRecord is one delivery of a tug task to the tug company.
type DispatchRecord struct {
	ID      string    `json:"id"`
	TaskID  string    `json:"task_id"`
	Attempt int       `json:"attempt"`
	At      time.Time `json:"at"`
	Message string    `json:"message"`
}

// Confirmation is the tug company confirmation of a task.
type Confirmation struct {
	ID     string    `json:"id"`
	TaskID string    `json:"task_id"`
	By     string    `json:"by"`
	At     time.Time `json:"at"`
}
