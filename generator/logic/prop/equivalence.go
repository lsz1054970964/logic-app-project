package prop

// Equivalent checks whether two propositional formulas
// are logically equivalent under all truth assignments.
func Equivalent(a Expr, b Expr) bool {
	// collect variables from both formulas
	varsMap := mergeVars(a.Vars(), b.Vars())

	vars := make([]string, 0, len(varsMap))
	for v := range varsMap {
		vars = append(vars, v)
	}

	// generate all assignments
	assignments := GenerateAssignments(vars)

	// evaluate both formulas under every assignment
	for _, asg := range assignments {
		if a.Eval(asg) != b.Eval(asg) {
			return false
		}
	}
	return true
}