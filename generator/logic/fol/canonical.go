package fol

import "fmt"

// Canonical returns a canonical string representation
// where variable names are normalized.
func Canonical(e Expr) string {

	counter := 0
	env := map[string]string{}

	return canonicalRec(e, env, &counter)
}

func canonicalRec(e Expr, env map[string]string, counter *int) string {

	switch v := e.(type) {

	case Predicate:

		args := ""

		for i, a := range v.Args {

			name := a.Name

			if mapped, ok := env[name]; ok {
				name = mapped
			}

			if i > 0 {
				args += ","
			}

			args += name
		}

		return fmt.Sprintf("%s(%s)", v.Name, args)

	case Not:
		return "¬(" + canonicalRec(v.X, env, counter) + ")"

	case And:
		return "(" + canonicalRec(v.Left, env, counter) +
			"∧" + canonicalRec(v.Right, env, counter) + ")"

	case Or:
		return "(" + canonicalRec(v.Left, env, counter) +
			"∨" + canonicalRec(v.Right, env, counter) + ")"

	case Implies:
		return "(" + canonicalRec(v.Left, env, counter) +
			"→" + canonicalRec(v.Right, env, counter) + ")"

	case ForAll:

		newVar := fmt.Sprintf("v%d", *counter)
		*counter++

		newEnv := copyEnvStr(env)
		newEnv[v.Var.Name] = newVar

		return "∀" + newVar + "(" +
			canonicalRec(v.Body, newEnv, counter) + ")"

	case Exists:

		newVar := fmt.Sprintf("v%d", *counter)
		*counter++

		newEnv := copyEnvStr(env)
		newEnv[v.Var.Name] = newVar

		return "∃" + newVar + "(" +
			canonicalRec(v.Body, newEnv, counter) + ")"
	}

	return "UNKNOWN"
}

func copyEnvStr(m map[string]string) map[string]string {

	n := map[string]string{}

	for k, v := range m {
		n[k] = v
	}

	return n
}