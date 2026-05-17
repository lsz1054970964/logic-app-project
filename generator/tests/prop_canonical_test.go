package tests

import (
	"logicquiz/generator/logic/prop"
	"testing"
)

func TestCanonicalAndCommutative(t *testing.T) {
	f1 := prop.And{
		Left:  prop.Var{Name: "p"},
		Right: prop.Var{Name: "q"},
	}

	f2 := prop.And{
		Left:  prop.Var{Name: "q"},
		Right: prop.Var{Name: "p"},
	}

	if f1.Canonical() != f2.Canonical() {
		t.Errorf("expected canonical forms to match, got %s and %s", f1.Canonical(), f2.Canonical())
	}
}

func TestCanonicalImpliesNotCommutative(t *testing.T) {
	f1 := prop.Implies{
		Left:  prop.Var{Name: "p"},
		Right: prop.Var{Name: "q"},
	}

	f2 := prop.Implies{
		Left:  prop.Var{Name: "q"},
		Right: prop.Var{Name: "p"},
	}

	if f1.Canonical() == f2.Canonical() {
		t.Errorf("expected implication canonical forms to differ, but both were %s", f1.Canonical())
	}
}