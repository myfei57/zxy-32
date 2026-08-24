package tug

import (
	"crypto/rand"
	"encoding/hex"

	"vesselflow/internal/clock"
	"vesselflow/internal/store"
)

// Service manages tug task dispatch, retry and confirmation.
type Service struct {
	store *store.Root
	clock clock.Clock
}

// New returns a tug service backed by root.
func New(root *store.Root, clk clock.Clock) *Service {
	return &Service{store: root, clock: clk}
}

func newTaskID() string {
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "task-fallback"
	}
	return "task-" + hex.EncodeToString(raw[:])
}
