package stg

import (
	"fmt"

	"github.com/mebyus/ku/internal/ku/enums/bop"
	"github.com/mebyus/ku/internal/ku/enums/typk"
)

func (t *Typer) checkCast(target *Type, exp Exp) {
	typ := exp.Type()

	if target.IsInvalid() || typ.IsInvalid() {
		return
	}
	if target == typ {
		// TODO: should be a warning
		t.report(exp.Pin(), 0, fmt.Sprintf("redundant type cast from %s", typ))
		return
	}

	if target.Kind == typk.String && typ == t.common.Types.Known.SpanU8 {
		return
	}

	if target.Kind == typk.Integer && typ.Kind == typk.Integer {
		return
	}

	if target.Kind == typk.ArrayRef && typ.Kind == typk.ArrayPointer {
		if target.Def.(*Ref).Type == typ.Def.(*Ref).Type {
			return
		}
	}

	t.report(exp.Pin(), 0, fmt.Sprintf("cannot cast from %s to %s", typ, target))
}

func (t *Typer) checkReturnType(rt *Type, exp Exp) {
	et := exp.Type()
	if et == rt {
		return
	}

	if rt == nil {
		if et == nil {
			// TODO: maybe should issue warning when code returns
			// expression with nothing type.
			//
			// This must only occur on returning function call, which
			// in turn returns nothing.
			return
		}

		// already issued error upon converting return statement
		// should we report another one here?
		return
	}

	if rt.IsInvalid() {
		// this was already reported earlier
		return
	}

	if et == nil {
		t.report(exp.Pin(), 0, fmt.Sprintf("expression yield empty value where %s must be in return statement", rt))
		return
	}

	if et.IsInvalid() {
		// this was already reported earlier
		return
	}

	if rt.Kind == typk.Boolean && et.Kind == typk.Boolean {
		return
	}

	if rt.Kind == typk.Integer && et.Kind == typk.Integer {
		if et.IsStatic() {
			return
		}
		if rt.IsSigned() == et.IsSigned() && et.Size <= rt.Size {
			return
		}
	}

	if rt.Kind == typk.String && et.Kind == typk.String {
		return
	}

	t.report(exp.Pin(), 0, fmt.Sprintf("cannot use expression of %s value as %s in return statement", et, rt))
}

// checks that assignment has compatible types between target and assigned expression
func (t *Typer) checkAssignType(at *Type, exp Exp) {
	typ := exp.Type()
	if at == typ {
		return
	}
	if at.IsInvalid() || typ.IsInvalid() {
		return
	}

	if at.Kind == typk.Boolean && typ.Kind == typk.Boolean {
		return
	}

	if at.Kind == typk.Integer && typ.Kind == typk.Integer {
		if typ.IsStatic() && typ.Size == 0 {
			// TODO: check sizes for static and signedness sized integers
			return
		}
	}

	t.report(exp.Pin(), 0, fmt.Sprintf("cannot use expression of %s value as %s in assignment", typ, at))
}

// check call argument type against parameter type
func (t *Typer) checkArgType(pt *Type, exp Exp) {
	typ := exp.Type()
	if pt == typ {
		return
	}
	if pt.IsInvalid() || typ.IsInvalid() {
		return
	}

	if pt.Kind == typk.Integer && typ.Kind == typk.Integer {
		if typ.IsStatic() && typ.Size == 0 {
			// TODO: check sizes for static and signedness sized integers
			return
		}
	}

	if pt.Kind == typk.String && typ.Kind == typk.String {
		if typ.IsStatic() {
			return
		}
	}

	if pt.Kind == typk.Integer && typ.IsStaticRune() {
		return
	}

	t.report(exp.Pin(), 0, fmt.Sprintf("cannot use expression of %s value as %s call argument", typ, pt))
}

// does typechecking of binary expression and sets its resulting type
func (t *Typer) checkBinExpType(exp *BinExp) {
	at := exp.A.Type()
	bt := exp.B.Type()

	if at.IsInvalid() || bt.IsInvalid() {
		exp.typ = t.common.Types.Invalid
		return
	}

	if at.Kind == typk.Integer && bt.Kind == typk.Integer {
		switch exp.Op.Kind {
		case bop.Add:
			t.checkAddIntegerType(exp, at, bt)
		case bop.Sub:
			t.checkSubIntegerType(exp, at, bt)
		case bop.Mul:
			t.checkMulIntegerType(exp, at, bt)
		case bop.Div:
			t.checkDivIntegerType(exp, at, bt)
		case bop.Mod:
			t.checkModIntegerType(exp, at, bt)
		case bop.Equal, bop.NotEqual:
			t.checkEqualityIntegerType(exp, at, bt)
		case bop.Less, bop.Greater, bop.LessOrEqual, bop.GreaterOrEqual:
			t.checkComparisonIntegerType(exp, at, bt)
		default:
			panic(fmt.Sprintf("unexpected %s operator", exp.Op.Kind))
		}
		return
	}

	if at.Kind == typk.Integer && bt.IsStaticRune() {
		switch exp.Op.Kind {
		case bop.Add:
			t.checkAddIntegerStaticRuneType(exp, at, bt)
		case bop.Sub:
			panic("TODO")
		case bop.Equal, bop.NotEqual:
			panic("TODO")
		case bop.Less, bop.Greater, bop.LessOrEqual, bop.GreaterOrEqual:
			panic("TODO")
		default:
			panic(fmt.Sprintf("unexpected %s operator", exp.Op.Kind))
		}
		return
	}

	t.report(exp.Pin(), 0, fmt.Sprintf("incompatible types %s and %s in binary expression", at, bt))
	exp.typ = t.common.Types.Invalid
}

func (t *Typer) checkComparisonIntegerType(exp *BinExp, at, bt *Type) {
	exp.typ = t.common.Types.Known.Bool

	if at == bt || at.IsStatic() || bt.IsStatic() {
		return
	}

	t.report(exp.Pin(), 0, fmt.Sprintf("incompatible integer types %s and %s in order comparison", at, bt))
}

func (t *Typer) checkEqualityIntegerType(exp *BinExp, at, bt *Type) {
	exp.typ = t.common.Types.Known.Bool

	if at == bt || at.IsStatic() || bt.IsStatic() {
		return
	}

	t.report(exp.Pin(), 0, fmt.Sprintf("incompatible integer types %s and %s in equality comparison", at, bt))
}

func (t *Typer) checkAddIntegerType(exp *BinExp, at, bt *Type) {
	if at == bt {
		exp.typ = at
		return
	}
	if at.IsStatic() {
		exp.typ = bt
		return
	}
	if bt.IsStatic() {
		exp.typ = at
		return
	}

	if at.IsSigned() != bt.IsSigned() {
		t.report(exp.Op.Pin, 0, fmt.Sprintf("cannot add integers with different signedness (%s and %s)", at, bt))
		return
	}

	if at.Size != bt.Size {
		t.report(exp.Op.Pin, 0, fmt.Sprintf("cannot add integers of different size (%s and %s)", at, bt))
		return
	}

	t.report(exp.Op.Pin, 0, fmt.Sprintf("integer addition on incompatible types (%s and %s)", at, bt))
}

func (t *Typer) checkSubIntegerType(exp *BinExp, at, bt *Type) {
	if at == bt {
		exp.typ = at
		return
	}
	if at.IsStatic() {
		exp.typ = bt
		return
	}
	if bt.IsStatic() {
		exp.typ = at
		return
	}

	t.report(exp.Op.Pin, 0, fmt.Sprintf("integer subtraction on incompatible types (%s and %s)", at, bt))
}

func (t *Typer) checkMulIntegerType(exp *BinExp, at, bt *Type) {
	if at == bt {
		exp.typ = at
		return
	}
	if at.IsStatic() {
		exp.typ = bt
		return
	}
	if bt.IsStatic() {
		exp.typ = at
		return
	}

	t.report(exp.Op.Pin, 0, fmt.Sprintf("integer multiplication on incompatible types (%s and %s)", at, bt))
}

func (t *Typer) checkDivIntegerType(exp *BinExp, at, bt *Type) {
	if at == bt {
		exp.typ = at
		return
	}
	if at.IsStatic() {
		exp.typ = bt
		return
	}
	if bt.IsStatic() {
		exp.typ = at
		return
	}

	t.report(exp.Op.Pin, 0, fmt.Sprintf("integer division on incompatible types (%s and %s)", at, bt))
}

func (t *Typer) checkModIntegerType(exp *BinExp, at, bt *Type) {
	if at == bt {
		exp.typ = at
		return
	}
	if at.IsStatic() {
		exp.typ = bt
		return
	}
	if bt.IsStatic() {
		exp.typ = at
		return
	}

	t.report(exp.Op.Pin, 0, fmt.Sprintf("modulo division on incompatible types (%s and %s)", at, bt))
}

func (t *Typer) checkAddIntegerStaticRuneType(exp *BinExp, at, bt *Type) {
	exp.typ = at
}
