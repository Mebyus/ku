package genc

import (
	"fmt"

	"github.com/mebyus/ku/internal/ku/stg"
)

func (g *genbuf) block(block *stg.Block) {
	if len(block.Nodes) == 0 {
		g.puts("{}")
		return
	}

	g.puts("{")
	g.line()
	g.inc()
	for _, s := range block.Nodes {
		g.indent()
		g.node(s)
		g.line()
	}
	g.dec()
	g.indent()
	g.puts("}")
}

func (g *genbuf) node(s stg.Statement) {
	switch s := s.(type) {
	case *stg.Return:
		g.ret(s)
	case *stg.Branch:
		g.branch(s)
	case *stg.IfRet:
		g.ifret(s)
	case *stg.While:
		g.while(s)
	case *stg.Loop:
		g.loop(s)
	case *stg.Block:
		g.block(s)
	case *stg.InitVar:
		g.initvar(s)
	case *stg.DiscardExp:
		g.discexp(s)
	case *stg.AssignVar:
		g.assignvar(s)
	case *stg.Assign:
		g.assign(s)
	case *stg.Mutate:
		g.mutate(s)
	case *stg.InvokeFun:
		g.invokefun(s)
	case *stg.InvokeMethod:
		g.invokeMethod(s)
	case *stg.IfBlock:
		g.ifblock(s)
	default:
		panic(fmt.Sprintf("unexpected %T statement", s))
	}
}

func (g *genbuf) invokefun(f *stg.InvokeFun) {
	g.funcall(f.Symbol, f.Args)
	g.semi()
}

func (g *genbuf) invokeMethod(m *stg.InvokeMethod) {
	g.puts(g.getName(m.Symbol))
	g.putb('(')
	g.exp(m.Recv)
	for _, arg := range m.Args {
		g.puts(", ")
		g.exp(arg)
	}
	g.puts(");")
}

func (g *genbuf) discexp(d *stg.DiscardExp) {
	g.puts("(void)(")
	g.exp(d.Exp)
	g.puts(");")
}

func (g *genbuf) assignvar(a *stg.AssignVar) {
	g.puts(a.Symbol.Name)
	g.puts(" = ")
	g.exp(a.Exp)
	g.semi()
}

func (g *genbuf) assign(a *stg.Assign) {
	g.exp(a.Target)
	g.puts(" = ")
	g.exp(a.Exp)
	g.semi()
}

func (g *genbuf) mutate(m *stg.Mutate) {
	g.exp(m.Target)
	g.space()
	g.puts(m.Op.Kind.String())
	g.space()
	g.exp(m.Exp)
	g.semi()
}

func (g *genbuf) initvar(v *stg.InitVar) {
	g.typespec(v.Symbol.Type)
	g.space()
	g.puts(v.Symbol.Name)
	g.puts(" = ")
	g.exp(v.Exp)
	g.semi()
}

func (g *genbuf) ifblock(f *stg.IfBlock) {
	g.puts("if (")
	g.exp(f.Exp)
	g.puts(") ")
	g.block(&f.Body)
}

func (g *genbuf) ifret(f *stg.IfRet) {
	g.puts("if (")
	g.exp(f.Exp)
	g.puts(") return ")

	if f.Ret != nil {
		g.exp(f.Ret)
	}
	g.semi()
}

func (g *genbuf) branch(f *stg.Branch) {
	g.puts("if (")
	g.exp(f.Exp)
	g.puts(") ")
	g.block(&f.Body)
	if f.Else == nil {
		return
	}

	g.puts(" else ")
	g.block(f.Else)
}

func (g *genbuf) while(w *stg.While) {
	g.puts("while (")
	g.exp(w.Exp)
	g.puts(") ")
	g.block(&w.Body)
}

func (g *genbuf) loop(l *stg.Loop) {
	g.puts("while (1) ")
	g.block(&l.Body)
}

func (g *genbuf) ret(r *stg.Return) {
	if r.Exp == nil {
		g.puts("return;")
		return
	}

	g.puts("return ")
	g.exp(r.Exp)
	g.semi()
}
