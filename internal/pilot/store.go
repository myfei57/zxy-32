package pilot

import (
	"os"
	"sort"
	"strings"

	"vesselflow/internal/store"
)

func (s *Service) listPilots() ([]Pilot, error) {
	out := []Pilot{}
	err := s.walkJSON([]string{"pilot", "roster"}, func(id string) error {
		var p Pilot
		if err := store.ReadJSON(s.store.Join("pilot", "roster", id+".json"), &p); err != nil {
			return err
		}
		out = append(out, p)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (s *Service) listJobs() ([]PilotageJob, error) {
	out := []PilotageJob{}
	err := s.walkJSON([]string{"pilot", "jobs"}, func(id string) error {
		job, err := s.LoadJob(id)
		if err != nil {
			return err
		}
		out = append(out, job)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (s *Service) listReports(doneOnly bool) ([]Report, error) {
	out := []Report{}
	err := s.walkJSON([]string{"pilot", "reports"}, func(id string) error {
		var report Report
		if err := store.ReadJSON(s.store.Join("pilot", "reports", id+".json"), &report); err != nil {
			return err
		}
		if doneOnly && !report.Done {
			return nil
		}
		out = append(out, report)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (s *Service) walkJSON(parts []string, visit func(id string) error) error {
	dir := s.store.Join(parts...)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".json")
		if err := visit(id); err != nil {
			return err
		}
	}
	return nil
}
