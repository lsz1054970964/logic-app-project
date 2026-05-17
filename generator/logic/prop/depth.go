package prop

func (v Var) Depth() int {
	return 1
}
// Depth to restrict the size of generated formulas 
func (n Not) Depth() int {
	return 1 + n.X.Depth()
}

func (a And) Depth() int {
	return 1 + max(a.Left.Depth(), a.Right.Depth())
}

func (o Or) Depth() int {
	return 1 + max(o.Left.Depth(), o.Right.Depth())
}

func (i Implies) Depth() int {
	return 1 + max(i.Left.Depth(), i.Right.Depth())
}

func (i Iff) Depth() int {
	return 1 + max(i.Left.Depth(), i.Right.Depth())
}