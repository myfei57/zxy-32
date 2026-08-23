package window

import (
	"sort"
)

// Current returns the currently effective weather window for a zone by
// reading durable storage so every verdict sees the latest published version.
func (s *Service) Current(zoneID string) (Window, error) {
	return s.loadWindow(zoneID)
}

// Snapshot returns the cached window board value for a zone. The board cache
// is refreshed explicitly via Refresh and is not a substitute for Current.
func (s *Service) Snapshot(zoneID string) (Window, error) {
	if w, ok := s.cached[zoneID]; ok {
		return w, nil
	}
	return s.loadWindow(zoneID)
}

// Board returns the snapshot for every known zone, newest first by version.
func (s *Service) Board() []Window {
	ids, err := s.zoneIDs()
	if err != nil {
		return []Window{}
	}
	out := []Window{}
	for _, id := range ids {
		w, err := s.Snapshot(id)
		if err != nil {
			continue
		}
		out = append(out, w)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].PublishedAt.After(out[j].PublishedAt) })
	return out
}

// Refresh reloads the board cache from durable storage.
func (s *Service) Refresh() error {
	ids, err := s.zoneIDs()
	if err != nil {
		return err
	}
	next := make(map[string]Window, len(ids))
	for _, id := range ids {
		w, err := s.loadWindow(id)
		if err != nil {
			continue
		}
		next[id] = w
	}
	s.cached = next
	return nil
}
