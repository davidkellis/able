package graal

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

func (g *gen) castType(expr *ast.TypeCastExpression) (valType, error) {
	if expr == nil || expr.TargetType == nil {
		return valType{}, g.fail(expr, "cast is missing a type")
	}
	target, err := g.testedType(expr.TargetType)
	if err != nil || !expr.Optional {
		return target, err
	}
	return outcomeType(kindOption, valueType(target)), nil // `as?`
}

// castOperandContext is the expected type of the operand: the target types an
// array or map literal that is open.
func (g *gen) castOperandContext(expr *ast.TypeCastExpression) (valType, bool) {
	if typechecker.CastTypesLiteral(expr.Expression) {
		target, err := g.testedType(expr.TargetType)
		return target, err == nil
	}
	if !typechecker.OpenCallExpression(expr.Expression) {
		return valType{}, false
	}
	target, err := g.testedType(expr.TargetType)
	if err != nil || target.numeric() {
		return valType{}, false
	}
	own, err := g.inferType(expr.Expression)
	if err != nil || own.kind == kindFieldValue || g.assignable(own, target) {
		return valType{}, false
	}
	typed, err := g.inferReceiverExpected(expr.Expression, target)
	return target, err == nil && typed.same(target)
}

func (g *gen) emitCast(expr *ast.TypeCastExpression) (valType, error) {
	target, err := g.castType(expr)
	if err != nil {
		return valType{}, err
	}
	if planned := g.castMatches[expr]; planned != nil {
		got, err := g.emitExpr(planned)
		if err != nil {
			return valType{}, err
		}
		return target, g.coerce(got, target, expr)
	}
	if done, err := g.emitTruncatedQuotient(expr, target); done || err != nil {
		return target, err
	}
	var got valType
	if target.numeric() && !target.character && g.directDynamicResult(expr.Expression) {
		got, err = g.emitExpectedRaw(expr.Expression, fieldValueType())
	} else {
		// The cast's operand has no expected type (spec §6.1.1): the cast
		// target and any enclosing context do not type its numbers.
		previous, hinted := g.hint, g.hinted
		g.hint, g.hinted = g.castOperandContext(expr)
		got, err = g.emitExpr(expr.Expression)
		g.hint, g.hinted = previous, hinted
	}
	if err != nil {
		return valType{}, err
	}
	if got.kind == kindFieldValue && target.numeric() && !target.character {
		return target, g.emitDynamicNumericCast(target, expr)
	}
	return g.emitCastValue(got, target, expr)
}

func (g *gen) emitCastValue(got, target valType, at ast.Node) (valType, error) {
	if g.assignable(got, target) {
		return target, g.coerce(got, target, at)
	}
	if target.kind == kindWide && got.floating() {
		g.a.numericConvert(got, doubleType())
		g.a.iconst(boolInt(target.unsigned))
		g.a.invoke(0xb8, wideClass, "fromFloat", "(DZ)"+target.descriptor(), false)
		return target, nil
	}
	if got.integer() && target.integer() && (got.kind == kindWide || target.kind == kindWide) {
		g.a.numericConvert(got, target)
		if target.kind == kindLong {
			g.wrapInteger(target)
		}
		return target, nil
	}
	if got.numeric() && target.floating() {
		g.a.numericConvert(got, target)
		return target, nil
	}
	if got.floating() && target.kind == kindLong && !target.character {
		if target.unsigned && target.bits() == 64 {
			g.a.numericConvert(got, doubleType())
			g.a.invoke(0xb8, "able/prog/Numerics", "floatToUnsigned", "(D)J", false)
		} else {
			// Inlining can expose arithmetic even behind a source identifier.
			// Guard converted endpoints without duplicating that producer.
			g.emitFloatToLong(got)
			g.checkIntegerRange(target)
		}
		return target, nil
	}
	if got.kind == kindLong && target.kind == kindLong && !got.character && !target.character {
		g.wrapInteger(target)
		return target, nil
	}
	if got.same(target) {
		return target, nil
	}
	if target.kind == kindInterface {
		return target, g.emitCheckedInterfaceCast(got, target, at)
	}
	if g.implementsError(got) && target.kind == kindStruct {
		return target, g.emitErrorPayloadCast(got, target, at)
	}
	if target.kind == kindInterface && target.class != errorClass && got.kind != kindInterface && typeImplementsClass(got, target.class, g.structs) {
		return target, g.emitInterfaceView(got, target, at)
	}
	if target.kind == kindInterface && (got.kind == kindStruct || got.kind == kindInterface) && typeImplementsClass(got, target.class, g.structs) {
		g.a.checkcast(target.class)
		return target, nil
	}
	return valType{}, g.fail(at, "this cast is not lowered yet")
}
