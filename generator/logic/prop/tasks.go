package prop

// PropTask represents a quiz task for propositional logic.
type PropTask struct {
	ID            string            `json:"id"`
	LogicType     string            `json:"logic_type"`
	TaskType      string            `json:"task_type"`
	Difficulty    string            `json:"difficulty"`
	Points        int               `json:"points"`
	QuestionText  string            `json:"question_text"`
	Formula       string            `json:"formula,omitempty"`
	FormulaLeft   string            `json:"formula_left,omitempty"`
	FormulaRight  string            `json:"formula_right,omitempty"`
	Assignment    map[string]bool   `json:"assignment,omitempty"`
	Options       []string          `json:"options"`
	CorrectAnswer string            `json:"correct_answer"`
	Explanation   string            `json:"explanation"`
	TruthTable    []TruthRow 		`json:"truth_table,omitempty"`
	EquivTable	  []EquivTruthRow 	`json:"equivalence_table,omitempty"`
}

// BuildTruthEvaluationTask creates a truth-evaluation quiz task.
func BuildTruthEvaluationTask(id string, difficulty Difficulty, e Expr, assignment map[string]bool) PropTask{
	value := e.Eval(assignment)
	table := TruthTable(e)

	answer := "False"
	if value {
		answer = "True"
	}

	return PropTask{
		ID:            id,
		LogicType:     "propositional",
		TaskType:      "truth_evaluation",
		Difficulty:    DifficultyString(difficulty),
		Points:        3,
		QuestionText:  "Evaluate the formula under the given assignment.",
		Formula:       e.String(),
		Assignment:    assignment,
		Options:       []string{"True", "False"},
		CorrectAnswer: answer,
		Explanation:   "The formula is evaluated recursively under the given truth assignment.",
		TruthTable: table,
	}
}

// BuildEquivalenceTask creates an equivalence quiz task.
func BuildEquivalenceTask(id string, difficulty Difficulty, left Expr, right Expr) PropTask {
	answer := "False"
	table := EquivalenceTable(left, right)

	if Equivalent(left, right) {
		answer = "True"
	}

	return PropTask{
		ID:            id,
		LogicType:     "propositional",
		TaskType:      "equivalence",
		Difficulty:    DifficultyString(difficulty),
		Points:        3,
		QuestionText:  "Are the following two formulas logically equivalent?",
		FormulaLeft:   left.String(),
		FormulaRight:  right.String(),
		Options:       []string{"True", "False"},
		CorrectAnswer: answer,
		Explanation:   "Two formulas are equivalent if they have the same truth value under every assignment.",
		EquivTable:    table,
	}
}