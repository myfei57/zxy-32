package tug

import (
	"errors"

	"vesselflow/internal/store"
)

// errAlreadyConfirmed is the sentinel for confirmed tasks.
var errAlreadyConfirmed = errors.New("tug task already confirmed")

// DispatchPath returns the dispatch log location of a task.
func (s *Service) DispatchPath(taskID string) string {
	return s.store.Join("tug", "dispatches", taskID+".jsonl")
}

// ConfirmationPath returns the confirmation log location of a task.
func (s *Service) ConfirmationPath(taskID string) string {
	return s.store.Join("tug", "confirmations", taskID+".jsonl")
}

// HasConfirmation reports whether a durable confirmation record exists.
func (s *Service) HasConfirmation(taskID string) (bool, error) {
	found := false
	err := store.ReadLogLines(s.ConfirmationPath(taskID), func(line []byte) error {
		found = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return found, nil
}

// DispatchCount returns how many dispatch records exist for a task.
func (s *Service) DispatchCount(taskID string) (int, error) {
	count := 0
	err := store.ReadLogLines(s.DispatchPath(taskID), func(line []byte) error {
		count++
		return nil
	})
	if err != nil {
		return 0, err
	}
	return count, nil
}

// Dispatches lists dispatch records of a task in delivery order.
func (s *Service) Dispatches(taskID string) ([]DispatchRecord, error) {
	out := []DispatchRecord{}
	err := store.ReadLogLines(s.DispatchPath(taskID), func(line []byte) error {
		var rec DispatchRecord
		if err := jsonUnmarshal(line, &rec); err != nil {
			return err
		}
		out = append(out, rec)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
