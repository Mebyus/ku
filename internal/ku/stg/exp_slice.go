package stg

import "github.com/mebyus/ku/internal/ku/sx"

// SliceArray represents expression which slices an array.
type SliceArray struct {
	exp

	// Array expression being sliced.
	Exp Exp

	// Start index.
	A Exp

	// End index.
	B Exp

	pin sx.Pin

	// type of resulting span
	typ *Type

	// if true then there is no need for runtime index check
	safe bool
}

var _ Exp = &SliceArray{}

func (s *SliceArray) Pin() sx.Pin {
	return s.pin
}

func (s *SliceArray) Type() *Type {
	return s.typ
}

func (*SliceArray) Target() bool {
	return false
}

// SliceArray represents expression which slices a span.
type SliceSpan struct {
	exp

	// Span expression being sliced.
	Exp Exp

	// Start index.
	A Exp

	// End index.
	B Exp

	pin sx.Pin

	// type of resulting span
	typ *Type
}

var _ Exp = &SliceSpan{}

func (s *SliceSpan) Pin() sx.Pin {
	return s.pin
}

func (s *SliceSpan) Type() *Type {
	return s.typ
}

func (*SliceSpan) Target() bool {
	return false
}

// MakeSpan represents expression which makes a span from
// array pointer or array ref expression by slicing into it.
type MakeSpan struct {
	exp

	// Array pointer or array ref being sliced.
	// Always not nil.
	Exp Exp

	// Start index, can be nil if omitted.
	A Exp

	// End index. Always not nil.
	B Exp

	pin sx.Pin

	// type of resulting span
	typ *Type
}

var _ Exp = &MakeSpan{}

func (s *MakeSpan) Pin() sx.Pin {
	return s.pin
}

func (s *MakeSpan) Type() *Type {
	return s.typ
}

func (*MakeSpan) Target() bool {
	return false
}
