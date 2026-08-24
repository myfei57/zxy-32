package quota

// Add increments the in-port usage by delta after a vessel enters the port.
func (s *Service) Add(portID string, delta int) error {
	usage, err := s.loadUsage(portID)
	if err != nil {
		return err
	}
	usage.Current += delta
	if usage.Current < 0 {
		usage.Current = 0
	}
	return s.saveUsage(usage)
}

// Current returns the live usage for a port.
func (s *Service) Current(portID string) (int, error) {
	usage, err := s.loadUsage(portID)
	if err != nil {
		return 0, err
	}
	return usage.Current, nil
}

// Limit returns the configured capacity for a port.
func (s *Service) Limit(portID string) (int, error) {
	cfg, err := s.loadConfig(portID)
	if err != nil {
		return 0, err
	}
	return cfg.Limit, nil
}
