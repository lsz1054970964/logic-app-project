package fol

func copyEnv(env map[string]string) map[string]string {

	newEnv := make(map[string]string)

	for k, v := range env {
		newEnv[k] = v
	}

	return newEnv
}

// Eval evaluates a formula in a given structure with a variable assignment.
func Eval(s Structure, e Expr, env map[string]string) bool {

	switch v := e.(type) {

	case Predicate:

		// unary predicate
		if len(v.Args) == 1 {
			arg := env[v.Args[0].Name]

			return s.Unary[v.Name][arg]
		}

		// binary predicate
		if len(v.Args) == 2 {

			a := env[v.Args[0].Name]
			b := env[v.Args[1].Name]

			return s.Binary[v.Name][[2]string{a, b}]
		}

	case Not:
		return !Eval(s, v.X, env)

	case And:
		return Eval(s, v.Left, env) && Eval(s, v.Right, env)

	case Or:
		return Eval(s, v.Left, env) || Eval(s, v.Right, env)

	case Implies:
		return !Eval(s, v.Left, env) || Eval(s, v.Right, env)

	case ForAll:

		for _, d := range s.Domain {

			newEnv := copyEnv(env)
			newEnv[v.Var.Name] = d

			if !Eval(s, v.Body, newEnv) {
				return false
			}
		}

		return true

	case Exists:

		for _, d := range s.Domain {

			newEnv := copyEnv(env)
			newEnv[v.Var.Name] = d

			if Eval(s, v.Body, newEnv) {
				return true
			}
		}

		return false
	}

	return false
}