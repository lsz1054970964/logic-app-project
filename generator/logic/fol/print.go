package fol

import "fmt"

func String(e Expr) string {
	switch v := e.(type) {
	case Predicate:
		if len(v.Args) == 1 {
			return fmt.Sprintf("%s(%s)", v.Name, v.Args[0].Name)
		}
		if len(v.Args) == 2 {
			return fmt.Sprintf("%s(%s,%s)", v.Name, v.Args[0].Name, v.Args[1].Name)
		}
	case Not:
		return fmt.Sprintf("¬(%s)", String(v.X))
	case And:
		return fmt.Sprintf("(%s ∧ %s)", String(v.Left), String(v.Right))
	case Or:
		return fmt.Sprintf("(%s ∨ %s)", String(v.Left), String(v.Right))
	case Implies:
		return fmt.Sprintf("(%s → %s)", String(v.Left), String(v.Right))
	case ForAll:
		return fmt.Sprintf("∀%s (%s)", v.Var.Name, String(v.Body))
	case Exists:
		return fmt.Sprintf("∃%s (%s)", v.Var.Name, String(v.Body))
	}
	return "UNKNOWN"
}