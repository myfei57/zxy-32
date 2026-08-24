package window

import (
	"vesselflow/internal/clock"
	"vesselflow/internal/store"
)

// Service publishes and reads weather restriction versions.
type Service struct {
	store  *store.Root
	clock  clock.Clock
	cached map[string]Window
}

// New returns a weather window service and loads the board cache.
func New(root *store.Root, clk clock.Clock) (*Service, error) {
	s := &Service{store: root, clock: clk, cached: map[string]Window{}}
	if err := s.Refresh(); err != nil {
		return nil, err
	}
	return s, nil
}
