package tests

import (
	"logicquiz/generator/logic/prop"
	"testing"
)

func TestEvaluation(t *testing.T) {

	f := prop.And{
		Left:  prop.Var{Name: "p"},
		Right: prop.Var{Name: "q"},
	}

	a := map[string]bool{
		"p": true,
		"q": false,
	}

	result := f.Eval(a)

	if result != false {
		t.Error("Expected false but got true")
	}
}