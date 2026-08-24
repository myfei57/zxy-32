package berth

import (
	"os"
	"sort"
	"strings"
)

// Records returns berthing records for a berth (all when empty), newest first.
func (s *Service) Records(berthCode string) ([]BerthingRecord, error) {
	entries, err := os.ReadDir(s.store.Join("berth", "records"))
	if err != nil {
		if os.IsNotExist(err) {
			return []BerthingRecord{}, nil
		}
		return nil, err
	}
	out := []BerthingRecord{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".json")
		rec, err := s.LoadRecord(id)
		if err != nil {
			continue
		}
		if berthCode != "" && rec.BerthCode != berthCode {
			continue
		}
		out = append(out, rec)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

// listPlans walks the plan directory and applies a predicate.
func (s *Service) listPlans(match func(BerthPlan) bool) ([]BerthPlan, error) {
	entries, err := os.ReadDir(s.store.Join("berth", "plans"))
	if err != nil {
		if os.IsNotExist(err) {
			return []BerthPlan{}, nil
		}
		return nil, err
	}
	out := []BerthPlan{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".json")
		p, err := s.LoadPlan(id)
		if err != nil {
			continue
		}
		if match(p) {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out, nil
}
