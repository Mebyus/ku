package stg

import (
	"github.com/mebyus/ku/internal/ku/enums/aop"
	"github.com/mebyus/ku/internal/ku/sx"
)

type Assign struct {
	stm

	// Always not nil.
	Target Exp

	// Always not nil.
	Exp Exp
}

var _ Statement = &Assign{}

func (a *Assign) Pin() sx.Pin {
	return a.Target.Pin()
}

type Mutate struct {
	stm

	// Always not nil.
	Target Exp

	// Always not nil.
	Exp Exp

	Op aop.Op
}

var _ Statement = &Mutate{}

func (m *Mutate) Pin() sx.Pin {
	return m.Target.Pin()
}

// AssignVar represents statement that changes value of
// variable or carrier.
type AssignVar struct {
	stm

	Symbol *Symbol

	// Assigned value expression. Always not nil.
	Exp Exp
}

func (c *AssignVar) Pin() sx.Pin {
	return c.Symbol.Pin
}
