package genc

import (
	"fmt"
	"strconv"

	"github.com/mebyus/ku/internal/ku/enums/typk"
	"github.com/mebyus/ku/internal/ku/stg"
)

// produce a type specifier suitable for usage in places like:
//   - variable type declaration
//   - function return type
//   - type of function parameter
func (g *genbuf) typespec(t *stg.Type) {
	g.puts(g.getTypeName(t))
}

func (g *genbuf) getTypeName(t *stg.Type) string {
	s, ok := g.types[t]
	if ok {
		return s
	}

	s = g.newTypeName(t)
	g.types[t] = s
	return s
}

func (g *genbuf) newTypeName(t *stg.Type) string {
	if t.Name != "" {
		return g.mangleTypeName(t)
	}

	switch t.Kind {
	case typk.Ref, typk.ArrayPointer, typk.ArrayRef:
		return g.getTypeName(t.Def.(*stg.Ref).Type) + "*"
	case typk.Span:
		return "s_" + g.getTypeName(t.Def.(*stg.Span).Type)
	case typk.Array:
		a := t.Def.(*stg.Array)
		return "a_" + strconv.FormatUint(uint64(a.Num), 10) + "_" + g.getTypeName(a.Type)
	default:
		panic(fmt.Sprintf("unexpected %s type", t.Kind))
	}
}

func (g *genbuf) typedef(t *stg.Symbol) {
	g.puts("typedef ")
	g.typ(t.Def.(*stg.Type).Def.(*stg.Custom).Type)
	g.space()
	g.puts(g.getName(t))
	g.semi()
	g.line()
}

func (g *genbuf) typedefArray(t *stg.Type, a *stg.Array) {
	g.puts("typedef struct {\n")
	g.inc()
	g.indent()
	g.typespec(a.Type)
	g.puts(" ptr[")
	g.putn(uint64(a.Num))
	g.puts("];\n")
	g.dec()
	g.puts("} ")
	g.puts(g.getTypeName(t))
	g.semi()
	g.line()
}

// produce type definition suitable for C typedef
func (g *genbuf) typ(t *stg.Type) {
	if t.Name != "" {
		g.puts(g.getTypeName(t))
		return
	}

	switch t.Kind {
	case typk.Struct:
		g.typedefStruct(t)
	default:
		panic(fmt.Sprintf("TODO: %s", t))
	}
}

func (g *genbuf) typedefStruct(t *stg.Type) {
	s := t.Def.(*stg.Struct)

	g.puts("struct {\n")
	g.inc()

	for _, f := range s.Fields {
		g.indent()

		if f.Type.Kind == typk.Array {
			panic("TODO")
		}
		g.typespec(f.Type)
		g.space()
		g.puts(f.Name)

		g.puts(";\n")
	}

	g.dec()
	g.putb('}')
}

// get C typename for a type that has non-empty Type.Name
func (g *genbuf) mangleTypeName(t *stg.Type) string {
	if t.Name == "int" {
		return "ku_int"
	}
	if t.Unit == nil {
		return t.Name
	}
	return t.Unit.LinkName + "_t_" + t.Name
}

func (g *genbuf) getMakeSpanFunName(t *stg.Type) string {
	s := t.Def.(*stg.Span)
	return "make_span_" + g.getTypeName(s.Type)
}
