package pilot

import (
	"fmt"

	"github.com/google/uuid"

	"vesselflow/internal/store"
)

// CreateJob opens a pilotage job for a vessel.
func (s *Service) CreateJob(vesselID, vesselName, berthCode string) (PilotageJob, error) {
	job := PilotageJob{
		ID:         uuid.NewString(),
		VesselID:   vesselID,
		VesselName: vesselName,
		BerthCode:  berthCode,
		Status:     "created",
		CreatedAt:  s.clock.Now(),
	}
	if err := store.WriteJSONAtomic(s.store.Join("pilot", "jobs", job.ID+".json"), job); err != nil {
		return PilotageJob{}, err
	}
	return job, nil
}

// AssignPilot binds a pilot to a job.
func (s *Service) AssignPilot(jobID, pilotID string) error {
	job, err := s.LoadJob(jobID)
	if err != nil {
		return err
	}
	job.PilotID = pilotID
	job.Status = "assigned"
	return store.WriteJSONAtomic(s.store.Join("pilot", "jobs", job.ID+".json"), job)
}

// StartJob marks boarding time.
func (s *Service) StartJob(jobID string) error {
	job, err := s.LoadJob(jobID)
	if err != nil {
		return err
	}
	if job.Status != "assigned" {
		return fmt.Errorf("job %s is not assigned", jobID)
	}
	job.BoardAt = s.clock.Now()
	job.Status = "boarding"
	return store.WriteJSONAtomic(s.store.Join("pilot", "jobs", job.ID+".json"), job)
}

// FinishJob marks the off-board time.
func (s *Service) FinishJob(jobID string) error {
	job, err := s.LoadJob(jobID)
	if err != nil {
		return err
	}
	if job.Status != "boarding" {
		return fmt.Errorf("job %s is not boarding", jobID)
	}
	job.OffAt = s.clock.Now()
	job.Status = "finished"
	return store.WriteJSONAtomic(s.store.Join("pilot", "jobs", job.ID+".json"), job)
}

// LoadJob reads a pilotage job.
func (s *Service) LoadJob(id string) (PilotageJob, error) {
	var job PilotageJob
	if err := store.ReadJSON(s.store.Join("pilot", "jobs", id+".json"), &job); err != nil {
		return PilotageJob{}, err
	}
	return job, nil
}

// Jobs lists pilotage jobs ordered by creation time.
func (s *Service) Jobs() ([]PilotageJob, error) {
	return s.listJobs()
}

func (s *Service) hasOpenJob(pilotID string) (bool, error) {
	jobs, err := s.listJobs()
	if err != nil {
		return false, err
	}
	for _, job := range jobs {
		if job.PilotID == pilotID && (job.Status == "assigned" || job.Status == "boarding") {
			return true, nil
		}
	}
	return false, nil
}
