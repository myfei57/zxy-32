package tug

import (
	"github.com/google/uuid"

	"vesselflow/internal/store"
)

// Confirm records the tug company confirmation of a task.
func (s *Service) Confirm(taskID, by string) (Confirmation, error) {
	task, err := s.LoadTask(taskID)
	if err != nil {
		return Confirmation{}, err
	}
	conf := Confirmation{
		ID:     uuid.NewString(),
		TaskID: task.ID,
		By:     by,
		At:     s.clock.Now(),
	}
	if err := store.AppendLog(s.ConfirmationPath(task.ID), conf); err != nil {
		return Confirmation{}, err
	}
	if err := s.MarkTaskStatus(task.ID, "confirmed"); err != nil {
		return Confirmation{}, err
	}
	return conf, nil
}
