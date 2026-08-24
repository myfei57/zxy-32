package tug

import (
	"encoding/json"
	"os"
	"sort"
	"strings"

	"vesselflow/internal/store"
)

// TaskPath returns the persisted location of a tug task.
func (s *Service) TaskPath(id string) string {
	return s.store.Join("tug", "tasks", id+".json")
}

// LoadTask reads a tug task.
func (s *Service) LoadTask(id string) (TugTask, error) {
	var task TugTask
	if err := store.ReadJSON(s.TaskPath(id), &task); err != nil {
		return TugTask{}, err
	}
	return task, nil
}

// SaveTask persists a tug task.
func (s *Service) SaveTask(task TugTask) error {
	return store.WriteJSONAtomic(s.TaskPath(task.ID), task)
}

// MarkTaskStatus updates the status of a task.
func (s *Service) MarkTaskStatus(id, status string) error {
	task, err := s.LoadTask(id)
	if err != nil {
		return err
	}
	task.Status = status
	return s.SaveTask(task)
}

// CreateTask opens a tug task for a vessel movement.
func (s *Service) CreateTask(vesselID, berthCode, kind string) (TugTask, error) {
	task := TugTask{
		ID:        newTaskID(),
		VesselID:  vesselID,
		BerthCode: berthCode,
		Kind:      kind,
		Status:    "created",
		CreatedAt: s.clock.Now(),
	}
	if err := s.SaveTask(task); err != nil {
		return TugTask{}, err
	}
	return task, nil
}

// Tasks lists tug tasks ordered by creation time.
func (s *Service) Tasks() ([]TugTask, error) {
	entries, err := os.ReadDir(s.store.Join("tug", "tasks"))
	if err != nil {
		if os.IsNotExist(err) {
			return []TugTask{}, nil
		}
		return nil, err
	}
	out := []TugTask{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), ".json")
		task, err := s.LoadTask(id)
		if err != nil {
			continue
		}
		out = append(out, task)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func jsonUnmarshal(data []byte, v any) error {
	return json.Unmarshal(data, v)
}
