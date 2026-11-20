package stg

import "github.com/mebyus/ku/internal/ku/sx"

// Rune represents a rune constant (directly from source or evaluated)
// which value is known at compile time.
type Rune struct {
	operand

	pin sx.Pin

	typ *Type

	Val uint32

	// holds information whether this value was obtained
	// from source, evaluated or generated
	origin uint8
}

var _ Operand = &Rune{}

func (r *Rune) Type() *Type {
	return r.typ
}

func (r *Rune) Pin() sx.Pin {
	return r.pin
}

func (*Rune) Target() bool {
	return false
}

func (t *Typer) makeRune(pin sx.Pin, r uint32) *Rune {
	return &Rune{
		pin: pin,
		Val: r,
		typ: t.common.Types.Static.Rune,
	}
}
