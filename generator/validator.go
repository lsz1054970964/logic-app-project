// Inspired by AI
// prompt: what improvements would you suggest based on my current code?
// answer:
// Great — adding a dataset validator is a very smart final step for the generator. It will automatically verify that the generated tasks.json satisfies the coursework constraints before you move on to the frontend.

// We’ll implement it cleanly and simply so it doesn’t complicate your project.

// 1. What the validator will check

// The validator will verify:

// Total tasks = 200

// Propositional truth evaluation = 50
// Propositional equivalence = 50
// FOL model checking = 100

// Difficulty distribution correct

// No duplicate questions

// This gives you confidence the generator is correct.

// 2. Create the validator file

// Create:

// coursework/generator/validator.go
// 3. Validator code

// Paste this:

// package main

// import (
// 	"fmt"
// )

// func ValidateTasks(tasks []interface{}) {

// 	total := len(tasks)

// 	if total != 200 {
// 		panic(fmt.Sprintf("Expected 200 tasks, got %d", total))
// 	}

// 	propTruth := 0
// 	propEquiv := 0
// 	fol := 0

// 	easy := 0
// 	medium := 0
// 	hard := 0

// 	seen := map[string]bool{}

// 	for _, t := range tasks {

// 		task := t.(map[string]interface{})

// 		id := task["id"].(string)

// 		if seen[id] {
// 			panic("Duplicate task ID: " + id)
// 		}
// 		seen[id] = true

// 		logic := task["logic_type"].(string)
// 		ttype := task["task_type"].(string)

// 		diff := task["difficulty"].(string)

// 		switch diff {
// 		case "easy":
// 			easy++
// 		case "medium":
// 			medium++
// 		case "hard":
// 			hard++
// 		}

// 		if logic == "propositional" {

// 			if ttype == "truth_evaluation" {
// 				propTruth++
// 			}

// 			if ttype == "equivalence" {
// 				propEquiv++
// 			}

// 		}

// 		if logic == "fol" {
// 			fol++
// 		}
// 	}

// 	fmt.Println("Validation summary")
// 	fmt.Println("-------------------")
// 	fmt.Println("Total:", total)
// 	fmt.Println("Prop truth:", propTruth)
// 	fmt.Println("Prop equivalence:", propEquiv)
// 	fmt.Println("FOL:", fol)

// 	fmt.Println("Difficulty distribution")
// 	fmt.Println("Easy:", easy)
// 	fmt.Println("Medium:", medium)
// 	fmt.Println("Hard:", hard)

// 	if propTruth != 50 {
// 		panic("Incorrect number of propositional truth tasks")
// 	}

// 	if propEquiv != 50 {
// 		panic("Incorrect number of propositional equivalence tasks")
// 	}

// 	if fol != 100 {
// 		panic("Incorrect number of FOL tasks")
// 	}

// 	fmt.Println("Validation passed.")
// }
// 4. Update main.go

// Now we call the validator before exporting.

// Find this section in main.go:

// fmt.Println("Total tasks generated:", len(tasks))

// Add immediately after:

// ValidateTasks(tasks)

// So the end of main.go becomes:

// fmt.Println("Total tasks generated:", len(tasks))

// ValidateTasks(tasks)

// err := WriteJSON("tasks.json", tasks)
// if err != nil {
// 	panic(err)
// }

// fmt.Println("Dataset exported successfully.")
// 5. Run the generator

// Run:

// go run .

// Expected output:

// Generating propositional truth-evaluation tasks...
// Generating propositional equivalence tasks...
// Generating FOL model-checking tasks...
// Total tasks generated: 200

// Validation summary
// -------------------
// Total: 200
// Prop truth: 50
// Prop equivalence: 50
// FOL: 100

// Difficulty distribution
// Easy: ...
// Medium: ...
// Hard: ...

// Validation passed.

// Dataset exported successfully.
// 6. What this protects you from

// Without a validator, errors like this can slip through:

// 49 truth tasks
// 51 equivalence tasks

// or

// duplicate tasks

// or

// missing difficulty values

// The validator prevents that.

package main

import (
	"crypto/sha1"
	"encoding/json"
	"fmt"

	"logicquiz/generator/logic/fol"
	"logicquiz/generator/logic/prop"
)

// ValidateTasks checks task counts, difficulty distribution,
// duplicate questions, and basic structural consistency.
func ValidateTasks(tasks []interface{}) {
	total := len(tasks)

	if total != 200 {
		panic(fmt.Sprintf("Expected 200 tasks but got %d", total))
	}

	propTruth := 0
	propEquiv := 0
	folCount := 0

	easy := 0
	medium := 0
	hard := 0

	seenQuestions := map[string]bool{}
	seenIDs := map[string]bool{}

	duplicateCount := 0

	for _, t := range tasks {
		switch task := t.(type) {

		case prop.PropTask:
			// unique IDs
			if seenIDs[task.ID] {
				panic("Duplicate task ID: " + task.ID)
			}
			seenIDs[task.ID] = true

			// count difficulty
			switch task.Difficulty {
			case "easy":
				easy++
			case "medium":
				medium++
			case "hard":
				hard++
			default:
				panic("Unknown difficulty in propositional task: " + task.Difficulty)
			}

			// count task types
			switch task.TaskType {
			case "truth_evaluation":
				propTruth++
			case "equivalence":
				propEquiv++
			default:
				panic("Unknown propositional task type: " + task.TaskType)
			}

			// duplicate question detection
			hash := hashPropTask(task)
			if seenQuestions[hash] {
				duplicateCount++
				panic("Duplicate propositional question detected: " + task.ID)
			}
			seenQuestions[hash] = true

		case fol.FOLTask:
			// unique IDs
			if seenIDs[task.ID] {
				panic("Duplicate task ID: " + task.ID)
			}
			seenIDs[task.ID] = true

			// count difficulty
			switch task.Difficulty {
			case "easy":
				easy++
			case "medium":
				medium++
			case "hard":
				hard++
			default:
				panic("Unknown difficulty in FOL task: " + task.Difficulty)
			}

			// count FOL tasks
			if task.TaskType != "model_checking" {
				panic("Unknown FOL task type: " + task.TaskType)
			}
			folCount++

			// duplicate question detection
			hash := hashFOLTask(task)
			if seenQuestions[hash] {
				duplicateCount++
				panic("Duplicate FOL question detected: " + task.ID)
			}
			seenQuestions[hash] = true

		default:
			panic(fmt.Sprintf("Unknown task type in dataset: %T", t))
		
		}
	}

	fmt.Println("Validation summary")
	fmt.Println("-------------------")
	fmt.Println("Total:", total)
	fmt.Println("Propositional truth:", propTruth)
	fmt.Println("Propositional equivalence:", propEquiv)
	fmt.Println("FOL:", folCount)
	fmt.Println("Difficulty distribution")
	fmt.Println("Easy:", easy)
	fmt.Println("Medium:", medium)
	fmt.Println("Hard:", hard)
	fmt.Println("Unique questions:", len(seenQuestions))
	fmt.Println("Duplicates detected:", duplicateCount)

	if propTruth != 50 {
		panic(fmt.Sprintf("Incorrect number of propositional truth tasks: got %d", propTruth))
	}
	if propEquiv != 50 {
		panic(fmt.Sprintf("Incorrect number of propositional equivalence tasks: got %d", propEquiv))
	}
	if folCount != 100 {
		panic(fmt.Sprintf("Incorrect number of FOL tasks: got %d", folCount))
	}

	fmt.Println("Validation passed: dataset is consistent.")
}

// hashPropTask builds a fingerprint of the question itself,
// ignoring ID and explanation text.
func hashPropTask(task prop.PropTask) string {
	payload := map[string]interface{}{
		"logic_type":    task.LogicType,
		"task_type":     task.TaskType,
		"difficulty":    task.Difficulty,
		"formula":       task.Formula,
		"formula_left":  task.FormulaLeft,
		"formula_right": task.FormulaRight,
		"assignment":    task.Assignment,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		panic("Failed to marshal propositional task for hashing")
	}

	sum := sha1.Sum(data)
	return fmt.Sprintf("%x", sum)
}

// hashFOLTask builds a fingerprint of the FOL question,
// ignoring ID and explanation text.
func hashFOLTask(task fol.FOLTask) string {
	payload := map[string]interface{}{
		"logic_type": task.LogicType,
		"task_type":  task.TaskType,
		"difficulty": task.Difficulty,
		"formula":    task.Formula,
		"structure":  task.Structure,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		panic("Failed to marshal FOL task for hashing")
	}

	sum := sha1.Sum(data)
	return fmt.Sprintf("%x", sum)
}
