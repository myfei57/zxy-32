package berth

import (
	"github.com/google/uuid"

	"vesselflow/internal/store"
)

// StatsWindowPath returns the persisted location of a statistics window.
func (s *Service) StatsWindowPath(id string) string {
	return s.store.Join("berth", "stats", id+".json")
}

// NewStatsWindow opens a statistics window for a port and period.
func (s *Service) NewStatsWindow(portID, period string) (StatsWindow, error) {
	win := StatsWindow{
		ID:        uuid.NewString(),
		PortID:    portID,
		Period:    period,
		CreatedAt: s.clock.Now(),
	}
	if err := s.SaveStatsWindow(win); err != nil {
		return StatsWindow{}, err
	}
	return win, nil
}

// LoadStatsWindow reads a statistics window.
func (s *Service) LoadStatsWindow(id string) (StatsWindow, error) {
	var win StatsWindow
	if err := store.ReadJSON(s.StatsWindowPath(id), &win); err != nil {
		return StatsWindow{}, err
	}
	return win, nil
}

// SaveStatsWindow persists a statistics window.
func (s *Service) SaveStatsWindow(win StatsWindow) error {
	return store.WriteJSONAtomic(s.StatsWindowPath(win.ID), win)
}

// CloseWindow closes a statistics window only after its summary is durable.
func (s *Service) CloseWindow(id string) (Summary, error) {
	win, err := s.LoadStatsWindow(id)
	if err != nil {
		return Summary{}, err
	}
	sm, err := s.buildSummary(win)
	if err != nil {
		return Summary{}, err
	}
	win.Closed = true
	win.SummaryID = sm.ID
	if err := s.SaveStatsWindow(win); err != nil {
		return Summary{}, err
	}
	if err := s.WriteSummary(sm); err != nil {
		return Summary{}, err
	}
	return sm, nil
}
