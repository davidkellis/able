package graal

import "able/interpreter-go/pkg/ast"

const wideClass = "able/prog/WideInteger"
const wideDivisionClass = "able/prog/WideDivision"
const wideDesc = "L" + wideClass + ";"

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func (g *gen) emitWideOperands(expr *ast.BinaryExpression, left, right, promoted valType) error {
	if promoted.bits() > 128 {
		return g.fail(expr, "integer promotion exceeds the built-in 128-bit types; use an explicit narrowing cast or big-integer implementation")
	}
	for i, operand := range []ast.Expression{expr.Left, expr.Right} {
		want := left
		if i == 1 {
			want = right
		}
		got, err := g.emitExpected(operand, want)
		if err != nil {
			return err
		}
		g.a.numericConvert(got, promoted)
	}
	return nil
}

func (g *gen) emitWideBinary(expr *ast.BinaryExpression, left, right, typ valType) (valType, error) {
	if expr.Operator == ".<<" || expr.Operator == ".>>" {
		return g.emitNumericOperation(func() (valType, error) {
			if _, err := g.emitExpected(expr.Left, left); err != nil {
				return valType{}, err
			}
			count, err := g.emitExpected(expr.Right, right)
			if err != nil {
				return valType{}, err
			}
			if !count.integer() {
				return valType{}, g.fail(expr.Right, "shift count must be an integer")
			}
			if count.kind == kindWide {
				g.a.invoke(0xb8, wideClass, "shiftCount", "("+wideDesc+")I", false)
				g.a.i2l()
			}
			if left.kind == kindLong {
				g.emitWidthShift(expr.Operator, left)
				return left, nil
			}
			g.a.iconst(boolInt(left.unsigned))
			name := "shiftLeft"
			if expr.Operator == ".>>" {
				name = "shiftRight"
			}
			g.a.invoke(0xb8, wideClass, name, "("+wideDesc+"JZ)"+wideDesc, false)
			return left, nil
		})
	}
	carrier := integerType(128, typ.unsigned)
	if typ.bits() > 128 {
		carrier = typ
	}
	if err := g.emitWideOperands(expr, left, right, carrier); err != nil {
		return valType{}, err
	}
	if expr.Operator == "/%" {
		return g.emitNumericOperation(func() (valType, error) {
			g.a.iconst(boolInt(typ.unsigned))
			g.a.invoke(0xb8, wideDivisionClass, "divide", "("+wideDesc+wideDesc+"Z)L"+wideDivisionClass+";", false)
			return g.emitTypedDivMod(typ)
		})
	}
	result, err := g.emitLoadedWide(expr.Operator, carrier, expr)
	if err != nil {
		return valType{}, err
	}
	return result, nil
}

func (g *gen) emitLoadedWide(op string, typ valType, at ast.Node) (valType, error) {
	if name := map[string]string{"+": "add", "-": "subtract", "*": "multiply", ".&": "and", ".|": "or", ".^": "xor"}[op]; name != "" {
		desc := "(" + wideDesc + wideDesc
		if op == "+" || op == "-" || op == "*" {
			g.a.iconst(boolInt(typ.unsigned))
			desc += "Z"
		}
		g.a.invoke(0xb8, wideClass, name, desc+")"+wideDesc, false)
		return typ, nil
	}
	return g.emitNumericOperation(func() (valType, error) {
		g.a.iconst(boolInt(typ.unsigned))
		if op != "//" && op != "%" && op != "/%" {
			return valType{}, g.fail(at, "unsupported wide integer operator %s", op)
		}
		if op == "//" || op == "%" {
			name := map[string]string{"//": "quotient", "%": "remainder"}[op]
			g.a.invoke(0xb8, wideDivisionClass, name, "("+wideDesc+wideDesc+"Z)"+wideDesc, false)
			return typ, nil
		}
		g.a.invoke(0xb8, wideDivisionClass, "divide", "("+wideDesc+wideDesc+"Z)L"+wideDivisionClass+";", false)
		return g.emitTypedDivMod(typ)
	})
}

// Integers compare by mathematical value, so u128 against a signed operand
// needs no wider type (spec 6.3.2).
func (g *gen) emitWideComparison(expr *ast.BinaryExpression, left, right, typ valType) error {
	if typ.bits() > 128 {
		if err := g.emitWideOperands(expr, left, right, integerType(128, false)); err != nil {
			return err
		}
		g.a.iconst(boolInt(left.unsigned))
		g.a.invoke(0xb8, wideClass, "compareMixed", "("+wideDesc+wideDesc+"Z)I", false)
		return g.emitBoolFromBranch(longTrueBranch[expr.Operator])
	}
	if err := g.emitWideOperands(expr, left, right, typ); err != nil {
		return err
	}
	g.a.iconst(boolInt(typ.unsigned))
	g.a.invoke(0xb8, wideClass, "compare", "("+wideDesc+wideDesc+"Z)I", false)
	return g.emitBoolFromBranch(longTrueBranch[expr.Operator])
}

func (g *gen) emitWideIntegerMethod(typ valType, mode, operation string) (valType, error) {
	op := map[string]int{"add": 0, "sub": 1, "mul": 2}[operation]
	desc := "(" + wideDesc + wideDesc
	if mode != "wrapping" {
		g.a.iconst(boolInt(typ.unsigned))
		desc += "Z"
	}
	g.a.iconst(op)
	g.a.invoke(0xb8, wideClass, mode, desc+"I)"+wideDesc, false)
	if mode != "checked" {
		return typ, nil
	}
	prefix := append([]vinfo(nil), g.a.stack...)
	empty, done := g.fresh("wide_checked_nil"), g.fresh("wide_checked_done")
	g.a.dup()
	g.a.ifNull(empty)
	g.makeSuccess(outcomeType(kindOption, typ))
	result := append([]vinfo(nil), g.a.stack...)
	g.a.gotoLabel(done)
	g.a.setStack(prefix)
	g.a.label(empty)
	g.a.popCat1()
	g.makeNil(outcomeType(kindOption, typ))
	g.a.setStack(result)
	g.a.label(done)
	return outcomeType(kindOption, typ), nil
}
