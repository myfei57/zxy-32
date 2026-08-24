package quota

import (
	"vesselflow/internal/clock"
	"vesselflow/internal/store"
)

// Service manages in-port capacity for every port.
type Service struct {
	store *store.Root
	clock clock.Clock
}

// New returns a quota service backed by root.
func New(root *store.Root, clk clock.Clock) *Service {
	return &Service{store: root, clock: clk}
}
