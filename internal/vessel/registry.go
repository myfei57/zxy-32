package vessel

import (
	"fmt"

	"github.com/google/uuid"
)

// Register adds a vessel in transit state and persists it.
func (s *Service) Register(name, imo, callSign, portID, berthCode string, draftM float64, dwt int) (Vessel, error) {
	if name == "" || imo == "" {
		return Vessel{}, fmt.Errorf("vessel name and IMO are required")
	}
	v := Vessel{
		ID:        uuid.NewString(),
		Name:      name,
		IMO:       imo,
		CallSign:  callSign,
		PortID:    portID,
		BerthCode: berthCode,
		DraftM:    draftM,
		DWT:       dwt,
		State:     StateInTransit,
		UpdatedAt: s.clock.Now(),
	}
	if err := s.SaveVessel(v); err != nil {
		return Vessel{}, err
	}
	s.snapshot[v.ID] = v
	return v, nil
}

// FindByIMO resolves a vessel by its IMO number.
func (s *Service) FindByIMO(imo string) (Vessel, error) {
	all, err := s.List("")
	if err != nil {
		return Vessel{}, err
	}
	for _, v := range all {
		if v.IMO == imo {
			return v, nil
		}
	}
	return Vessel{}, fmt.Errorf("vessel with IMO %s not found", imo)
}
