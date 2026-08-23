package berth

import (
	"fmt"

	"vesselflow/internal/store"
)

// SummaryPath returns the persisted location of a statistics summary.
func (s *Service) SummaryPath(id string) string {
	return s.store.Join("berth", "summaries", id+".json")
}

// WriteSummary durably persists a statistics summary.
func (s *Service) WriteSummary(sm Summary) error {
	if sm.ID == "" {
		return fmt.Errorf("summary id is required")
	}
	return store.WriteJSONAtomic(s.SummaryPath(sm.ID), sm)
}

// LoadSummary reads a statistics summary.
func (s *Service) LoadSummary(id string) (Summary, error) {
	var sm Summary
	if err := store.ReadJSON(s.SummaryPath(id), &sm); err != nil {
		return Summary{}, err
	}
	return sm, nil
}
