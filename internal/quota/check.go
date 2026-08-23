package quota

import (
	"fmt"
)

// ErrQuotaExceeded is returned when accepting delta would exceed the port limit.
type ErrQuotaExceeded struct {
	PortID  string
	Limit   int
	Current int
	Delta   int
}

// Error implements error.
func (e ErrQuotaExceeded) Error() string {
	return fmt.Sprintf("port %s quota exceeded: %d + %d > %d", e.PortID, e.Current, e.Delta, e.Limit)
}

// Check verifies that current usage plus delta stays within the configured
// limit. It must run before any application record is persisted.
func (s *Service) Check(portID string, delta int) error {
	cfg, err := s.loadConfig(portID)
	if err != nil {
		if err == errNoQuota {
			return errNoQuota
		}
		return err
	}
	usage, err := s.loadUsage(portID)
	if err != nil {
		return err
	}
	if usage.Current+delta > cfg.Limit {
		return ErrQuotaExceeded{
			PortID:  portID,
			Limit:   cfg.Limit,
			Current: usage.Current,
			Delta:   delta,
		}
	}
	return nil
}
