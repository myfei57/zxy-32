package berth

import (
	"time"

	"github.com/google/uuid"

	"vesselflow/internal/window"
)

// ScheduleRequest describes one berthing slot to schedule.
type ScheduleRequest struct {
	PortID    string    `json:"port_id"`
	BerthCode string    `json:"berth_code"`
	VesselID  string    `json:"vessel_id"`
	ZoneID    string    `json:"zone_id"`
	Start     time.Time `json:"start"`
	End       time.Time `json:"end"`
	DraftM    float64   `json:"draft_m"`
	WindSpeed int       `json:"wind_speed"`
	Cargo     string    `json:"cargo"`
}

// Schedule creates the next plan segment for a berth after the weather window
// allows the draft and wind conditions, then persists and advances the cursor.
func (s *Service) Schedule(req ScheduleRequest) (BerthPlan, error) {
	// Read the live window from durable storage so every verdict sees the
	// latest published restriction. The board cache (Snapshot) is refreshed
	// explicitly and may lag a just-published tighter limit.
	cur, err := s.windows.Current(req.ZoneID)
	if err != nil {
		return BerthPlan{}, err
	}
	if err := window.Verdict(cur, req.DraftM, req.WindSpeed); err != nil {
		return BerthPlan{}, err
	}
	seq, err := s.Cursor(req.PortID)
	if err != nil {
		return BerthPlan{}, err
	}
	plan := BerthPlan{
		ID:        uuid.NewString(),
		PortID:    req.PortID,
		BerthCode: req.BerthCode,
		VesselID:  req.VesselID,
		Seq:       seq,
		Start:     req.Start,
		End:       req.End,
		DraftM:    req.DraftM,
		Cargo:     req.Cargo,
		Status:    PlanPending,
		CreatedAt: s.clock.Now(),
	}
	if err := s.AppendPlanAndAdvance(plan, seq+1); err != nil {
		return BerthPlan{}, err
	}
	return plan, nil
}
