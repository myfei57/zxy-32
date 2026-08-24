package window

import (
	"os"
	"sort"
	"strings"

	"vesselflow/internal/store"
)

// WindowPath returns the persisted location of a zone window.
func (s *Service) WindowPath(zoneID string) string {
	return s.store.Join("windows", zoneID+".json")
}

func (s *Service) loadWindow(zoneID string) (Window, error) {
	var w Window
	if err := store.ReadJSON(s.WindowPath(zoneID), &w); err != nil {
		return Window{}, err
	}
	return w, nil
}

func (s *Service) saveWindow(w Window) error {
	return store.WriteJSONAtomic(s.WindowPath(w.ZoneID), w)
}

func (s *Service) zoneIDs() ([]string, error) {
	entries, err := os.ReadDir(s.store.Join("windows"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var ids []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		ids = append(ids, strings.TrimSuffix(entry.Name(), ".json"))
	}
	sort.Strings(ids)
	return ids, nil
}
