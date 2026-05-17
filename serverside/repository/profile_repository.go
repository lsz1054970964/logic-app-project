package repository

import (
	"database/sql"

	"logicquiz/serverside/models"
)

type ProfileRepository struct {
	DB *sql.DB
}

func NewProfileRepository(db *sql.DB) *ProfileRepository {
	return &ProfileRepository{DB: db}
}

func (r *ProfileRepository) GetMe(userID int) (models.MeResponse, error) {
	var me models.MeResponse

	err := r.DB.QueryRow(`
		SELECT 
			u.id,
			u.username,
			COALESCE(up.theme_mode, 'light') AS theme_mode,
			COALESCE(up.logic_mode, 'mixed') AS logic_mode
		FROM users u
		LEFT JOIN user_preferences up ON up.user_id = u.id
		WHERE u.id = $1
	`, userID).Scan(
		&me.UserID,
		&me.Username,
		&me.ThemeMode,
		&me.LogicMode,
	)
	if err != nil {
		return me, err
	}

	var totalSolved int64
	var correct int64
	var incorrect int64
	var propCorrect int64
	var propTotal int64
	var folCorrect int64
	var folTotal int64
	var points int64

	err = r.DB.QueryRow(`
		SELECT
			COUNT(*) AS total_solved,
			COUNT(*) FILTER (WHERE up.last_result = true) AS correct_count,
			COUNT(*) FILTER (WHERE up.last_result = false) AS incorrect_count,
			COUNT(*) FILTER (WHERE t.logic_type = 'propositional' AND up.last_result = true) AS prop_correct,
			COUNT(*) FILTER (WHERE t.logic_type = 'propositional') AS prop_total,
			COUNT(*) FILTER (WHERE t.logic_type = 'fol' AND up.last_result = true) AS fol_correct,
			COUNT(*) FILTER (WHERE t.logic_type = 'fol') AS fol_total,
			COALESCE(SUM(up.points_earned), 0) AS points
		FROM user_progress up
		LEFT JOIN tasks t ON t.id = up.task_id
		WHERE up.user_id = $1
	`, userID).Scan(
		&totalSolved,
		&correct,
		&incorrect,
		&propCorrect,
		&propTotal,
		&folCorrect,
		&folTotal,
		&points,
	)
	if err != nil {
		return me, err
	}

	me.TotalSolved = int(totalSolved)
	me.Correct = int(correct)
	me.Incorrect = int(incorrect)
	me.PropCorrect = int(propCorrect)
	me.PropTotal = int(propTotal)
	me.FolCorrect = int(folCorrect)
	me.FolTotal = int(folTotal)
	me.Points = int(points)

	if me.TotalSolved > 0 {
		me.Accuracy = float64(me.Correct) / float64(me.TotalSolved) * 100
	}

	return me, nil
}