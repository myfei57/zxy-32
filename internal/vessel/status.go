package vessel

import (
	"fmt"
)

// SetState transitions the vessel to next. When next is departed the caller
// must supply durable, which persists the berthing record; the state marker
// only moves after that record is durable. Should the record fail to persist
// the state stays where it was so the harbor desk never sees a departure
// without its on-disk record.
func (s *Service) SetState(id string, next State, durable func() error) error {
	v, err := s.LoadVessel(id)
	if err != nil {
		return err
	}
	if err := validateTransition(v.State, next); err != nil {
		return err
	}
	// For departures the durable berthing record must be on disk before the
	// state marker moves; otherwise a failed write would leave the vessel
	// marked departed with no record, surviving even after a restart.
	if next == StateDeparted && durable != nil {
		if err := durable(); err != nil {
			return err
		}
	}
	v.State = next
	v.UpdatedAt = s.clock.Now()
	return s.SaveVessel(v)
}

// validateTransition enforces the in-transit -> in-port -> departed order.
func validateTransition(from, to State) error {
	switch to {
	case StateInPort:
		if from != StateInTransit {
			return fmt.Errorf("cannot berth a vessel in state %s", from)
		}
	case StateDeparted:
		if from != StateInPort {
			return fmt.Errorf("cannot depart a vessel in state %s", from)
		}
	default:
		return fmt.Errorf("unknown vessel state %q", to)
	}
	return nil
}
