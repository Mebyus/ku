package parser

import (
	"github.com/mebyus/ku/internal/ku/ast"
	"github.com/mebyus/ku/internal/ku/token"
)

func (p *Parser) Cast() (ast.Operand, ss) {
	pin := p.peek.Pin
	p.advance() // skip "cast"

	if p.peek.Kind != token.LeftParen {
		// TODO: do a sync here
		return &ast.InvExp{Pin: pin}, 0
	}
	p.advance() // skip "("

	if p.peek.Kind == token.RightParen {
		p.report(p.peek.Pin, 0, "missing type specifier and expression in type cast")
		p.advance() // skip ")"
		return &ast.InvExp{Pin: pin}, 0
	}

	var typ ast.TypeSpec
	var s ss
	if p.peek.Kind == token.Comma {
		p.report(p.peek.Pin, 0, "no type specifier in type cast")
		typ = &ast.InvType{Pin: p.peek.Pin}
	} else {
		typ, s = p.TypeSpec()
		if s != 0 {
			return &ast.InvExp{Pin: pin}, s
		}
	}

	if p.peek.Kind != token.Comma {
		p.report(p.peek.Pin, 0, "missing \",\" after type specifier")
	} else {
		p.advance() // skip ","
	}

	var exp ast.Exp
	if p.peek.Kind == token.RightParen {
		p.report(p.peek.Pin, 0, "no expression in type cast")
		exp = &ast.InvExp{Pin: p.peek.Pin}
	} else {
		exp, s = p.Exp()
	}

	if p.peek.Kind != token.RightParen {
		p.report(p.peek.Pin, 0, "missing \")\" after type cast expression")
	} else {
		p.advance() // skip ")"
	}

	return &ast.Cast{
		Pin:  pin,
		Type: typ,
		Exp:  exp,
	}, s
}
