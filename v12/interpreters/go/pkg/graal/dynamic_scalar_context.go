package graal

import "able/interpreter-go/pkg/ast"

// Call-site semantic tags distinguish integer widths and characters even
// though they share JVM long or wide-integer carriers. Linking validates
// ordinary widening without losing signedness.
func dynamicScalarArgument(typ valType) bool {
	switch typ.kind {
	case kindFieldValue, kindString, kindBool, kindFloat, kindDouble, kindLong, kindWide, kindNil, kindUnit, kindFuture:
		return true
	}
	return false
}

func dynamicScalarTag(typ valType) string {
	switch typ.kind {
	case kindFuture:
		return dynamicFutureTag(typ)
	case kindFieldValue:
		return "encoded"
	case kindString:
		return "str"
	case kindBool:
		return "bool"
	case kindVoid:
		return "void"
	case kindUnit:
		return "unit"
	case kindNil:
		return "nil"
	default:
		return typ.carrierKey()
	}
}

func (g *gen) dynamicScalarResult() valType {
	if g.hinted {
		if !dynamicScalarArgument(g.hint) && g.hint.kind != kindVoid {
			return fieldValueType()
		}
		switch g.hint.kind {
		case kindFieldValue, kindString, kindBool, kindFloat, kindDouble, kindLong, kindWide, kindNil, kindUnit, kindFuture:
			return g.hint
		}
	}
	return longType()
}

// A formatting consumer does not assert the function's return type. Its linked
// target performs the actual scalar conversion and can change on redefinition.
func (g *gen) emitFormattedDynamic(expr ast.Expression) (bool, error) {
	call, ok := expr.(*ast.FunctionCall)
	if !ok {
		return false, nil
	}
	_, found, err := g.emitDynScalarCall(call, "format")
	return found, err
}

func (g *gen) emitPrintArgument(expr ast.Expression) (valType, error) {
	if found, err := g.emitFormattedDynamic(expr); found || err != nil {
		return stringType(), err
	}
	return g.emitHandle(expr)
}

func (g *gen) emitInterpolationPart(expr ast.Expression) error {
	if found, err := g.emitFormattedDynamic(expr); found || err != nil {
		return err
	}
	typ, err := g.emitExpr(expr)
	if err != nil {
		return err
	}
	return g.stringify(expr, typ)
}
