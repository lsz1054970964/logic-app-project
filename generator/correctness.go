package main

import (
	"fmt"

	"logicquiz/generator/logic/fol"
	"logicquiz/generator/logic/prop"
)

// ValidateCorrectness checks that the stored correct answer
// is present in the options and that the logic type is valid.
func ValidateCorrectness(tasks []interface{}) {
	for _, t := range tasks {
		switch task := t.(type) {

		case prop.PropTask:
			if !answerInOptions(task.CorrectAnswer, task.Options) {
				panic(fmt.Sprintf("Correct answer not in options for task %s", task.ID))
			}
			if task.LogicType != "propositional" {
				panic(fmt.Sprintf("Invalid logic type for task %s: %s", task.ID, task.LogicType))
			}

		case fol.FOLTask:
			if !answerInOptions(task.CorrectAnswer, task.Options) {
				panic(fmt.Sprintf("Correct answer not in options for task %s", task.ID))
			}
			if task.LogicType != "fol" {
				panic(fmt.Sprintf("Invalid logic type for task %s: %s", task.ID, task.LogicType))
			}

		default:
			panic(fmt.Sprintf("Unknown task type in correctness check: %T", t))
		}
	}

	fmt.Println("Correctness check passed.")
}

func answerInOptions(answer string, options []string) bool {
	for _, opt := range options {
		if opt == answer {
			return true
		}
	}
	return false
}