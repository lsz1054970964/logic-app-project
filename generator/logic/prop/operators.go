package prop

import "math/rand"

type Operator int

const (
	OpVar Operator = iota
	OpNot
	OpAnd
	OpOr
	OpImplies
	OpIff
)

var BinaryOperators = []Operator{
	OpAnd,
	OpOr,
	OpImplies,
	OpIff,
}

// the generator selects operators using this enumeration
func (o Operator) String() string {
	switch o {
	case OpVar:
		return "VAR"
	case OpNot:
		return "NOT"
	case OpAnd:
		return "AND"
	case OpOr:
		return "OR"
	case OpImplies:
		return "IMPLIES"
	case OpIff:
		return "IFF"
	default:
		return "UNKNOWN"
	}
}

func RandomBinaryOperator() Operator {
	return BinaryOperators[rand.Intn(len(BinaryOperators))]
}

func RandomVariable() string {
	return DefaultVariables[rand.Intn(len(DefaultVariables))]
}