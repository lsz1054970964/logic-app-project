package tests

import (
	"logicquiz/generator/logic/prop"
	"testing"
)

func TestTruthTask(t *testing.T) {
	diff := prop.Easy

	expr := prop.And{
		Left:  prop.Var{Name: "p"},
		Right: prop.Var{Name: "q"},
	}

	assign := map[string]bool{
		"p": true,
		"q": true,
	}

	task := prop.BuildTruthEvaluationTask("t1", diff, expr, assign)

	if task.CorrectAnswer != "True" {
		t.Error("expected true result")
	}
}