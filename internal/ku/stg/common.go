package stg

import (
	"github.com/mebyus/ku/internal/ku/builder/kub"
	"github.com/mebyus/ku/internal/ku/enums/pfun"
	"github.com/mebyus/ku/internal/ku/enums/symk"
	"github.com/mebyus/ku/internal/ku/sx"
)

// Common contains things which (by their nature) exist as a single instance
// during whole program compilation.
//
// Contains global scope, containers for types and generics.
// Holds build conditions under which unit or program compilation is performed.
type Common struct {
	Types TypeIndex

	Polys PolyIndex

	Global Scope

	Build kub.Build

	Units map[sx.Path]*Unit

	Pool *sx.Pool
}

func (c *Common) Init(build kub.Build, pool *sx.Pool) {
	c.Pool = pool
	c.Units = make(map[sx.Path]*Unit)
	c.Build = build
	c.Types.init(build.Target.Arch.Size())
	c.Polys.init()
	c.Global.InitGlobal()
	c.bindBuiltinSymbols()
}

func (c *Common) bindBuiltinSymbols() {
	c.bindBuiltinTypeSymbol("void", c.Types.Known.Void)

	c.bindBuiltinTypeSymbol("int", c.Types.Known.Int)
	c.bindBuiltinTypeSymbol("uint", c.Types.Known.Uint)
	c.bindBuiltinTypeSymbol("sint", c.Types.Known.Sint)

	c.bindBuiltinTypeSymbol("u8", c.Types.Known.U8)
	c.bindBuiltinTypeSymbol("u32", c.Types.Known.U32)
	c.bindBuiltinTypeSymbol("u64", c.Types.Known.U64)

	c.bindBuiltinTypeSymbol("s32", c.Types.Known.S32)

	c.bindBuiltinTypeSymbol("rune", c.Types.Known.Rune)
	c.bindBuiltinTypeSymbol("bool", c.Types.Known.Bool)

	c.bindBuiltinTypeSymbol("str", c.Types.Known.Str)

	c.bindBuiltinFunStubSymbol("print", &FunDef{
		// TODO: do we need to fill params here?
		Inputs: []*Type{c.Types.Known.Str},
	})

	c.bindBuiltinPolyFunSymbol("abs", pfun.Abs)
	c.bindBuiltinPolyFunSymbol("min", pfun.Min)
	c.bindBuiltinPolyFunSymbol("max", pfun.Max)
	c.bindBuiltinPolyFunSymbol("clamp", pfun.Clamp)
	c.bindBuiltinPolyFunSymbol("copy", pfun.Copy)
	c.bindBuiltinPolyFunSymbol("rev_copy", pfun.RevCopy)
	c.bindBuiltinPolyFunSymbol("clear", pfun.Clear)
}

func (c *Common) bindBuiltinTypeSymbol(name string, t *Type) {
	if t.Name == "" {
		t.Name = name
	}

	s := &Symbol{
		Name:  name,
		Kind:  symk.Type,
		Flags: SymbolBuiltin,
	}
	c.bindType(s, t)
}

func (c *Common) bindType(s *Symbol, t *Type) {
	s.Def = t
	c.Global.Bind(s)
}

func (c *Common) bindBuiltinFunStubSymbol(name string, def *FunDef) {
	s := &Symbol{
		Name:  name,
		Kind:  symk.Fun,
		Flags: SymbolBuiltin | SymbolStub,
		Def:   def,
	}
	c.Global.Bind(s)
}

func (c *Common) bindBuiltinPolyFunSymbol(name string, k pfun.Kind) {
	s := &Symbol{
		Name:  name,
		Kind:  symk.PolyFun,
		Flags: SymbolBuiltin,
		Aux:   uint32(k),
	}
	c.Global.Bind(s)
}
