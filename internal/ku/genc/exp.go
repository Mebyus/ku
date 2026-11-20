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
	case *stg.FunCall:
		g.funcall(e.Symbol, e.Args)
	case *stg.BinExp:
		g.binExp(e)
	case *stg.SpanNum:
		g.exp(e.Exp)
		g.puts(".num")
	default:
		panic(fmt.Sprintf("unexpected %T expression", e))
	}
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
