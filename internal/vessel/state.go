package vessel

// Current returns the vessel with its live state from durable storage.
func (s *Service) Current(id string) (Vessel, error) {
	return s.LoadVessel(id)
}
