package storage

import (
	"encoding/json"
	"os"

	"logicquiz/serverside/models"
)

type TaskQuery struct {
	Mode             string
	Difficulty       string
	TaskType         string
	Limit            int
	ExcludeCompleted bool
	UserID           *int
}

type TaskStore struct {
	tasks []models.Task
}

func NewTaskStore() *TaskStore {
	return &TaskStore{
		tasks: []models.Task{},
	}
}

func (s *TaskStore) LoadFromFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var tasks []models.Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return err
	}

	s.tasks = tasks
	return nil
}

func (s *TaskStore) GetAll() []models.Task {
	return s.tasks
}

func (s *TaskStore) Query(q TaskQuery) []models.Task {
	results := make([]models.Task, 0)

	for _, task := range s.tasks {
		if q.Mode != "" && q.Mode != "mixed" && task.LogicType != q.Mode {
			continue
		}

		if q.Difficulty != "" && task.Difficulty != q.Difficulty {
			continue
		}

		if q.TaskType != "" && task.TaskType != q.TaskType {
			continue
		}

		results = append(results, task)

		if q.Limit > 0 && len(results) >= q.Limit {
			break
		}
	}

	return results
}