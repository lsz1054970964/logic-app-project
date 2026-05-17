package repository

import (
	"database/sql"

	"golang.org/x/crypto/bcrypt"
)

type UserRepository struct {
	DB *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{DB: db}
}

func (r *UserRepository) CreateUser(username, password string) (int, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	var userID int
	err = r.DB.QueryRow(`
		INSERT INTO users (username, password_hash)
		VALUES ($1, $2)
		RETURNING id
	`, username, string(hash)).Scan(&userID)
	if err != nil {
		return 0, err
	}

	_, err = r.DB.Exec(`
		INSERT INTO user_preferences (user_id, theme_mode, logic_mode)
		VALUES ($1, 'light', 'mixed')
		ON CONFLICT (user_id) DO NOTHING
	`, userID)
	if err != nil {
		return 0, err
	}

	return userID, nil
}

func (r *UserRepository) Authenticate(username, password string) (int, error) {
	var userID int
	var passwordHash string

	err := r.DB.QueryRow(`
		SELECT id, password_hash
		FROM users
		WHERE username = $1
	`, username).Scan(&userID, &passwordHash)
	if err != nil {
		return 0, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)); err != nil {
		return 0, err
	}

	return userID, nil
}

func (r *UserRepository) GetUserByID(userID int) (int, string, error) {
	var id int
	var username string

	err := r.DB.QueryRow(`
		SELECT id, username
		FROM users
		WHERE id = $1
	`, userID).Scan(&id, &username)

	return id, username, err
}