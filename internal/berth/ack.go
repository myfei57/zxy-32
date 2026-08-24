package berth

import (
	"fmt"

	"vesselflow/internal/store"
)

// AckPath returns the persisted location of an acknowledgment.
func (s *Service) AckPath(planID string) string {
	return s.store.Join("berth", "acks", planID+".json")
}

// WriteAck durably persists the vessel terminal acknowledgment.
func (s *Service) WriteAck(a Ack) error {
	if a.PlanID == "" {
		return fmt.Errorf("ack plan id is required")
	}
	return store.WriteJSONAtomic(s.AckPath(a.PlanID), a)
}

// LoadAck reads the acknowledgment of a plan segment.
func (s *Service) LoadAck(planID string) (Ack, error) {
	var a Ack
	if err := store.ReadJSON(s.AckPath(planID), &a); err != nil {
		return Ack{}, err
	}
	return a, nil
}
