package tests

import (
	"logicquiz/generator/logic/prop"
	"testing"
)

func TestDirectTrivialAnd(t *testing.T) {
	f := prop.And{
		Left:  prop.Var{Name: "p"},
		Right: prop.Var{Name: "p"},
	}

	if !prop.IsTrivial(f) {
		t.Error("expected p ∧ p to be trivial")
	}
}

func TestNestedTrivialAnd(t *testing.T) {
	f := prop.And{
		Left: prop.Var{Name: "r"},
		Right: prop.And{
			Left:  prop.Var{Name: "p"},
			Right: prop.Var{Name: "p"},
		},
	}

	if !prop.IsTrivial(f) {
		t.Error("expected r ∧ (p ∧ p) to be trivial because of nested p ∧ p")
	}
}

func TestNestedTrivialImplies(t *testing.T) {
	f := prop.Implies{
		Left: prop.Or{
			Left:  prop.Var{Name: "r"},
			Right: prop.Var{Name: "q"},
		},
		Right: prop.Implies{
			Left:  prop.Var{Name: "r"},
			Right: prop.Var{Name: "r"},
		},
	}

	if !prop.IsTrivial(f) {
		t.Error("expected (r ∨ q) → (r → r) to be trivial because of nested r → r")
	}
}

func TestNonTrivialFormula(t *testing.T) {
	f := prop.Implies{
		Left: prop.And{
			Left:  prop.Var{Name: "p"},
			Right: prop.Var{Name: "q"},
		},
		Right: prop.Var{Name: "r"},
	}

	if prop.IsTrivial(f) {
		t.Error("expected (p ∧ q) → r to be non-trivial")
	}
}