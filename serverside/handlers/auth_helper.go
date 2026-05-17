package handlers

import (
	"net/http"
	"strings"

	"logicquiz/serverside/repository"
)

func getBearerToken(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		return ""
	}

	const prefix = "Bearer "
	if !strings.HasPrefix(auth, prefix) {
		return ""
	}

	return strings.TrimSpace(strings.TrimPrefix(auth, prefix))
}

func requireUserID(r *http.Request, sessionRepo *repository.SessionRepository) (int, bool) {
	token := getBearerToken(r)
	if token == "" {
		return 0, false
	}

	userID, err := sessionRepo.GetUserIDByToken(token)
	if err != nil {
		return 0, false
	}

	return userID, true
}