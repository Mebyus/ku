package stg

import "github.com/mebyus/ku/internal/ku/sx"

type NilSpan struct {
	operand

	pin sx.Pin

	// resulting span type
	typ *Type
}

func (n *NilSpan) Pin() sx.Pin {
	return n.pin
}

func (n *NilSpan) Type() *Type {
	return n.typ
}

func (*NilSpan) Target() bool {
	return false
}
