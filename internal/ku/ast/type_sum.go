package ast

import "github.com/mebyus/ku/internal/fbuf"

// Sum represents non-trivial sum type specifier.
//
// Formal definition:
//
//	SumType -> TypeSpec { "|" TypeSpec }
type SumType struct {
	spec

	// Always contains at least 2 elements.
	Types []TypeSpec
}

var _ TypeSpec = &SumType{}

func (s *SumType) Format(buf *fbuf.Buffer) {
	s.Types[0].Format(buf)
	for _, t := range s.Types[1:] {
		buf.Puts(" | ")
		t.Format(buf)
	}
}
