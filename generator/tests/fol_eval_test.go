package tests

import (
	"logicquiz/generator/logic/fol"
	"testing"
)

func TestForAllFalse(t *testing.T) {

	s := fol.Structure{
		Domain: []string{"a", "b", "c"},
		Unary: map[string]map[string]bool{
			"P": {
				"a": true,
				"b": false,
				"c": true,
			},
		},
	}

	formula := fol.ForAll{
		Var: fol.Variable{Name: "x"},
		Body: fol.Predicate{
			Name: "P",
			Args: []fol.Variable{{Name: "x"}},
		},
	}

	env := map[string]string{}

	if fol.Eval(s, formula, env) {
		t.Error("Expected ∀x P(x) to be false")
	}
}

func TestExistsTrue(t *testing.T) {

	s := fol.Structure{
		Domain: []string{"a", "b", "c"},
		Unary: map[string]map[string]bool{
			"P": {
				"a": true,
				"b": false,
				"c": false,
			},
		},
	}

	formula := fol.Exists{
		Var: fol.Variable{Name: "x"},
		Body: fol.Predicate{
			Name: "P",
			Args: []fol.Variable{{Name: "x"}},
		},
	}

	env := map[string]string{}

	if !fol.Eval(s, formula, env) {
		t.Error("Expected ∃x P(x) to be true")
	}
}