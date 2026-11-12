package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) floatTemps(typ valType) (int, int) {
	if typ.kind == kindFloat {
		return g.floatBase, g.floatBase + 1
	}
	return g.floatBase + 2, g.floatBase + 4
}

func (g *gen) emitFloatCompoundValue(typ valType, rhs ast.Expression, op string) error {
	left, right := g.floatTemps(typ)
	g.a.floatStore(left, typ.vinfo())
	got, err := g.emitExpr(rhs)
	if err != nil {
		return err
	}
	if !got.numeric() || !numericPromotion(typ, got, op).same(typ) {
		return g.fail(rhs, "compound assignment requires an explicit narrowing conversion")
	}
	g.a.numericConvert(got, typ)
	g.a.floatStore(right, typ.vinfo())
	g.a.floatLoad(left, typ.vinfo())
	g.a.floatLoad(right, typ.vinfo())
	ops := map[string]byte{"+": 0x62, "-": 0x66, "*": 0x6a, "/": 0x6e}
	instruction, ok := ops[op]
	if !ok {
		return g.fail(rhs, "operator %s requires integer operands", op)
	}
	if typ.kind == kindDouble {
		instruction++
	}
	if op == "/" {
		g.emitFloatDivision(typ, instruction)
	} else {
		g.a.floatOp(instruction, typ.vinfo())
	}
	return nil
}
