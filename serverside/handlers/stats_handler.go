package handlers

import (
	"encoding/json"
	"net/http"

	"logicquiz/serverside/models"
	"logicquiz/serverside/repository"
)

type StatsWriter interface {
	Add(userID *int, sub models.TaskAttemptSubmission) error
	Summary() (models.StatsSummary, error)
}

type StatsHandler struct {
	StatsWriter StatsWriter
	SessionRepo *repository.SessionRepository
}

func (h *StatsHandler) PostStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var sub models.TaskAttemptSubmission
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	if sub.TaskID == "" {
		http.Error(w, "task_id is required", http.StatusBadRequest)
		return
	}

	if sub.SelectedAnswer == "" {
		http.Error(w, "selected_answer is required", http.StatusBadRequest)
		return
	}

	var userIDPtr *int
	if userID, ok := requireUserID(r, h.SessionRepo); ok {
		userIDPtr = &userID
	}

	if err := h.StatsWriter.Add(userIDPtr, sub); err != nil {
		http.Error(w, "failed to persist stats", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
	})
}

func (h *StatsHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	summary, err := h.StatsWriter.Summary()
	if err != nil {
		http.Error(w, "failed to load stats summary", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(summary)
}