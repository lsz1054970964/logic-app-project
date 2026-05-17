package prop

import (
	"math/rand"
	"sort"
)

// TruthRow represents one row of a truth table
type TruthRow struct {
	Assignment map[string]bool `json:"assignment"`
	Value      bool            `json:"value"`
}

// EquivTruthRow represents one row of a comparison truth table
type EquivTruthRow struct {
	Assignment map[string]bool `json:"assignment"`
	LeftValue  bool            `json:"left_value"`
	RightValue bool            `json:"right_value"`
}

// SortedVars returns all variables appearing in a formula
// in alphabetical order (p,q,r,...).
func SortedVars(e Expr) []string {
	varsMap := e.Vars()
	vars := make([]string, 0, len(varsMap))
	for v := range varsMap {
		vars = append(vars, v)
	}
	sort.Strings(vars)
	return vars
}

// GenerateAssignments creates all possible truth assignments
// for a given set of variables.
func GenerateAssignments(vars []string) []map[string]bool {
	n := len(vars)
	total := 1 << n // 2^n assignments
	assignments := make([]map[string]bool, 0, total)

	for i := 0; i < total; i++ {
		a := make(map[string]bool)
		for j, v := range vars {
			// highest-order bit corresponds to vars[0]
			bit := (i >> (n - 1 - j)) & 1
			a[v] = bit == 1
		}
		assignments = append(assignments, a)
	}

	return assignments
}

// TruthTable computes the truth table of a formula.
func TruthTable(e Expr) []TruthRow {
	vars := SortedVars(e)
	assignments := GenerateAssignments(vars)

	rows := make([]TruthRow, 0, len(assignments))
	for _, a := range assignments {
		rows = append(rows, TruthRow{
			Assignment: a,
			Value:      e.Eval(a),
		})
	}
	return rows
}

// EquivalenceTable computes the comparison truth table of two formulas
func EquivalenceTable(a Expr, b Expr) []EquivTruthRow {

	varsMap := mergeVars(a.Vars(), b.Vars())

	vars := make([]string, 0, len(varsMap))
	for v := range varsMap {
		vars = append(vars, v)
	}

	sort.Strings(vars)

	assignments := GenerateAssignments(vars)

	rows := make([]EquivTruthRow, 0, len(assignments))

	for _, asg := range assignments {

		rows = append(rows, EquivTruthRow{
			Assignment: asg,
			LeftValue:  a.Eval(asg),
			RightValue: b.Eval(asg),
		})
	}

	return rows
}

// IsTautology returns true if the formula is true under every assignment.
func IsTautology(e Expr) bool {
	table := TruthTable(e)
	for _, row := range table {
		if !row.Value {
			return false
		}
	}
	return true
}

// IsContradiction returns true if the formula is false under every assignment.
func IsContradiction(e Expr) bool {
	table := TruthTable(e)
	for _, row := range table {
		if row.Value {
			return false
		}
	}
	return true
}

// RandomAssignment selects one random truth assignment for a formula.
func RandomAssignment(e Expr) map[string]bool {
	vars := SortedVars(e)
	assignments := GenerateAssignments(vars)
	return assignments[rand.Intn(len(assignments))]
}