// This file defines the propositional variables available for formula
// generation.

package prop

import "math/rand"

var DefaultVariables = []string{
	"p",
	"q",
	"r",
	"s",
	"t",
}

func RandomVariableWithLimit(max int) string {
	return DefaultVariables[rand.Intn(max)]
}

