package quota

import (
	"errors"

	"vesselflow/internal/store"
)

// errNoQuota means no quota config exists for the port.
var errNoQuota = errors.New("no quota config")

// Configure sets the capacity for a port and seeds usage from zero if missing.
func (s *Service) Configure(portID string, limit int) error {
	if limit < 0 {
		limit = 0
	}
	cfg := Config{
		PortID:    portID,
		Limit:     limit,
		UpdatedAt: s.clock.Now(),
	}
	if err := store.WriteJSONAtomic(s.ConfigPath(portID), cfg); err != nil {
		return err
	}
	_, err := s.loadUsage(portID)
	if err != nil {
		return s.saveUsage(Usage{PortID: portID})
	}
	return nil
}
