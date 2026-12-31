package graal

import (
	"math"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

func floatLiteralType(lit *ast.FloatLiteral) valType {
	if lit.FloatType != nil && *lit.FloatType == ast.FloatTypeF32 {
		return floatType()
	}
	return doubleType()
}

// Spec 6.1.2: an unsuffixed float literal adopts f32 where the context
// requires f32, like an integer literal adopts its context; it never adopts
// an integer type.
func (g *gen) contextualFloatLiteralType(lit *ast.FloatLiteral) valType {
	if lit.FloatType == nil && g.hinted {
		if typ, ok := contextualNumericLiteralType(g.hint); ok && typ.floating() {
			return typ
		}
	}
	if typ, ok := g.adoptedLiterals[lit]; ok {
		return typ
	}
	return floatLiteralType(lit)
}

func (g *gen) emitFloatLiteral(lit *ast.FloatLiteral) (valType, error) {
	typ := g.contextualFloatLiteralType(lit)
	// A literal fits f32 when rounding it to f32 stays finite (as in the
	// checker): 3.4028235e+38 is f32's maximum written in decimal.
	if typ.kind == kindFloat && !math.IsInf(lit.Value, 0) && math.IsInf(float64(float32(lit.Value)), 0) {
		return valType{}, g.fail(lit, "literal %v does not fit in f32", lit.Value)
	}
	g.a.floatConst(lit.Value, typ.vinfo())
	return typ, nil
}

func numericPromotion(left, right valType, op string) valType {
	if countOperator(op) {
		return left
	}
	if left.kind == kindDouble || right.kind == kindDouble ||
		(op == "/" && !left.floating() && !right.floating()) {
		return keepFloatOrder(doubleType(), left, right)
	}
	if left.kind == kindFloat || right.kind == kindFloat {
		return keepFloatOrder(floatType(), left, right)
	}
	return integerPromotion(left, right)
}

func (g *gen) emitFloatOperands(expr *ast.BinaryExpression, typ valType) error {
	for _, operand := range []ast.Expression{expr.Left, expr.Right} {
		got, err := g.emitFloatOperand(expr, operand, typ)
		if err != nil {
			return err
		}
		if !got.numeric() {
			return g.fail(operand, "numeric operand required")
		}
		g.a.numericConvert(got, typ)
	}
	return nil
}

// A literal-only operand adopts the promoted operand type (spec 6.1.1), so
// it is emitted in that type rather than in an outer expected type. The
// exponent of `^` is a count and keeps its own type.
func (g *gen) emitFloatOperand(expr *ast.BinaryExpression, operand ast.Expression, typ valType) (valType, error) {
	previous, hinted := g.hint, g.hinted
	switch {
	case expr.Operator == "^" && operand == expr.Right:
		g.hinted = false
	case expr.Operator == "^" || !typechecker.UntypedNumericExpression(operand):
		return g.emitExpr(operand)
	default:
		g.hint, g.hinted = typ, true
	}
	got, err := g.emitExpr(operand)
	g.hint, g.hinted = previous, hinted
	return got, err
}

func (g *gen) emitFloatBinary(expr *ast.BinaryExpression, typ valType) (valType, error) {
	if expr.Operator == "^" {
		if !typ.floating() {
			return valType{}, g.fail(expr, "an integer base requires an integer exponent")
		}
		if err := g.emitFloatOperands(expr, doubleType()); err != nil {
			return valType{}, err
		}
		g.a.invoke(0xb8, "java/lang/Math", "pow", "(DD)D", false)
		g.a.numericConvert(doubleType(), typ)
		return typ, nil
	}
	ops := map[string]byte{"+": 0x62, "-": 0x66, "*": 0x6a, "/": 0x6e}
	op, ok := ops[expr.Operator]
	if !ok {
		return valType{}, g.fail(expr, "operator %s requires integer operands", expr.Operator)
	}
	if err := g.emitFloatOperands(expr, typ); err != nil {
		return valType{}, err
	}
	if typ.kind == kindDouble {
		op++
	}
	if expr.Operator == "/" {
		g.emitFloatDivision(typ, op)
	} else {
		g.a.floatOp(op, typ.vinfo())
	}
	return typ, nil
}

func (a *assembler) floatDup(typ valType) {
	v := a.pop(typ.vinfo().kind)
	a.push(v)
	a.push(v)
	if typ.slots() == 2 {
		a.u8(0x5c)
	} else {
		a.u8(0x59)
	}
}

// Float division follows IEEE-754 (spec §6.3.2): a zero divisor yields ±Inf
// or NaN, as the JVM's ddiv/fdiv do, so no check is emitted.
func (g *gen) emitFloatDivision(typ valType, op byte) {
	g.a.floatOp(op, typ.vinfo())
}

func (g *gen) emitFloatComparison(expr *ast.BinaryExpression, typ valType) error {
	if err := g.emitFloatOperands(expr, typ); err != nil {
		return err
	}
	// NaN must fail all ordered comparisons, while NaN != NaN is true.
	g.a.floatCompare(typ.vinfo(), expr.Operator == "<" || expr.Operator == "<=")
	return g.emitBoolFromBranch(longTrueBranch[expr.Operator])
}

func (g *gen) emitFloatToLong(got valType) {
	_, original := g.floatTemps(got)
	g.a.floatStore(original, got.vinfo())
	g.a.floatLoad(original, got.vinfo())
	g.a.pop(got.vinfo().kind)
	if got.kind == kindFloat {
		g.a.u8(0x8c)
	} else {
		g.a.u8(0x8f)
	}
	g.a.push(longType().vinfo())
	result := append([]vinfo(nil), g.a.stack...)
	edge, done := g.fresh("float_result_edge"), g.fresh("float_result_done")
	// Saturation yields one of the integer endpoints; NaN yields zero. This
	// mask selects those results and -1, whose ordinary inputs remain valid.
	g.a.dup2()
	g.a.lconst(1)
	g.a.ladd()
	g.a.lconst(0x7ffffffffffffffe)
	g.a.land()
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x99, edge)
	g.a.gotoLabel(done)
	g.a.setStack(result)
	g.a.label(edge)
	g.a.popLong()
	g.a.floatLoad(original, got.vinfo())
	g.emitCheckedFloatToLong(got)
	g.a.setStack(result)
	g.a.label(done)
}

func (g *gen) emitCheckedFloatToLong(got valType) {
	input := append([]vinfo(nil), g.a.stack...)
	edge, convert, done := g.fresh("float_cast_edge"), g.fresh("float_cast_convert"), g.fresh("float_cast_done")
	// IEEE magnitude bits order finite values and put every NaN above infinity.
	// Keep f32 in its original carrier through the checked conversion.
	g.a.floatDup(got)
	if got.kind == kindFloat {
		g.a.invoke(0xb8, "java/lang/Float", "floatToRawIntBits", "(F)I", false)
		g.a.iconst(0x7fffffff)
		g.a.iand()
		g.a.iconst(0x5f000000) // f32 bits of 2^63.
		g.a.ifIcmp(0xa2, edge)
	} else {
		g.a.invoke(0xb8, "java/lang/Double", "doubleToRawLongBits", "(D)J", false)
		g.a.lconst(0x7fffffffffffffff)
		g.a.land()
		g.a.lconst(0x43e0000000000000)
		g.a.lcmp()
		g.a.ifBranch(0x9c, edge)
	}
	g.a.label(convert)
	g.a.pop(got.vinfo().kind)
	if got.kind == kindFloat {
		g.a.u8(0x8c) // f2l
	} else {
		g.a.u8(0x8f) // d2l
	}
	g.a.push(longType().vinfo())
	result := append([]vinfo(nil), g.a.stack...)
	g.a.gotoLabel(done)
	g.a.setStack(input)
	g.a.label(edge)
	g.a.floatDup(got)
	g.a.floatConst(-9223372036854775808.0, got.vinfo())
	g.a.floatCompare(got.vinfo(), true)
	g.a.ifBranch(0x99, convert)
	g.discard(got)
	g.raiseOverflow()
	g.a.setStack(result)
	g.a.label(done)
}
