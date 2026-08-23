package berth

import (
	"vesselflow/internal/store"
)

// PlanPath returns the persisted location of a plan segment.
func (s *Service) PlanPath(id string) string {
	return s.store.Join("berth", "plans", id+".json")
}

// LoadPlan reads a plan segment from durable storage.
func (s *Service) LoadPlan(id string) (BerthPlan, error) {
	var p BerthPlan
	if err := store.ReadJSON(s.PlanPath(id), &p); err != nil {
		return BerthPlan{}, err
	}
	return p, nil
}

// SavePlan persists a plan segment.
func (s *Service) SavePlan(p BerthPlan) error {
	return store.WriteJSONAtomic(s.PlanPath(p.ID), p)
}

// MarkPlanStatus updates the status of a plan segment.
func (s *Service) MarkPlanStatus(id string, status PlanStatus) error {
	p, err := s.LoadPlan(id)
	if err != nil {
		return err
	}
	p.Status = status
	return s.SavePlan(p)
}

// Plans lists plan segments for a berth ordered by sequence.
func (s *Service) Plans(berthCode string) ([]BerthPlan, error) {
	return s.listPlans(func(p BerthPlan) bool {
		return berthCode == "" || p.BerthCode == berthCode
	})
}
