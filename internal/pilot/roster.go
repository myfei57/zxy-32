package pilot

import (
	"fmt"

	"github.com/google/uuid"

	"vesselflow/internal/store"
)

// RegisterPilot adds a pilot to the roster.
func (s *Service) RegisterPilot(name, licenseNo, rank string) (Pilot, error) {
	if name == "" || licenseNo == "" {
		return Pilot{}, fmt.Errorf("pilot name and license are required")
	}
	p := Pilot{
		ID:        uuid.NewString(),
		Name:      name,
		LicenseNo: licenseNo,
		Rank:      rank,
		Active:    true,
	}
	if err := store.WriteJSONAtomic(s.store.Join("pilot", "roster", p.ID+".json"), p); err != nil {
		return Pilot{}, err
	}
	return p, nil
}

// Pilots lists the active roster ordered by name.
func (s *Service) Pilots() ([]Pilot, error) {
	return s.listPilots()
}

// FindAvailable returns the first active pilot without an open job.
func (s *Service) FindAvailable() (Pilot, error) {
	pilots, err := s.listPilots()
	if err != nil {
		return Pilot{}, err
	}
	for _, p := range pilots {
		if !p.Active {
			continue
		}
		open, err := s.hasOpenJob(p.ID)
		if err != nil {
			return Pilot{}, err
		}
		if !open {
			return p, nil
		}
	}
	return Pilot{}, fmt.Errorf("no available pilot")
}
