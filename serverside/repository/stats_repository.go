package repository

import (
	"database/sql"

	"logicquiz/serverside/models"
)

type StatsRepository struct {
	DB *sql.DB
}

func NewStatsRepository(db *sql.DB) *StatsRepository {
	return &StatsRepository{DB: db}
}

func (r *StatsRepository) Add(userID *int, sub models.TaskAttemptSubmission) error {
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
		INSERT INTO task_attempts (
			user_id, task_id, selected_answer, is_correct,
			logic_type, task_type, difficulty
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
	`,
		userID, sub.TaskID, sub.SelectedAnswer, sub.IsCorrect,
		sub.LogicType, sub.TaskType, sub.Difficulty,
	)
	if err != nil {
		return err
	}

	// If logged in, also upsert user_progress
	if userID != nil {
		pointsEarned := 0

		if sub.IsCorrect {
			err = tx.QueryRow(`
				SELECT points
				FROM tasks
				WHERE id = $1
			`, sub.TaskID).Scan(&pointsEarned)
			if err != nil {
				return err
			}
		}

		_, err = tx.Exec(`
			INSERT INTO user_progress (
				user_id, task_id, solved, last_result, points_earned, updated_at
			)
			VALUES ($1, $2, $3, $4, $5, NOW())
			ON CONFLICT (user_id, task_id)
			DO UPDATE SET
				solved = user_progress.solved OR EXCLUDED.solved,
				last_result = EXCLUDED.last_result,
				points_earned = GREATEST(user_progress.points_earned, EXCLUDED.points_earned),
				updated_at = NOW()
		`, *userID, sub.TaskID, sub.IsCorrect, sub.IsCorrect, pointsEarned)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *StatsRepository) Summary() (models.StatsSummary, error) {
	var summary models.StatsSummary

	err := r.DB.QueryRow(`
		SELECT
			COUNT(*) AS total_attempts,
			COUNT(*) FILTER (WHERE is_correct = true) AS correct_count,
			COUNT(*) FILTER (WHERE is_correct = false) AS incorrect_count
		FROM task_attempts
	`).Scan(&summary.TotalAttempts, &summary.CorrectCount, &summary.IncorrectCount)

	return summary, err
}