package fol

// Expr represents any FOL formula node.
type Expr interface{}

// Variable represents a logical variable (x,y,z).
type Variable struct {
	Name string
}

// Predicate represents atomic formulas like P(x) or R(x,y).
type Predicate struct {
	Name string
	Args []Variable
}

// Logical connectives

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

// Quantifiers

type ForAll struct {
	Var  Variable
	Body Expr
}

type Exists struct {
	Var  Variable
	Body Expr
}