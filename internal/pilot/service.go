package pilot

import (
	"vesselflow/internal/clock"
	"vesselflow/internal/store"
)

// Service manages the pilot roster, pilotage jobs and reports.
type Service struct {
	store *store.Root
	clock clock.Clock
}

// New returns a pilot service backed by root.
func New(root *store.Root, clk clock.Clock) *Service {
	return &Service{store: root, clock: clk}
}
