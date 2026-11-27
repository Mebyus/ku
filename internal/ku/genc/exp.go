package genc

import (
	"fmt"

	"github.com/mebyus/ku/goku/compiler/char"
	"github.com/mebyus/ku/internal/ku/enums/bop"
	"github.com/mebyus/ku/internal/ku/stg"
)

func (g *genbuf) exp(exp stg.Exp) {
	switch e := exp.(type) {
	case *stg.Zero:
		g.puts("{}")
	case *stg.Integer:
		if e.Neg {
			g.putb('-')
		}
		g.putn(e.Val)
	case *stg.Boolean:
		if e.Val {
			g.puts("true")
		} else {
			g.puts("false")
		}
	case *stg.Rune:
		g.rune(e)
	case *stg.String:
		if len(e.Val) == 0 {
			g.puts("make_str(nil, 0)")
		} else {
			g.puts("make_str((u8*)(\"")
			g.puts(char.Escape(e.Val))
			g.puts("\"), ")
			g.putn(uint64(len(e.Val))) // TODO: need to escape strings
			g.puts(")")
		}
	case *stg.SymExp:
		g.puts(g.getName(e.Symbol))
	case *stg.TakeRef:
		g.putb('&')
		g.exp(e.Exp)
	case *stg.Cast:
		g.cast(e)
	case *stg.FunCall:
		g.funcall(e.Symbol, e.Args)
	case *stg.MethodCall:
		g.metcall(e)
	case *stg.BinExp:
		g.binExp(e)
	case *stg.SpanNum:
		g.exp(e.Exp)
		g.puts(".num")
	case *stg.DerefIndex:
		g.exp(e.Exp)
		g.putb('[')
		g.exp(e.Index)
		g.putb(']')
	case *stg.SelectArrayRef:
		g.exp(e.Exp)
		g.puts(".ptr")
	case *stg.SelectSpanPtr:
		g.exp(e.Exp)
		g.puts(".ptr")
	case *stg.DelectField:
		g.exp(e.Exp)
		g.puts("->")
		g.puts(e.Field.Name)
	case *stg.MakeSpan:
		g.makespan(e)
	case *stg.SliceArray:
		g.slicearray(e)
	case *stg.SliceSpan:
		g.slicespan(e)
	case *stg.NilSpan:
		g.nilspan(e)
	default:
		panic(fmt.Sprintf("unexpected %T expression", e))
	}
}

func (g *genbuf) nilspan(exp *stg.NilSpan) {
	g.puts(g.getMakeSpanFunName(exp.Type()))
	g.puts("(nil, 0)")
}

func (g *genbuf) slicearray(exp *stg.SliceArray) {
	g.puts(g.getMakeSpanFunName(exp.Type()))
	g.putb('(')
	g.exp(exp.Exp)
	g.puts(".ptr")
	if exp.A != nil {
		g.puts(" + ")
		g.exp(exp.A)
	}
	g.puts(", ")
	g.exp(exp.B)
	if exp.A != nil {
		g.puts(" - ")
		g.exp(exp.A)
	}
	g.putb(')')
}

func (g *genbuf) slicespan(exp *stg.SliceSpan) {
	g.puts(g.getMakeSpanFunName(exp.Type()))
	g.putb('(')
	g.exp(exp.Exp)
	g.puts(".ptr")
	if exp.A != nil {
		g.puts(" + ")
		g.exp(exp.A)
	}
	g.puts(", ")
	if exp.B != nil {
		g.exp(exp.B)
	} else {
		// TODO: this hack can have side effects
		// should move to temporary variable instead
		g.exp(exp.Exp)
		g.puts(".num")
	}
	if exp.A != nil {
		g.puts(" - ")
		g.exp(exp.A)
	}
	g.putb(')')
}

func (g *genbuf) makespan(exp *stg.MakeSpan) {
	g.puts(g.getMakeSpanFunName(exp.Type()))
	g.putb('(')
	g.exp(exp.Exp)
	if exp.A != nil {
		g.puts(" + ")
		g.exp(exp.A)
	}
	g.puts(", ")
	g.exp(exp.B)
	if exp.A != nil {
		g.puts(" - ")
		g.exp(exp.A)
	}
	g.putb(')')
}

func (g *genbuf) cast(exp *stg.Cast) {
	g.puts("cast(")
	g.typespec(exp.Type())
	g.puts(", ")
	g.exp(exp.Exp)
	g.putb(')')
}

func (g *genbuf) binExp(exp *stg.BinExp) {
	a, ok := exp.A.(*stg.BinExp)
	if ok {
		if shouldParen(a.Op.Kind, exp.Op.Kind) {
			g.putb('(')
			g.binExp(a)
			g.putb(')')
		} else {
			g.binExp(a)
		}
	} else {
		g.exp(exp.A)
	}

	// TODO: use C operator representation where it is required
	g.space()
	g.puts(exp.Op.Kind.String())
	g.space()

	b, ok := exp.B.(*stg.BinExp)
	if ok {
		if shouldParen(b.Op.Kind, exp.Op.Kind) {
			g.putb('(')
			g.binExp(b)
			g.putb(')')
		} else {
			g.binExp(b)
		}
	} else {
		g.exp(exp.B)
	}
}

func (g *genbuf) metcall(m *stg.MethodCall) {
	g.puts(g.getName(m.Symbol))
	g.putb('(')
	g.exp(m.Recv)
	for _, arg := range m.Args {
		g.puts(", ")
		g.exp(arg)
	}
	g.putb(')')
}

func (g *genbuf) funcall(s *stg.Symbol, args []stg.Exp) {
	g.puts(g.getName(s))
	if len(args) == 0 {
		g.puts("()")
	}

	g.putb('(')
	g.exp(args[0])
	for _, arg := range args[1:] {
		g.puts(", ")
		g.exp(arg)
	}
	g.puts(")")
}

func (g *genbuf) rune(r *stg.Rune) {
	if r.Val > 127 {
		panic("TODO")
	}

	switch r.Val {
	case '\n':
		g.puts(`'\n'`)
	case '\t':
		g.puts(`'\t'`)
	case '\r':
		g.puts(`'\r'`)
	case '\'':
		g.puts(`'\''`)
	default:
		g.putb('\'')
		g.putb(byte(r.Val))
		g.putb('\'')
	}
}

// returns true if binary operator b would take precedence over a and
// that could lead to wrong order of operations inside binary expression
// with 3 or more operands
func shouldParen(a, b bop.Kind) bool {
	if a == b {
		return false
	}

	// TODO: use C precedence for operators
	ap := a.Precedence()
	bp := b.Precedence()

	if ap > bp {
		return true
	}

	// TODO: should check for operator associativity here instead of this hack-check
	if ap == bp {
		switch a {
		case bop.Add, bop.Sub, bop.Xor, bop.BitOr:
			return false
		default:
			return true
		}
	}

	return ap == bp && a != b
}
