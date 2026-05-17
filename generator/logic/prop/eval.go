// This file implements the semantic evaluation of propositional
// logic formulas.

package prop

func (v Var) Eval(a map[string]bool) bool {
	return a[v.Name]
}

func (n Not) Eval(a map[string]bool) bool {
	return !n.X.Eval(a)
}

func (a1 And) Eval(a map[string]bool) bool {
	return a1.Left.Eval(a) && a1.Right.Eval(a)
}

func (o Or) Eval(a map[string]bool) bool {
	return o.Left.Eval(a) || o.Right.Eval(a)
}

func (i Implies) Eval(a map[string]bool) bool {
	return !i.Left.Eval(a) || i.Right.Eval(a)
}

func (i Iff) Eval(a map[string]bool) bool {
	return i.Left.Eval(a) == i.Right.Eval(a)
}