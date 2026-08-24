package vessel

import (
	"vesselflow/internal/audit"
	"vesselflow/internal/clock"
	"vesselflow/internal/quota"
	"vesselflow/internal/store"
)

// Service registers vessels, accepts applications and manages state changes.
type Service struct {
	store    *store.Root
	clock    clock.Clock
	quota    *quota.Service
	audit    *audit.Service
	snapshot map[string]Vessel
}

// New builds a vessel service and loads the fleet snapshot.
func New(root *store.Root, clk clock.Clock, q *quota.Service, a *audit.Service) (*Service, error) {
	s := &Service{
		store:    root,
		clock:    clk,
		quota:    q,
		audit:    a,
		snapshot: map[string]Vessel{},
	}
	if err := s.Refresh(); err != nil {
		return nil, err
	}
	return s, nil
}
