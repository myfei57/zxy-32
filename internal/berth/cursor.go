package berth

import (
	"vesselflow/internal/store"
)

// cursorState is the durable next-sequence marker for one port.
type cursorState struct {
	PortID string `json:"port_id"`
	Next   int    `json:"next"`
}

// Cursor returns the next plan sequence for the port.
func (s *Service) Cursor(portID string) (int, error) {
	var c cursorState
	if err := store.ReadJSON(s.cursorPath(portID), &c); err != nil {
		if err == store.ErrNotFound {
			return 1, nil
		}
		return 0, err
	}
	return c.Next, nil
}

// AdvanceCursor durably advances the plan cursor to next.
func (s *Service) AdvanceCursor(portID string, next int) error {
	return store.WriteJSONAtomic(s.cursorPath(portID), cursorState{PortID: portID, Next: next})
}

// AckCursor returns the next acknowledged plan sequence for the port.
func (s *Service) AckCursor(portID string) (int, error) {
	var c cursorState
	if err := store.ReadJSON(s.ackCursorPath(portID), &c); err != nil {
		if err == store.ErrNotFound {
			return 1, nil
		}
		return 0, err
	}
	return c.Next, nil
}

// AdvanceAckCursor durably advances the acknowledgment cursor.
func (s *Service) AdvanceAckCursor(portID string, next int) error {
	return store.WriteJSONAtomic(s.ackCursorPath(portID), cursorState{PortID: portID, Next: next})
}

func (s *Service) cursorPath(portID string) string {
	return s.store.Join("berth", "cursor", portID+".json")
}

func (s *Service) ackCursorPath(portID string) string {
	return s.store.Join("berth", "ack-cursor", portID+".json")
}
