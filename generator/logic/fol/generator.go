package fol

import "math/rand"

// Larger domain increases structure diversity
var defaultDomain = []string{"a", "b", "c", "d", "e", "f"}

var unaryPreds = []string{"P", "Q", "R"}
var binaryPreds = []string{"S", "T"}

// RandomStructure creates a random finite structure.
func RandomStructure() Structure {

	s := Structure{
		Domain: append([]string{}, defaultDomain...),

		Unary: map[string]map[string]bool{
			"P": {},
			"Q": {},
			"R": {},
		},

		Binary: map[string]map[[2]string]bool{
			"S": {},
			"T": {},
		},
	}

	// assign unary predicates
	for _, d := range s.Domain {
		for _, p := range unaryPreds {
			s.Unary[p][d] = rand.Intn(2) == 1
		}
	}

	// assign binary predicates
	for _, a := range s.Domain {
		for _, b := range s.Domain {

			for _, p := range binaryPreds {
				s.Binary[p][[2]string{a, b}] = rand.Intn(2) == 1
			}

		}
	}

	return s
}

// RandomUnaryPredicate builds P(x), Q(x), R(x)
func RandomUnaryPredicate(v Variable) Expr {

	p := unaryPreds[rand.Intn(len(unaryPreds))]

	return Predicate{
		Name: p,
		Args: []Variable{v},
	}
}

// RandomBinaryPredicate builds S(x,y), T(x,y)
func RandomBinaryPredicate(x Variable, y Variable) Expr {

	p := binaryPreds[rand.Intn(len(binaryPreds))]

	return Predicate{
		Name: p,
		Args: []Variable{x, y},
	}
}

// RandomFormula generates a formula depending on difficulty
func RandomFormula(difficulty string) Expr {

	x := Variable{Name: "x"}
	y := Variable{Name: "y"}

	switch difficulty {

	case "easy":

		templates := []Expr{

			ForAll{
				Var:  x,
				Body: RandomUnaryPredicate(x),
			},

			Exists{
				Var:  x,
				Body: RandomUnaryPredicate(x),
			},

			ForAll{
				Var: x,
				Body: Not{
					X: RandomUnaryPredicate(x),
				},
			},

			Exists{
				Var: x,
				Body: Or{
					Left:  RandomUnaryPredicate(x),
					Right: RandomUnaryPredicate(x),
				},
			},
		}

		return templates[rand.Intn(len(templates))]

	case "medium":

		templates := []Expr{

			ForAll{
				Var: x,
				Body: Implies{
					Left:  RandomUnaryPredicate(x),
					Right: RandomUnaryPredicate(x),
				},
			},

			Exists{
				Var: x,
				Body: And{
					Left:  RandomUnaryPredicate(x),
					Right: RandomUnaryPredicate(x),
				},
			},

			ForAll{
				Var: x,
				Body: Exists{
					Var:  y,
					Body: RandomBinaryPredicate(x, y),
				},
			},
		}

		return templates[rand.Intn(len(templates))]

	case "hard":

		templates := []Expr{

			Exists{
				Var: x,
				Body: ForAll{
					Var:  y,
					Body: RandomBinaryPredicate(x, y),
				},
			},

			ForAll{
				Var: x,
				Body: Implies{
					Left: RandomUnaryPredicate(x),
					Right: Exists{
						Var:  y,
						Body: RandomBinaryPredicate(x, y),
					},
				},
			},

			Exists{
				Var: x,
				Body: And{
					Left: RandomUnaryPredicate(x),
					Right: Exists{
						Var:  y,
						Body: RandomBinaryPredicate(x, y),
					},
				},
			},
		}

		return templates[rand.Intn(len(templates))]

	default:
		return RandomFormula("medium")
	}
}