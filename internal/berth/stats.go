package berth

// buildSummary aggregates berthing records for a statistics window.
func (s *Service) buildSummary(win StatsWindow) (Summary, error) {
	count, dwt, err := s.stats(win.PortID)
	if err != nil {
		return Summary{}, err
	}
	return Summary{
		ID:            "summary-" + win.ID,
		WindowID:      win.ID,
		PortID:        win.PortID,
		Period:        win.Period,
		BerthingCount: count,
		TotalDWT:      dwt,
		CreatedAt:     s.clock.Now(),
	}, nil
}

// stats counts berthing records and their total deadweight for a port.
func (s *Service) stats(portID string) (int, int, error) {
	records, err := s.Records("")
	if err != nil {
		return 0, 0, err
	}
	count, dwt := 0, 0
	for _, r := range records {
		if r.PortID != portID {
			continue
		}
		count++
		dwt += r.DWT
	}
	return count, dwt, nil
}
