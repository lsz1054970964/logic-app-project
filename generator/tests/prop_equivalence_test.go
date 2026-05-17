package tests

import (
	"logicquiz/generator/logic/prop"
	"testing"
)

func TestEquivalent(t *testing.T) {

	left := prop.Implies{
		Left:  prop.Var{Name: "p"},
		Right: prop.Var{Name: "q"},
	}

	right := prop.Or{
		Left: prop.Not{X: prop.Var{Name: "p"}},
		Right: prop.Var{Name: "q"},
	}

	if !prop.Equivalent(left, right) {
		t.Error("expected formulas to be equivalent")
	}
}

func TestNotEquivalent(t *testing.T) {

	left := prop.And{
		Left:  prop.Var{Name: "p"},
		Right: prop.Var{Name: "q"},
	}

	right := prop.Or{
		Left:  prop.Var{Name: "p"},
		Right: prop.Var{Name: "q"},
	}

	if prop.Equivalent(left, right) {
		t.Error("expected formulas to be different")
	}
}