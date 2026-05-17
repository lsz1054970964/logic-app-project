package tests

import (
	"logicquiz/generator/logic/prop"
	"testing"
)

func TestTruthTableRows(t *testing.T) {

	f := prop.And{
		Left:  prop.Var{Name: "p"},
		Right: prop.Var{Name: "q"},
	}

	table := prop.TruthTable(f)

	if len(table) != 4 {
		t.Errorf("expected 4 rows, got %d", len(table))
	}
}