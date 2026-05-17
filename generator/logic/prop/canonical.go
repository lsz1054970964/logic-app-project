package prop

import "fmt"

// helper function to make operands ordered lexicographically
func minString(a, b string) (string, string) {
	if a <= b {
		return a, b
	}
	return b, a
}

func (v Var) Canonical() string {
	return v.Name
}

func (n Not) Canonical() string {
	return fmt.Sprintf("NOT(%s)", n.X.Canonical())
}

// (p ∧ q) and (p ∧ q) exactly
func (a And) Canonical() string {
	left := a.Left.Canonical()
	right := a.Right.Canonical()

	// Normalize commutative operator
	left, right = minString(left, right)

	return fmt.Sprintf("AND(%s,%s)", left, right)
}

// (p ∨ q) and (p ∨ q) exactly
func (o Or) Canonical() string {
	left := o.Left.Canonical()
	right := o.Right.Canonical()

	// Normalize commutative operator
	left, right = minString(left, right)

	return fmt.Sprintf("OR(%s,%s)", left, right)
}

// (p → q) is different from (q → p)
func (i Implies) Canonical() string {
	return fmt.Sprintf("IMPLIES(%s,%s)", i.Left.Canonical(), i.Right.Canonical())
}

// (p ↔ q) and (q ↔ p) exactly
func (i Iff) Canonical() string {
	left := i.Left.Canonical()
	right := i.Right.Canonical()

	// Normalize commutative operator
	left, right = minString(left, right)

	return fmt.Sprintf("IFF(%s,%s)", left, right)
}