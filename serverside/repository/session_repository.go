package repository

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"time"
)

type SessionRepository struct {
	DB *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{DB: db}
}

func (r *SessionRepository) CreateSession(userID int) (string, error) {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", err
	}

	token := hex.EncodeToString(tokenBytes)
	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	_, err := r.DB.Exec(`
		INSERT INTO sessions (token, user_id, expires_at)
		VALUES ($1, $2, $3)
	`, token, userID, expiresAt)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (r *SessionRepository) GetUserIDByToken(token string) (int, error) {
	var userID int

	err := r.DB.QueryRow(`
		SELECT user_id
		FROM sessions
		WHERE token = $1 AND expires_at > NOW()
	`, token).Scan(&userID)

	return userID, err
}

func (r *SessionRepository) DeleteSession(token string) error {
	_, err := r.DB.Exec(`
		DELETE FROM sessions WHERE token = $1
	`, token)
	return err
}