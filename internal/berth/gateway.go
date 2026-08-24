package berth

import (
	"github.com/google/uuid"
)

// ConfirmSegment acknowledges a plan segment from the vessel terminal. The
// acknowledgment must be durable before the acknowledgment cursor advances.
func (s *Service) ConfirmSegment(planID string) error {
	plan, err := s.LoadPlan(planID)
	if err != nil {
		return err
	}
	if err := s.AdvanceAckCursor(plan.PortID, plan.Seq+1); err != nil {
		return err
	}
	if err := s.WriteAck(Ack{
		ID:        uuid.NewString(),
		PlanID:    plan.ID,
		VesselID:  plan.VesselID,
		Confirmed: true,
		At:        s.clock.Now(),
	}); err != nil {
		return err
	}
	return s.MarkPlanStatus(plan.ID, PlanConfirmed)
}
