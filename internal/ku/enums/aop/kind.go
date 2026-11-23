package aop

import (
	"github.com/mebyus/ku/internal/ku/sx"
	"github.com/mebyus/ku/internal/ku/token"
)

// Op represents assignment inside in a statement.
type Op struct {
	Pin  sx.Pin
	Kind Kind
}

// Kind indicates assignment operation kind.
type Kind uint32

const (
	Simple Kind = iota // "="

	Walrus // ":="

	Add // "+="
	Sub // "-="
	Mul // "*="
	Div // "/="
	Rem // "%="
	And // "&="
	Or  // "|="

	LeftShift  // "<<="
	RightShift // ">>="
)

var text = [...]string{
	Simple: "=",
	Walrus: ":=",

	Add: "+=",
	Sub: "-=",
	Mul: "*=",
	Div: "/=",
	Rem: "%=",
	And: "&=",
	Or:  "|=",

	LeftShift:  "<<=",
	RightShift: ">>=",
}

func (k Kind) String() string {
	return text[k]
}

func FromToken(kind token.Kind) (Kind, bool) {
	var k Kind

	switch kind {
	case token.Assign:
		k = Simple
	case token.Walrus:
		k = Walrus
	case token.AddAssign:
		k = Add
	case token.SubAssign:
		k = Sub
	case token.MulAssign:
		k = Mul
	case token.DivAssign:
		k = Div
	case token.RemAssign:
		k = Rem
	// case token.AndAssign:
	// 	k = And
	// case token.OrAssign:
	// 	k = Or
	// case token.LeftShiftAssign:
	// 	k = LeftShift
	// case token.RightShiftAssign:
	// 	k = RightShift
	default:
		return 0, false
	}

	return k, true
}
