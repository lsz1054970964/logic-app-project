// implements pretty-printing of propositional formulas.
//   ¬   Not
//   ∧   And
//   ∨   Or
//   →   Implies
//   ↔   Iff

package prop

import "fmt"

func (v Var) String() string {
	return v.Name
}

func (n Not) String() string {
	return fmt.Sprintf("¬(%s)", n.X.String())
}

func (a And) String() string {
	return fmt.Sprintf("(%s ∧ %s)", a.Left.String(), a.Right.String())
}

func (o Or) String() string {
	return fmt.Sprintf("(%s ∨ %s)", o.Left.String(), o.Right.String())
}

func (i Implies) String() string {
	return fmt.Sprintf("(%s → %s)", i.Left.String(), i.Right.String())
}

func (i Iff) String() string {
	return fmt.Sprintf("(%s ↔ %s)", i.Left.String(), i.Right.String())
}