package quota

import (
	"vesselflow/internal/store"
)

// ConfigPath returns the persisted quota config location for a port.
func (s *Service) ConfigPath(portID string) string {
	return s.store.Join("quota", "config", portID+".json")
}

// UsagePath returns the persisted usage location for a port.
func (s *Service) UsagePath(portID string) string {
	return s.store.Join("quota", "usage", portID+".json")
}

func (s *Service) loadConfig(portID string) (Config, error) {
	var c Config
	if err := store.ReadJSON(s.ConfigPath(portID), &c); err != nil {
		return Config{}, err
	}
	return c, nil
}

func (s *Service) loadUsage(portID string) (Usage, error) {
	var u Usage
	if err := store.ReadJSON(s.UsagePath(portID), &u); err != nil {
		if err == store.ErrNotFound {
			return Usage{PortID: portID}, nil
		}
		return Usage{}, err
	}
	return u, nil
}

func (s *Service) saveUsage(u Usage) error {
	u.UpdatedAt = s.clock.Now()
	return store.WriteJSONAtomic(s.UsagePath(u.PortID), u)
}
