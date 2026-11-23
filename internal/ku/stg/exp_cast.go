package stg

import "github.com/mebyus/ku/internal/ku/sx"

// Cast represents type cast expression.
type Cast struct {
	operand

	// expression that is being cast
	Exp Exp

	// target type for the cast
	typ *Type

	pin sx.Pin
}

var _ Operand = &Cast{}

func (c *Cast) Pin() sx.Pin {
	return c.pin
}

func (c *Cast) Type() *Type {
	return c.typ
}

func (c *Cast) Target() bool {
	return false
}
