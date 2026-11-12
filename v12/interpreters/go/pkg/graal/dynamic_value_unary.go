package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) emitDynamicUnary(expr *ast.UnaryExpression) (valType, bool, error) {
	if expr.Operator != ast.UnaryOperatorNegate && expr.Operator != ast.UnaryOperatorBitNot {
		return valType{}, false, nil
	}
	typ, err := g.inferType(expr.Operand)
	if err != nil || !containsOpenFieldCarrier(typ, nil) && !g.directDynamicResult(expr.Operand) {
		return valType{}, false, err
	}
	class := fmt.Sprintf("able/prog/DynamicUnary_%x", []byte(expr.Operator))
	found := false
	for _, known := range lambdaClasses {
		found = found || known.name == class
	}
	if !found {
		body, err := g.dynamicUnaryHelper(class, expr)
		if err != nil {
			return valType{}, true, err
		}
		lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	}
	if err := g.emitComparisonValue(expr.Operand); err != nil {
		return valType{}, true, err
	}
	g.a.aconstNull()
	g.a.checkcast(fieldValueClass)
	result, err := g.emitNumericOperation(func() (valType, error) {
		g.a.invoke(0xb8, class, "apply", methodDesc([]valType{fieldValueType(), fieldValueType()}, fieldValueType()), false)
		return fieldValueType(), nil
	})
	return result, true, err
}

func (g *gen) dynamicUnaryHelper(class string, expr *ast.UnaryExpression) ([]byte, error) {
	pool := newConstPool()
	a, context := g.dynamicOperatorFrame(pool)
	entry := append([]vinfo(nil), a.locals...)
	for _, typ := range dynamicOperatorTypes(fieldValueType(), "-") {
		if expr.Operator == ast.UnaryOperatorBitNot && !typ.integer() {
			continue
		}
		next := context.fresh("dynamic_unary_next")
		context.dynamicTypeGuard(0, typ, next)
		bound := context.allocSlot(typ)
		a.aload(0)
		a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
		context.unbox(typ)
		context.store(bound.slot, typ)
		context.bindings["$operand"] = bound
		operation := ast.NewUnaryExpression(expr.Operator, ast.ID("$operand"))
		inheritSyntaxSource(expr, operation)
		value, err := context.emitExpr(operation)
		if err != nil {
			return nil, err
		}
		if err := context.emitSemanticValue(value); err != nil {
			return nil, err
		}
		a.areturn()
		a.setStack(nil)
		a.locals = append([]vinfo(nil), entry...)
		a.label(next)
	}
	context.emitOpenUnaryFallback(expr)
	apply, err := a.finish(0x0009, "apply", methodDesc([]valType{fieldValueType(), fieldValueType()}, fieldValueType()))
	if err != nil {
		return nil, err
	}
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool, methods: []methodInfo{apply}}).bytes(), nil
}
