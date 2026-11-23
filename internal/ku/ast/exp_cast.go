package ast

import (
	"github.com/mebyus/ku/internal/fbuf"
	"github.com/mebyus/ku/internal/ku/sx"
)

// Cast represents static type cast on expression.
type Cast struct {
	operand

	// Always not nil.
	Type TypeSpec

	// Always not nil.
	Exp Exp

	Pin sx.Pin
}

var _ Operand = &Cast{}

func (c *Cast) Format(buf *fbuf.Buffer) {
	buf.Puts("cast(")
	c.Type.Format(buf)
	buf.Puts(", ")
	c.Exp.Format(buf)
	buf.Putb(')')
}
