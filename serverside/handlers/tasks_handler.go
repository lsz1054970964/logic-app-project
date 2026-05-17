package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"logicquiz/serverside/models"
	"logicquiz/serverside/repository"
	"logicquiz/serverside/storage"
)

type TaskQueryReader interface {
	Query(q storage.TaskQuery) ([]models.Task, error)
}

type TasksHandler struct {
	TaskReader  TaskQueryReader
	SessionRepo *repository.SessionRepository
}

func (h *TasksHandler) GetTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	queryParams := r.URL.Query()

	limit := 0
	if raw := queryParams.Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 0 {
			http.Error(w, "invalid limit", http.StatusBadRequest)
			return
		}
		limit = parsed
	}

	excludeCompleted := false
	if raw := queryParams.Get("exclude_completed"); raw == "true" {
		excludeCompleted = true
	}

	var userIDPtr *int
	if userID, ok := requireUserID(r, h.SessionRepo); ok {
		userIDPtr = &userID
	}

	query := storage.TaskQuery{
		Mode:             queryParams.Get("mode"),
		Difficulty:       queryParams.Get("difficulty"),
		TaskType:         queryParams.Get("task_type"),
		Limit:            limit,
		ExcludeCompleted: excludeCompleted,
		UserID:           userIDPtr,
	}

	tasks, err := h.TaskReader.Query(query)
	if err != nil {
		http.Error(w, "failed to query tasks", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(tasks)
}