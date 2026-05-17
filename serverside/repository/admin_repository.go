package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"logicquiz/serverside/models"

	"golang.org/x/crypto/bcrypt"
)

type TaskPerformanceRow struct {
	TaskID       string
	CorrectRate  float64
	AttemptCount int
}

type AdminRepository struct {
	DB *sql.DB
}

func NewAdminRepository(db *sql.DB) *AdminRepository {
	return &AdminRepository{DB: db}
}

func (r *AdminRepository) CountTasks() (int, error) {
	var count int
	err := r.DB.QueryRow(`SELECT COUNT(*) FROM tasks`).Scan(&count)
	return count, err
}

func (r *AdminRepository) ListTasks(limit int, offset int) ([]models.Task, error) {
	rows, err := r.DB.Query(`
		SELECT
			id, logic_type, task_type, difficulty, points, question_text,
			formula, formula_left, formula_right,
			assignment_json, structure_json, options_json,
			correct_answer, explanation, truth_table_json, equivalence_table_json
		FROM tasks
		ORDER BY id
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task

	for rows.Next() {
		var task models.Task
		var assignmentRaw, structureRaw, optionsRaw, truthRaw, equivRaw []byte

		err := rows.Scan(
			&task.ID, &task.LogicType, &task.TaskType, &task.Difficulty, &task.Points, &task.QuestionText,
			&task.Formula, &task.FormulaLeft, &task.FormulaRight,
			&assignmentRaw, &structureRaw, &optionsRaw,
			&task.CorrectAnswer, &task.Explanation, &truthRaw, &equivRaw,
		)
		if err != nil {
			return nil, err
		}

		if len(assignmentRaw) > 0 {
			_ = json.Unmarshal(assignmentRaw, &task.Assignment)
		}
		if len(structureRaw) > 0 {
			_ = json.Unmarshal(structureRaw, &task.Structure)
		}
		if len(optionsRaw) > 0 {
			_ = json.Unmarshal(optionsRaw, &task.Options)
		}
		if len(truthRaw) > 0 {
			_ = json.Unmarshal(truthRaw, &task.TruthTable)
		}
		if len(equivRaw) > 0 {
			_ = json.Unmarshal(equivRaw, &task.EquivalenceTable)
		}

		tasks = append(tasks, task)
	}

	return tasks, rows.Err()
}

func (r *AdminRepository) DeleteTask(taskID string) error {
	_, err := r.DB.Exec(`DELETE FROM tasks WHERE id = $1`, taskID)
	return err
}

func (r *AdminRepository) AddTask(task models.Task) error {
	assignmentJSON, _ := json.Marshal(task.Assignment)
	structureJSON, _ := json.Marshal(task.Structure)
	optionsJSON, _ := json.Marshal(task.Options)
	truthTableJSON, _ := json.Marshal(task.TruthTable)
	equivTableJSON, _ := json.Marshal(task.EquivalenceTable)

	_, err := r.DB.Exec(`
		INSERT INTO tasks (
			id, logic_type, task_type, difficulty, points, question_text,
			formula, formula_left, formula_right,
			assignment_json, structure_json, options_json,
			correct_answer, explanation, truth_table_json, equivalence_table_json
		)
		VALUES (
			$1,$2,$3,$4,$5,$6,
			$7,$8,$9,
			$10,$11,$12,
			$13,$14,$15,$16
		)
	`,
		task.ID, task.LogicType, task.TaskType, task.Difficulty, task.Points, task.QuestionText,
		task.Formula, task.FormulaLeft, task.FormulaRight,
		nullIfEmptyJSON(assignmentJSON), nullIfEmptyJSON(structureJSON), optionsJSON,
		task.CorrectAnswer, task.Explanation, nullIfEmptyJSON(truthTableJSON), nullIfEmptyJSON(equivTableJSON),
	)

	return err
}

func (r *AdminRepository) ListUsers() ([]struct {
	ID       int
	Username string
}, error) {
	rows, err := r.DB.Query(`
		SELECT id, username
		FROM users
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []struct {
		ID       int
		Username string
	}

	for rows.Next() {
		var u struct {
			ID       int
			Username string
		}
		if err := rows.Scan(&u.ID, &u.Username); err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, rows.Err()
}

func (r *AdminRepository) DeleteUser(userID int) error {
	_, err := r.DB.Exec(`DELETE FROM users WHERE id = $1`, userID)
	return err
}

func (r *AdminRepository) ResetPassword(userID int, newPassword string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = r.DB.Exec(`
		UPDATE users
		SET password_hash = $1
		WHERE id = $2
	`, string(hash), userID)
	return err
}

func (r *AdminRepository) GetEasiestTask() (*TaskPerformanceRow, error) {
	row := r.DB.QueryRow(`
		SELECT
			ta.task_id,
			AVG(CASE WHEN ta.is_correct THEN 1.0 ELSE 0.0 END) AS correct_rate,
			COUNT(*) AS attempt_count
		FROM task_attempts ta
		GROUP BY ta.task_id
		HAVING COUNT(*) > 0
		ORDER BY correct_rate DESC, attempt_count DESC
		LIMIT 1
	`)

	var result TaskPerformanceRow
	if err := row.Scan(&result.TaskID, &result.CorrectRate, &result.AttemptCount); err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *AdminRepository) GetHardestTask() (*TaskPerformanceRow, error) {
	row := r.DB.QueryRow(`
		SELECT
			ta.task_id,
			AVG(CASE WHEN ta.is_correct THEN 1.0 ELSE 0.0 END) AS correct_rate,
			COUNT(*) AS attempt_count
		FROM task_attempts ta
		GROUP BY ta.task_id
		HAVING COUNT(*) > 0
		ORDER BY correct_rate ASC, attempt_count DESC
		LIMIT 1
	`)

	var result TaskPerformanceRow
	if err := row.Scan(&result.TaskID, &result.CorrectRate, &result.AttemptCount); err != nil {
		return nil, err
	}
	return &result, nil
}

func percent(rate float64) string {
	return fmt.Sprintf("%.0f%%", rate*100)
}