package tests

import (
	"logicquiz/generator/logic/prop"
	"testing"
)

func TestVarsAndDepth(t *testing.T) {

	f := prop.Implies{
		Left: prop.And{
			Left:  prop.Var{Name: "p"},
			Right: prop.Var{Name: "q"},
		},
		Right: prop.Var{Name: "r"},
	}

	vars := f.Vars()

	if len(vars) != 3 {
		t.Error("Expected 3 variables")
	}

	if f.Depth() != 3 {
		t.Error("Depth calculation incorrect")
	}
}