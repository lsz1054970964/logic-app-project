// This file collects the variables that appear in a propositional formula.

package prop

func mergeVars(a, b map[string]bool) map[string]bool {
	result := map[string]bool{}

	for k := range a {
		result[k] = true
	}

	for k := range b {
		result[k] = true
	}

	return result
}

func (v Var) Vars() map[string]bool {
	return map[string]bool{
		v.Name: true,
	}
}

func (n Not) Vars() map[string]bool {
	return n.X.Vars()
}

func (a And) Vars() map[string]bool {
	return mergeVars(a.Left.Vars(), a.Right.Vars())
}

func (o Or) Vars() map[string]bool {
	return mergeVars(o.Left.Vars(), o.Right.Vars())
}

func (i Implies) Vars() map[string]bool {
	return mergeVars(i.Left.Vars(), i.Right.Vars())
}

func (i Iff) Vars() map[string]bool {
	return mergeVars(i.Left.Vars(), i.Right.Vars())
}