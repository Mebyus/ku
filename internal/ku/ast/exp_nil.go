package ast

import (
	"github.com/mebyus/ku/internal/fbuf"
	"github.com/mebyus/ku/internal/ku/sx"
)

// Nil represents "nil" keyword used as operand or expression.
type Nil struct {
	operand

	Pin sx.Pin
}

var _ Operand = &Nil{}

func (*Nil) Format(buf *fbuf.Buffer) {
	buf.Puts("nil")
}
