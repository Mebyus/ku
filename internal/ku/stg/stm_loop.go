package stg

import "github.com/mebyus/ku/internal/ku/sx"

// Loop represents unconditional loop statement.
type Loop struct {
	stm

	Body Block

	pin sx.Pin
}

var _ Statement = &Loop{}

func (l *Loop) Pin() sx.Pin {
	return l.pin
}

// While represents conditional loop statement.
type While struct {
	stm

	Body Block

	// Loop condition. Always not nil.
	Exp Exp

	pin sx.Pin
}

var _ Statement = &While{}

func (w *While) Pin() sx.Pin {
	return w.pin
}
