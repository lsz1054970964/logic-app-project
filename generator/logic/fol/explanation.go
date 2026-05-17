package fol

import "fmt"

// ExplainEvaluation produces a human-readable explanation
// of how the formula evaluates in the structure.
func ExplainEvaluation(s Structure, e Expr) string {

	switch v := e.(type) {

	case ForAll:

		text := fmt.Sprintf("Evaluate ∀%s.\n\n", v.Var.Name)

		for _, d := range s.Domain {

			env := map[string]string{v.Var.Name: d}

			value := Eval(s, v.Body, env)

			text += fmt.Sprintf("%s → %v\n", d, value)

			if !value {
				text += "\nSince one element makes the formula false, the universal statement is false."
				return text
			}
		}

		text += "\nAll elements satisfy the formula, so the universal statement is true."
		return text

	case Exists:

		text := fmt.Sprintf("Evaluate ∃%s.\n\n", v.Var.Name)

		for _, d := range s.Domain {

			env := map[string]string{v.Var.Name: d}

			value := Eval(s, v.Body, env)

			text += fmt.Sprintf("%s → %v\n", d, value)

			if value {
				text += "\nOne element satisfies the formula, so the existential statement is true."
				return text
			}
		}

		text += "\nNo element satisfies the formula, so the existential statement is false."
		return text

	default:

		result := Eval(s, e, map[string]string{})

		return fmt.Sprintf(
			"The formula evaluates to %v under the interpretation of predicates in the structure.",
			result,
		)
	}
}