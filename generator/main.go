package main

import (
	"fmt"
	"math/rand"
	"time"

	"logicquiz/generator/logic/fol"
	"logicquiz/generator/logic/prop"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	var tasks []interface{}

	/* -----------------------------
	   1. Propositional truth tasks
	   50 total = 15 easy, 20 medium, 15 hard
	   ----------------------------- */

	fmt.Println("Generating propositional truth-evaluation tasks...")

	truthLevels := []struct {
		diff  prop.Difficulty
		count int
	}{
		{prop.Easy, 15},
		{prop.Medium, 20},
		{prop.Hard, 15},
	}

	truthID := 0
	seenPropTruth := map[string]bool{}

	for _, lvl := range truthLevels {
		generated := 0; 
		attempts := 0
		for generated < lvl.count && attempts < 5000 {
    		attempts++ 
			expr := prop.GenerateFormula(lvl.diff)

			assignment := prop.RandomAssignment(expr)

			key := expr.Canonical() + fmt.Sprintf("%v", assignment)
			if seenPropTruth[key] {
				continue
			}
			seenPropTruth[key] = true

			task := prop.BuildTruthEvaluationTask(
				fmt.Sprintf("prop_truth_%d", truthID),
				lvl.diff,
				expr,
				assignment,
			)

			tasks = append(tasks, task)
			generated++
			truthID++
		}
		if generated < lvl.count {
    		panic("generator could not produce enough propositional truth tasks")
		}
	}

	/* -----------------------------
	   2. Propositional equivalence tasks
	   50 total = 15 easy, 20 medium, 15 hard
	   ----------------------------- */

	fmt.Println("Generating propositional equivalence tasks...")

	equivLevels := []struct {
		diff  prop.Difficulty
		count int
	}{
		{prop.Easy, 15},
		{prop.Medium, 20},
		{prop.Hard, 15},
	}

	equivID := 0
	seenPropEquiv := map[string]bool{}

	for _, lvl := range equivLevels {
		generated := 0; 
		attempts := 0
		for generated < lvl.count && attempts < 8000 {
    		attempts++ 
			left := prop.GenerateFormula(lvl.diff)
			right := prop.GenerateFormula(lvl.diff)

			leftKey := left.Canonical()
			rightKey := right.Canonical()

			if leftKey > rightKey {
				leftKey, rightKey = rightKey, leftKey
			}

			key := leftKey + "::" + rightKey
			if seenPropEquiv[key] {
				continue
			}
			seenPropEquiv[key] = true

			task := prop.BuildEquivalenceTask(
				fmt.Sprintf("prop_equiv_%d", equivID),
				lvl.diff,
				left,
				right,
			)

			tasks = append(tasks, task)
			generated++
			equivID++
		}
		if generated < lvl.count {
    		panic("generator could not produce enough propositional truth tasks")
		}
	}

	/* -----------------------------
	   3. FOL model-checking tasks
	   100 total = 30 easy, 40 medium, 30 hard
	   ----------------------------- */

	fmt.Println("Generating FOL model-checking tasks...")

	folLevels := []struct {
		diff  string
		count int
	}{
		{"easy", 30},
		{"medium", 40},
		{"hard", 30},
	}

	folID := 0
	seenFOL := map[string]bool{}

	for _, lvl := range folLevels {
		generated := 0; 
		attempts := 0
		for generated < lvl.count && attempts < 5000 {
    		attempts++ 
			structure := fol.RandomStructure()
			formula := fol.RandomFormula(lvl.diff)

			// structureData := fol.ToStructureData(structure)
			key := fol.Canonical(formula) + "::" + fol.CanonicalStructure(structure)

			if seenFOL[key] {
				continue
			}
			seenFOL[key] = true

			task := fol.BuildModelCheckingTask(
				fmt.Sprintf("fol_%d", folID),
				lvl.diff,
				structure,
				formula,
			)

			tasks = append(tasks, task)
			generated++
			folID++
		}
		if generated < lvl.count {
    		panic("generator could not produce enough propositional truth tasks")
		}
	}

	fmt.Println("Total tasks generated:", len(tasks))
	
	ValidateTasks(tasks)
	ValidateCorrectness(tasks)

	err := WriteJSON("tasks.json", tasks)
	if err != nil {
		panic(err)
	}

	fmt.Println("Dataset exported successfully.")
}