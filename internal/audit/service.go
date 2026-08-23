package audit

import (
	"vesselflow/internal/clock"
	"vesselflow/internal/store"
)

// Service persists and queries the audit trail.
type Service struct {
	store *store.Root
	clock clock.Clock
}

// New returns an audit service backed by root.
func New(root *store.Root, clk clock.Clock) *Service {
	return &Service{store: root, clock: clk}
}
