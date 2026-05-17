package fol

// Structure represents a finite first-order model.
type Structure struct {

	// domain elements (e.g. a,b,c)
	Domain []string

	// unary predicates: P(a)
	Unary map[string]map[string]bool

	// binary predicates: R(a,b)
	Binary map[string]map[[2]string]bool
}