package ast

import (
	"github.com/mebyus/ku/internal/fbuf"
	"github.com/mebyus/ku/internal/ku/sx"
)

// Slice represents expression which slices a chain which should
// be array or span.
type Slice struct {
	operand

	Chain Chain

	// Can be nil if start index was skipped.
	A Exp

	// Can be nil if end index was skipped.
	B Exp

	Pin sx.Pin
}

var _ Operand = &Slice{}

func (s *Slice) Format(buf *fbuf.Buffer) {
	s.Chain.Format(buf)
	buf.Puts("[")
	if s.A != nil {
		s.A.Format(buf)
	}
	buf.Putb(':')
	if s.B != nil {
		s.B.Format(buf)
	}
	buf.Putb(']')
}

// SliceAll
//
// SliceAll -> Word  "[:]"
// SliceAll -> Chain "[:]"
type SliceAll struct {
	operand

	Chain Chain

	Pin sx.Pin
}

var _ Operand = &SliceAll{}

func (s *SliceAll) Format(buf *fbuf.Buffer) {
	s.Chain.Format(buf)
	buf.Puts("[:]")
}

// SliceRef represents expression which makes a slice from
// expression which should be array pointer or array ref.
type SliceRef struct {
	operand

	Chain Chain

	// Can be nil if starting index was skipped.
	A Exp

	// Can be nil if end index was skipped.
	//
	// Do note that skipping end index for slicing
	// array pointer is a semantic error.
	B Exp

	Pin sx.Pin
}

var _ Operand = &SliceRef{}

func (s *SliceRef) Format(buf *fbuf.Buffer) {
	s.Chain.Format(buf)
	buf.Puts(".[")
	if s.A != nil {
		s.A.Format(buf)
	}
	buf.Putb(':')
	if s.B != nil {
		s.B.Format(buf)
	}
	buf.Putb(']')
}
