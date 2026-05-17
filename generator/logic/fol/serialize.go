package fol

import (
	"fmt"
	"sort"
)

// StructureData is a JSON-friendly version of Structure.
type StructureData struct {
	Domain           []string              `json:"domain"`
	UnaryPredicates  map[string][]string   `json:"unary_predicates"`
	BinaryPredicates map[string][][]string `json:"binary_predicates"`
}

// ToStructureData converts an internal Structure into a JSON-friendly format.
func ToStructureData(s Structure) StructureData {
	data := StructureData{
		Domain:           append([]string{}, s.Domain...),
		UnaryPredicates:  map[string][]string{},
		BinaryPredicates: map[string][][]string{},
	}

	sort.Strings(data.Domain)

	for pred, interp := range s.Unary {
		values := []string{}
		for elem, truth := range interp {
			if truth {
				values = append(values, elem)
			}
		}
		sort.Strings(values)
		data.UnaryPredicates[pred] = values
	}

	for pred, interp := range s.Binary {
		pairs := [][]string{}
		for pair, truth := range interp {
			if truth {
				pairs = append(pairs, []string{pair[0], pair[1]})
			}
		}
		sort.Slice(pairs, func(i, j int) bool {
			if pairs[i][0] == pairs[j][0] {
				return pairs[i][1] < pairs[j][1]
			}
			return pairs[i][0] < pairs[j][0]
		})
		data.BinaryPredicates[pred] = pairs
	}

	return data
}

func CanonicalStructure(s Structure) string {

	data := ToStructureData(s)

	return fmt.Sprintf("%v", data)
}