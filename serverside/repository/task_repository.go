package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"logicquiz/serverside/models"
	"logicquiz/serverside/storage"
)

type TaskRepository struct {
	DB *sql.DB
}

func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{DB: db}
}

func (r *TaskRepository) SeedTasks(tasks []models.Task) error {
	for _, task := range tasks {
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
			ON CONFLICT (id) DO NOTHING
		`,
			task.ID, task.LogicType, task.TaskType, task.Difficulty, task.Points, task.QuestionText,
			task.Formula, task.FormulaLeft, task.FormulaRight,
			nullIfEmptyJSON(assignmentJSON), nullIfEmptyJSON(structureJSON), optionsJSON,
			task.CorrectAnswer, task.Explanation, nullIfEmptyJSON(truthTableJSON), nullIfEmptyJSON(equivTableJSON),
		)
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *TaskRepository) Query(q storage.TaskQuery) ([]models.Task, error) {
	sqlQuery := `
		SELECT
			t.id, t.logic_type, t.task_type, t.difficulty, t.points, t.question_text,
			t.formula, t.formula_left, t.formula_right,
			t.assignment_json, t.structure_json, t.options_json,
			t.correct_answer, t.explanation, t.truth_table_json, t.equivalence_table_json
		FROM tasks t
		WHERE 1=1
	`
	args := []interface{}{}
	argPos := 1

	if q.Mode != "" && q.Mode != "mixed" {
		sqlQuery += " AND t.logic_type = $" + itoa(argPos)
		args = append(args, q.Mode)
		argPos++
	}

	if q.Difficulty != "" {
		sqlQuery += " AND t.difficulty = $" + itoa(argPos)
		args = append(args, q.Difficulty)
		argPos++
	}

	if q.TaskType != "" {
		sqlQuery += " AND t.task_type = $" + itoa(argPos)
		args = append(args, q.TaskType)
		argPos++
	}

	if q.ExcludeCompleted && q.UserID != nil {
		sqlQuery += `
			AND NOT EXISTS (
				SELECT 1
				FROM user_progress up
				WHERE up.task_id = t.id
				  AND up.user_id = $` + itoa(argPos) + `
				  AND up.solved = true
			)
		`
		args = append(args, *q.UserID)
		argPos++
	}

	sqlQuery += " ORDER BY t.id"

	if q.Limit > 0 {
		sqlQuery += " LIMIT $" + itoa(argPos)
		args = append(args, q.Limit)
	}

	rows, err := r.DB.Query(sqlQuery, args...)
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

func nullIfEmptyJSON(b []byte) interface{} {
	if string(b) == "null" || string(b) == "{}" || string(b) == "[]" || len(b) == 0 {
		return nil
	}
	return b
}

func itoa(n int) string {
	return fmt.Sprintf("%d", n)
}