package window

import (
	"errors"
	"fmt"

	"github.com/google/uuid"

	"vesselflow/internal/store"
)

// Publish stores a new weather restriction version for a zone.
func (s *Service) Publish(zoneID string, windLimit, visibilityLimit int, draftLimitM float64) (Window, error) {
	if zoneID == "" {
		return Window{}, fmt.Errorf("zone id is required")
	}
	current, err := s.loadWindow(zoneID)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return Window{}, err
	}
	version := current.Version + 1
	if current.Version == 0 {
		version = 1
	}
	w := Window{
		ID:              uuid.NewString(),
		ZoneID:          zoneID,
		Version:         version,
		WindLimit:       windLimit,
		VisibilityLimit: visibilityLimit,
		DraftLimitM:     draftLimitM,
		PublishedAt:     s.clock.Now(),
		Active:          true,
	}
	if err := s.saveWindow(w); err != nil {
		return Window{}, err
	}
	return w, nil
}
