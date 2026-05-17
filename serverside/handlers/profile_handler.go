package handlers

import (
	"encoding/json"
	"net/http"

	"logicquiz/serverside/repository"
)

type ProfileHandler struct {
	SessionRepo *repository.SessionRepository
	ProfileRepo *repository.ProfileRepository
}

func (h *ProfileHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := requireUserID(r, h.SessionRepo)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	me, err := h.ProfileRepo.GetMe(userID)
	if err != nil {
		http.Error(w, "failed to load profile", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(me)
}