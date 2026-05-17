package models

type TaskAttemptSubmission struct {
	TaskID         string `json:"task_id"`
	SelectedAnswer string `json:"selected_answer"`
	IsCorrect      bool   `json:"is_correct"`
	
	// kept for day10 simplicity; later can be derived from db
	LogicType      string `json:"logic_type"`
	TaskType       string `json:"task_type"`
	Difficulty     string `json:"difficulty"`	
	CorrectAnswer  string `json:"correct_answer"`
	
}

type StatsSummary struct {
	TotalAttempts int `json:"total_submissions"`
	CorrectCount     int `json:"correct_count"`
	IncorrectCount   int `json:"incorrect_count"`
}