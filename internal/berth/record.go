package berth

import (
	"fmt"

	"vesselflow/internal/store"
)

// RecordPath returns the persisted location of a berthing record.
func (s *Service) RecordPath(id string) string {
	return s.store.Join("berth", "records", id+".json")
}

// AppendRecord durably persists one berthing record.
func (s *Service) AppendRecord(r BerthingRecord) error {
	if r.ID == "" || r.VesselID == "" {
		return fmt.Errorf("record id and vessel are required")
	}
	return store.WriteJSONAtomic(s.RecordPath(r.ID), r)
}

// LoadRecord reads one berthing record.
func (s *Service) LoadRecord(id string) (BerthingRecord, error) {
	var r BerthingRecord
	if err := store.ReadJSON(s.RecordPath(id), &r); err != nil {
		return BerthingRecord{}, err
	}
	return r, nil
}
