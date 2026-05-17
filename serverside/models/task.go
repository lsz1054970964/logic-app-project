package models

type Task struct {
	ID               string                 `json:"id"`
	LogicType        string                 `json:"logic_type"`
	TaskType         string                 `json:"task_type"`
	Difficulty       string                 `json:"difficulty"`
	Points           int                    `json:"points"`
	QuestionText     string                 `json:"question_text"`
	Formula          string                 `json:"formula,omitempty"`
	FormulaLeft      string                 `json:"formula_left,omitempty"`
	FormulaRight     string                 `json:"formula_right,omitempty"`
	Assignment       map[string]bool        `json:"assignment,omitempty"`
	Structure        map[string]interface{} `json:"structure,omitempty"`
	Options          []string               `json:"options"`
	CorrectAnswer    string                 `json:"correct_answer"`
	Explanation      string                 `json:"explanation"`
	TruthTable       []interface{}          `json:"truth_table,omitempty"`
	EquivalenceTable []interface{}          `json:"equivalence_table,omitempty"`
}