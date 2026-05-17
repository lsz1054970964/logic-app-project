package prop

// The Expr interface defines the behaviour that every formula node must
// support:
type Expr interface {
	Eval(assignment map[string]bool) bool // evaluate the formula under a truth assignment
	String() string // pretty-print the formula for display
	Canonical() string // produce a normalized representation for duplicate detection
	Vars() map[string]bool // return all variables appearing in the formula
	Depth() int // compute the depth of the formula tree
}

// Each logical formula is represented as a tree consisting of nodes
// such as variables and logical operators:

// propositional variable (p, q, r, ...)
type Var struct {
	Name string
}

type Not struct {
	X Expr
}

type And struct {
	Left  Expr
	Right Expr
}

type Or struct {
	Left  Expr
	Right Expr
}

type Implies struct {
	Left  Expr
	Right Expr
}

type Iff struct {
	Left  Expr
	Right Expr
}