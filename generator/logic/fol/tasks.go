package fol

// FOLTask represents a model-checking task for restricted first-order logic.
type FOLTask struct {
	ID            string        `json:"id"`
	LogicType     string        `json:"logic_type"`
	TaskType      string        `json:"task_type"`
	Difficulty 	  string 		`json:"difficulty"`
	Points        int           `json:"points"`
	QuestionText  string        `json:"question_text"`
	Formula       string        `json:"formula"`
	Structure     StructureData `json:"structure"`
	Options       []string      `json:"options"`
	CorrectAnswer string        `json:"correct_answer"`
	Explanation   string        `json:"explanation"`
	
}

// BuildModelCheckingTask creates a FOL model-checking quiz task.
func BuildModelCheckingTask(id string, difficulty string, s Structure, e Expr) FOLTask {
	value := Eval(s, e, map[string]string{})

	answer := "False"
	if value {
		answer = "True"
	}

	return FOLTask{
		ID:            id,
		LogicType:     "fol",
		TaskType:      "model_checking",
		Difficulty:    difficulty,
		Points:        2,
		QuestionText:  "Is the formula true in the given structure?",
		Formula:       String(e),
		Structure:     ToStructureData(s),
		Options:       []string{"True", "False"},
		CorrectAnswer: answer,
		Explanation: ExplainEvaluation(s, e),
	}
}