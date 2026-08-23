package vessel

import (
	"os"
	"sort"
	"strings"
)

// List returns vessels for a port (all ports when portID is empty), by name.
func (s *Service) List(portID string) ([]Vessel, error) {
	entries, err := os.ReadDir(s.store.Join("vessels"))
	if err != nil {
		if os.IsNotExist(err) {
			return []Vessel{}, nil
		}
		return nil, err
	}
	out := []Vessel{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".json")
		v, err := s.LoadVessel(id)
		if err != nil {
			continue
		}
		if portID != "" && v.PortID != portID {
			continue
		}
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// SnapshotList returns the in-memory fleet snapshot used by the overview page.
func (s *Service) SnapshotList() []Vessel {
	out := make([]Vessel, 0, len(s.snapshot))
	for _, v := range s.snapshot {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Refresh reloads the fleet snapshot from durable storage.
func (s *Service) Refresh() error {
	vs, err := s.List("")
	if err != nil {
		return err
	}
	next := make(map[string]Vessel, len(vs))
	for _, v := range vs {
		next[v.ID] = v
	}
	s.snapshot = next
	return nil
}
