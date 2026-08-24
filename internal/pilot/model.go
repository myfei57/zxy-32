package pilot

import "time"

// Pilot is a licensed harbor pilot.
type Pilot struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	LicenseNo string `json:"license_no"`
	Rank      string `json:"rank"`
	Active    bool   `json:"active"`
}

// PilotageJob is one pilotage assignment on a vessel.
type PilotageJob struct {
	ID         string    `json:"id"`
	VesselID   string    `json:"vessel_id"`
	VesselName string    `json:"vessel_name"`
	BerthCode  string    `json:"berth_code"`
	PilotID    string    `json:"pilot_id"`
	BoardAt    time.Time `json:"board_at"`
	OffAt      time.Time `json:"off_at"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

// Report is the pilotage report attached to a job.
type Report struct {
	ID          string    `json:"id"`
	JobID       string    `json:"job_id"`
	VesselName  string    `json:"vessel_name"`
	BerthCode   string    `json:"berth_code"`
	Done        bool      `json:"done"`
	ContentPath string    `json:"content_path"`
	CreatedAt   time.Time `json:"created_at"`
}
