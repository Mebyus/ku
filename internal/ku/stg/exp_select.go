package stg

import "github.com/mebyus/ku/internal/ku/sx"

// SelectField represents expression which selects a field
// from expression of custom type (struct or union).
type SelectField struct {
	operand

	// Target for select application.
	// Always not nil.
	Exp Exp

	// Selected field.
	// Always not nil
	Field *Field

	// pin where select happens
	pin sx.Pin
}

var _ Operand = &SelectField{}

func (s *SelectField) Pin() sx.Pin {
	return s.pin
}

func (s *SelectField) Type() *Type {
	return s.Field.Type
}

func (s *SelectField) Target() bool {
	return true
}

// DelectField represents expression which dereferences expression and
// then selects a field from pointer to custom type (struct or union).
type DelectField struct {
	operand

	// Target for delect application.
	// Always not nil.
	Exp Exp

	// Selected field.
	// Always not nil
	Field *Field

	// pin where delect happens
	pin sx.Pin
}

var _ Operand = &SelectField{}

func (d *DelectField) Pin() sx.Pin {
	return d.pin
}

func (d *DelectField) Type() *Type {
	return d.Field.Type
}

func (d *DelectField) Target() bool {
	return true
}

// BoundMethod represents expression which is formed by binding
// a method with receiver expression.
//
// For example:
//
//	buf.push
//	file.write
type BoundMethod struct {
	operand

	// Bound receiver.
	Recv Exp

	// Which method was bound.
	Symbol *Symbol

	// pin where binding happens
	pin sx.Pin
}

func (m *BoundMethod) Pin() sx.Pin {
	return m.pin
}

func (m *BoundMethod) Type() *Type {
	panic("TODO")
}

func (m *BoundMethod) Target() bool {
	return false
}

// SelectArrayRef select a pointer to array elements.
// Results in ArrayRef type.
//
// In source code happens via ".ptr" construct on array types.
type SelectArrayRef struct {
	operand

	// Array expression being selected.
	Exp Exp

	pin sx.Pin

	// Type of resulting expression.
	//
	// Always an array reference.
	typ *Type
}

var _ Operand = &SelectArrayRef{}

func (s *SelectArrayRef) Pin() sx.Pin {
	return s.pin
}

func (s *SelectArrayRef) Type() *Type {
	return s.typ
}

func (s *SelectArrayRef) Target() bool {
	return false
}

// SelectSpanPtr represents expression of selecting internal span element
// array pointer via ".ptr".
type SelectSpanPtr struct {
	operand

	// Span expression being selected.
	Exp Exp

	// pin of select place (not its target)
	pin sx.Pin

	// resulting array pointer type
	typ *Type
}

var _ Operand = &SelectSpanPtr{}

func (s *SelectSpanPtr) Type() *Type {
	return s.typ
}

func (s *SelectSpanPtr) Pin() sx.Pin {
	return s.pin
}

func (s *SelectSpanPtr) Target() bool {
	return false
}
