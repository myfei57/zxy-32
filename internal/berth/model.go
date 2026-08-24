package berth

import "time"

// PlanStatus tracks one plan segment lifecycle.
type PlanStatus string

const (
	PlanPending   PlanStatus = "pending"
	PlanConfirmed PlanStatus = "confirmed"
	PlanExecuted  PlanStatus = "executed"
)

// BerthPlan is one numbered berthing segment for a port.
type BerthPlan struct {
	ID        string     `json:"id"`
	PortID    string     `json:"port_id"`
	BerthCode string     `json:"berth_code"`
	VesselID  string     `json:"vessel_id"`
	Seq       int        `json:"seq"`
	Start     time.Time  `json:"start"`
	End       time.Time  `json:"end"`
	DraftM    float64    `json:"draft_m"`
	Cargo     string     `json:"cargo"`
	Status    PlanStatus `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
}

// BerthingRecord is the durable in/out record of one berthing.
type BerthingRecord struct {
	ID        string    `json:"id"`
	PlanID    string    `json:"plan_id"`
	PortID    string    `json:"port_id"`
	BerthCode string    `json:"berth_code"`
	VesselID  string    `json:"vessel_id"`
	DWT       int       `json:"dwt"`
	InAt      time.Time `json:"in_at"`
	OutAt     time.Time `json:"out_at"`
	CreatedAt time.Time `json:"created_at"`
}

// Ack is the vessel terminal acknowledgment of a plan segment.
type Ack struct {
	ID        string    `json:"id"`
	PlanID    string    `json:"plan_id"`
	VesselID  string    `json:"vessel_id"`
	Confirmed bool      `json:"confirmed"`
	At        time.Time `json:"at"`
}

// StatsWindow is one accounting period for berthing statistics.
type StatsWindow struct {
	ID        string    `json:"id"`
	PortID    string    `json:"port_id"`
	Period    string    `json:"period"`
	Closed    bool      `json:"closed"`
	SummaryID string    `json:"summary_id"`
	CreatedAt time.Time `json:"created_at"`
}

// Summary is the durable aggregation result of a statistics window.
type Summary struct {
	ID            string    `json:"id"`
	WindowID      string    `json:"window_id"`
	PortID        string    `json:"port_id"`
	Period        string    `json:"period"`
	BerthingCount int       `json:"berthing_count"`
	TotalDWT      int       `json:"total_dwt"`
	CreatedAt     time.Time `json:"created_at"`
}
