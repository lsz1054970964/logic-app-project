package prop

// IsTrivial returns true if the formula itself is trivial
// or if it contains a trivial subformula anywhere inside.
func IsTrivial(e Expr) bool {
	switch v := e.(type) {

	case Var:
		return false

	case Not:
		// direct trivial pattern: double negation
		if _, ok := v.X.(Not); ok {
			return true
		}
		// recursively inspect child
		return IsTrivial(v.X)

	case And:
		// direct trivial pattern: p ∧ p
		if v.Left.Canonical() == v.Right.Canonical() {
			return true
		}
		// recursively inspect children
		return IsTrivial(v.Left) || IsTrivial(v.Right)

	case Or:
		// direct trivial pattern: p ∨ p
		if v.Left.Canonical() == v.Right.Canonical() {
			return true
		}
		return IsTrivial(v.Left) || IsTrivial(v.Right)

	case Implies:
		// direct trivial pattern: p → p
		if v.Left.Canonical() == v.Right.Canonical() {
			return true
		}
		return IsTrivial(v.Left) || IsTrivial(v.Right)

	case Iff:
		// direct trivial pattern: p ↔ p
		if v.Left.Canonical() == v.Right.Canonical() {
			return true
		}
		return IsTrivial(v.Left) || IsTrivial(v.Right)
	}

	return false
}