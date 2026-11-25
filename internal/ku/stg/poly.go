package stg

import (
	"github.com/mebyus/ku/internal/ku/enums/pfun"
	"github.com/mebyus/ku/internal/ku/enums/symk"
)

// PolyIndex tracks instances of builtin polymorphic functions.
type PolyIndex struct {
	RevCopy map[ /* span type */ *Type]*Symbol
}

func (g *PolyIndex) init() {
	g.RevCopy = make(map[*Type]*Symbol)
}

func (g *PolyIndex) getRevCopy(typ *Type) *Symbol {
	s := g.RevCopy[typ]
	if s != nil {
		return s
	}

	s = &Symbol{
		Name: "rev_copy",
		Kind: symk.PolyInst,
		Aux:  uint32(pfun.RevCopy),
		Def:  typ,
	}
	g.RevCopy[typ] = s
	return s
}
