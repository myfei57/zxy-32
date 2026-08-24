package berth

import (
	"fmt"

	"vesselflow/internal/store"
)

// AppendPlan durably persists one plan segment.
func (s *Service) AppendPlan(p BerthPlan) error {
	if p.ID == "" || p.BerthCode == "" {
		return fmt.Errorf("plan id and berth are required")
	}
	return store.WriteJSONAtomic(s.PlanPath(p.ID), p)
}

// AppendPlanAndAdvance persists the plan segment and then advances the port
// cursor, so a failed write never skips the segment. The plan is durably
// written first; only once that succeeds does the cursor move forward. A write
// failure therefore leaves the cursor unchanged and the next attempt reuses the
// same sequence number instead of leaving a gap.
func (s *Service) AppendPlanAndAdvance(p BerthPlan, next int) error {
	if err := s.AppendPlan(p); err != nil {
		return err
	}
	return s.AdvanceCursor(p.PortID, next)
}
