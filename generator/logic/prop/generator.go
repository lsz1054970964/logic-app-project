package prop

import (
	"math/rand"
)

// GenerateFormula creates a random propositional formula according to
// the selected difficulty configuration.
func GenerateFormula(d Difficulty) Expr {
	// Reads difficulty configuration
	cfg := DifficultySettings[d]

	for {
		// Generates formulas
		expr := generateRecursive(cfg.MaxDepth, cfg)

		// Reject formulas that are too shallow
		if expr.Depth() < cfg.MinDepth {
			continue
		}

		// Reject trivial formulas
		if IsTrivial(expr) {
			continue
		}

		// Reject formulas that use too many variables
		if len(expr.Vars()) > cfg.MaxVariables {
			continue
		}

		// Reject formulas that are always true and always false
		if IsTautology(expr) || IsContradiction(expr) {
			continue
		}

		// Generates formulas
		return expr
	}
}

func generateRecursive(depth int, cfg DifficultyConfig) Expr {
	// Stop recursion and return a variable node
	if depth <= 1 {
		return Var{Name: RandomVariableWithLimit(cfg.MaxVariables)}
	}

	// Occasionally (25%) generate a variable early to avoid formulas that are too uniform
	if rand.Intn(100) < 25 {
		return Var{Name: RandomVariableWithLimit(cfg.MaxVariables)}
	}

	// Occasionally (20%) generate negation if allowed
	if cfg.AllowNegation && rand.Intn(100) < 20 {
		x := generateRecursive(depth-1, cfg)
		n := Not{X: x}
		if !IsTrivial(n) {
			return n
		}
	}

	op := RandomBinaryOperator()
	// Generate subtrees
	left := generateRecursive(depth-1, cfg)
	right := generateRecursive(depth-1, cfg)

	// Construct AST node
	switch op {
	case OpAnd:
		return And{Left: left, Right: right}
	case OpOr:
		return Or{Left: left, Right: right}
	case OpImplies:
		return Implies{Left: left, Right: right}
	case OpIff:
		return Iff{Left: left, Right: right}
	default:
		return Var{Name: RandomVariableWithLimit(cfg.MaxVariables)}
	}
}