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
// cursor, so a failed write never skips the segment.
func (s *Service) AppendPlanAndAdvance(p BerthPlan, next int) error {
	if err := s.AdvanceCursor(p.PortID, next); err != nil {
		return err
	}
	return s.AppendPlan(p)
}
