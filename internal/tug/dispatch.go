package tug

import (
	"fmt"

	"github.com/google/uuid"

	"vesselflow/internal/store"
)

// Dispatch delivers a tug task and appends one dispatch record.
func (s *Service) Dispatch(taskID string) (DispatchRecord, error) {
	task, err := s.LoadTask(taskID)
	if err != nil {
		return DispatchRecord{}, err
	}
	attempts, err := s.DispatchCount(taskID)
	if err != nil {
		return DispatchRecord{}, err
	}
	rec := DispatchRecord{
		ID:      uuid.NewString(),
		TaskID:  task.ID,
		Attempt: attempts + 1,
		At:      s.clock.Now(),
		Message: fmt.Sprintf("dispatch task %s to tug company", task.ID),
	}
	if err := store.AppendLog(s.DispatchPath(task.ID), rec); err != nil {
		return DispatchRecord{}, err
	}
	if err := s.MarkTaskStatus(task.ID, "dispatched"); err != nil {
		return DispatchRecord{}, err
	}
	return rec, nil
}
