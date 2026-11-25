package stg

import (
	"fmt"

	"github.com/mebyus/ku/internal/ku/ast"
	"github.com/mebyus/ku/internal/ku/enums/pfun"
	"github.com/mebyus/ku/internal/ku/enums/typk"
)

func (t *Typer) convertPolyFunCall(c *context, exp *ast.SymCall, s *Symbol) Exp {
	k := pfun.Kind(s.Aux)
	switch k {
	case pfun.Abs:
		panic("TODO")
	case pfun.Min:
		panic("TODO")
	case pfun.Max:
		panic("TODO")
	case pfun.Clamp:
		panic("TODO")
	case pfun.Copy:
		panic("TODO")
	case pfun.RevCopy:
		return t.convertRevCopyCall(c, exp)
	case pfun.Clear:
		panic("TODO")
	default:
		panic(fmt.Sprintf("invalid polymorphic function \"%s\" (=%d)", s.Name, k))
	}
}

func (t *Typer) convertRevCopyCall(c *context, exp *ast.SymCall) Exp {
	if len(exp.Args) == 0 {
		t.report(exp.Pin, 0, "no arguments in call to \"rev_copy\" which accepts 2 parameters")
		return t.makeInvExp(exp.Pin)
	}

	args := make([]Exp, 0, len(exp.Args))
	for _, arg := range exp.Args {
		a := t.convertExp(c, arg)
		args = append(args, a)
	}
	if len(args) < 2 {
		t.report(exp.Pin, 0, "not enough arguments (got 1) to call \"rev_copy\" which accepts 2 parameters")
		return t.makeInvExp(exp.Pin)
	}
	if len(args) > 2 {
		t.report(exp.Pin, 0, fmt.Sprintf("too many arguments (got %d) in call to \"rev_copy\" which accepts 2 parameters", len(args)))
		return t.makeInvExp(exp.Pin)
	}

	typ := args[0].Type()
	switch typ.Kind {
	case typk.Span:
		// continue execution
	case typk.Invalid:
		// already reported earlier
		return t.makeInvExp(exp.Pin)
	default:
		t.report(args[0].Pin(), 0, fmt.Sprintf("got %s as destination argument to \"rev_copy\" instead of span type", typ))
		return t.makeInvExp(exp.Pin)
	}

	styp := args[1].Type()
	if styp != typ {
		if typ == t.common.Types.Known.SpanU8 && styp.Kind == typk.String {
			// copying from str to []u8 is ok, they are compatible
		} else {
			return t.makeInvExp(exp.Pin)
		}
	}

	inst := t.common.Polys.getRevCopy(typ)
	return &FunCall{
		pin:    exp.Pin,
		typ:    t.common.Types.Known.Int,
		Symbol: inst,
		Args:   args,
	}
}
