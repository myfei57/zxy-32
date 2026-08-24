package berth

import (
	"vesselflow/internal/clock"
	"vesselflow/internal/store"
	"vesselflow/internal/window"
)

// Service schedules berth plans, persists berthing records and maintains
// plan cursors and statistics windows.
type Service struct {
	store   *store.Root
	clock   clock.Clock
	windows *window.Service
}

// New returns a berth service wired to the weather window service.
func New(root *store.Root, clk clock.Clock, windows *window.Service) *Service {
	return &Service{store: root, clock: clk, windows: windows}
}
