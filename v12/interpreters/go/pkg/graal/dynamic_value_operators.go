package graal

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Only explicit open boundaries use semantic operands. Every selected leaf is
// emitted by the ordinary primitive lowerer, including promotion and errors.
func (g *gen) dynamicArithmeticTypes(expr *ast.BinaryExpression) ([2]valType, bool, error) {
	var types [2]valType
	if !arithmetic(expr.Operator) {
		return types, false, nil
	}
	left, err := g.possibleOpenValue(expr.Left)
	if err != nil {
		return types, false, err
	}
	right, err := g.possibleOpenValue(expr.Right)
	if err != nil || !left && !right {
		return types, false, err
	}
	if !g.directDynamicResult(expr.Left) {
		left, err := g.inferType(expr.Left)
		if err != nil || !g.foreignStruct(left) && !dynamicPrimitiveOperand(g.dynamicOperatorType(left)) {
			return types, false, err
		}
	}
	open := false
	for i, operand := range []ast.Expression{expr.Left, expr.Right} {
		var err error
		types[i], err = g.inferType(operand)
		if err != nil {
			return types, false, err
		}
		if g.directDynamicResult(operand) || g.foreignStruct(types[i]) {
			types[i] = fieldValueType()
		}
		open = open || containsOpenFieldCarrier(types[i], nil)
	}
	return types, open, nil
}

// Do not recursively infer every static binary tree merely to rule out a
// dynamic boundary. Comparisons and logical negation always produce bool.
func (g *gen) possibleOpenValue(expr ast.Expression) (bool, error) {
	if g.directDynamicResult(expr) {
		return true, nil
	}
	switch n := expr.(type) {
	case *ast.LambdaExpression, *ast.PlaceholderExpression:
		return false, nil // The callable consumer supplies their parameter context.
	case *ast.BinaryExpression:
		if isComparison(n.Operator) {
			return false, nil
		}
		left, err := g.possibleOpenValue(n.Left)
		if err != nil || left {
			return left, err
		}
		return g.possibleOpenValue(n.Right)
	case *ast.UnaryExpression:
		if n.Operator == ast.UnaryOperatorNot {
			return false, nil
		}
		return g.possibleOpenValue(n.Operand)
	}
	typ, err := g.inferType(expr)
	// Missing contextual information is not evidence of an open value. Let
	// the ordinary callable/protocol consumer supply context and diagnostics.
	return err == nil && g.openOperand(typ), nil
}

func dynamicPrimitiveOperand(typ valType) bool {
	if containsOpenFieldCarrier(typ, nil) || typ.numeric() && !typ.character || typ.kind == kindString {
		return true
	}
	if typ.kind != kindUnion {
		return false
	}
	variants := numericUnionVariants(typ)
	for _, variant := range variants {
		if !variant.numeric() || variant.character {
			return false
		}
	}
	return len(variants) != 0
}

func dynamicOperatorTypes(typ valType, op string) []valType {
	if containsOpenFieldCarrier(typ, nil) {
		var types []valType
		for _, primitive := range fieldPatternPrimitives() {
			if primitive.numeric() && !primitive.character || op == "+" && primitive.kind == kindString {
				types = append(types, primitive)
			}
		}
		return types
	}
	return numericUnionVariants(typ)
}

func (g *gen) emitDynamicArithmetic(expr *ast.BinaryExpression) (valType, bool, error) {
	types, open, err := g.dynamicArithmeticTypes(expr)
	if err != nil || !open {
		return valType{}, false, err
	}
	operands := []ast.Expression{expr.Left, expr.Right}
	key := expr.Operator + ":" + typeIdentity(types[0]) + ":" + typeIdentity(types[1])
	var literals [2]bool
	for i, operand := range operands {
		if value := integerLiteralValue(operand); value != nil && untypedInteger(operand) {
			literals[i] = true
			key += fmt.Sprintf(":literal%d=%s", i, value)
		}
	}
	sum := sha256.Sum256([]byte(key))
	class := fmt.Sprintf("able/prog/DynamicBinary_%x", sum[:12])
	found := false
	for _, known := range lambdaClasses {
		found = found || known.name == class
	}
	if !found {
		body, err := g.dynamicArithmeticHelper(class, expr, types, literals)
		if err != nil {
			return valType{}, true, err
		}
		lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	}
	for i, operand := range operands {
		if literals[i] {
			// A pure literal adopts the selected operand context in the helper.
			g.a.aconstNull()
			g.a.checkcast(fieldValueClass)
		} else if i == 0 {
			if err := g.emitComparisonValue(operand); err != nil {
				return valType{}, true, err
			}
		} else {
			value, err := g.emitExpectedRaw(operand, fieldValueType())
			if err != nil {
				return valType{}, true, err
			}
			if err := g.emitSemanticValue(value); err != nil {
				return valType{}, true, err
			}
		}
	}
	result, err := g.emitNumericOperation(func() (valType, error) {
		g.a.invoke(0xb8, class, "apply", methodDesc([]valType{fieldValueType(), fieldValueType()}, fieldValueType()), false)
		return fieldValueType(), nil
	})
	return result, true, err
}

func (g *gen) dynamicArithmeticHelper(class string, expr *ast.BinaryExpression, types [2]valType, literals [2]bool) ([]byte, error) {
	pool := newConstPool()
	var methods []methodInfo
	desc := methodDesc([]valType{fieldValueType(), fieldValueType()}, fieldValueType())
	first := 0
	if literals[0] {
		first = 1
	}
	a, context := g.dynamicOperatorFrame(pool)
	if first == 1 {
		a.aload(1)
		a.invoke(0xb6, fieldValueClass, "valueView", "()"+fieldValueType().descriptor(), true)
		a.astore(1, fieldValueClass)
	}
	entry := append([]vinfo(nil), a.locals...)
	for i, typ := range dynamicOperatorTypes(types[first], expr.Operator) {
		next := context.fresh("dynamic_type_next")
		context.dynamicTypeGuard(first, typ, next)
		name := fmt.Sprintf("leaf_%d", i)
		a.aload(0)
		a.aload(1)
		if !literals[1] && first == 0 {
			a.invoke(0xb6, fieldValueClass, "valueView", "()"+fieldValueType().descriptor(), true)
		}
		a.invoke(0xb8, class, name, desc, false)
		a.areturn()
		a.setStack(nil)
		a.locals = append([]vinfo(nil), entry...)
		a.label(next)
		method, err := g.dynamicArithmeticLeaf(pool, name, desc, expr, types, literals, first, typ)
		if err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	if err := context.emitOpenBinaryFallback(expr, literals); err != nil {
		return nil, err
	}
	apply, err := a.finish(0x0009, "apply", desc)
	if err != nil {
		return nil, err
	}
	methods = append(methods, apply)
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool, methods: methods}).bytes(), nil
}

func (g *gen) dynamicOperatorFrame(pool *constPool) (*assembler, *gen) {
	a := newAssembler(pool)
	a.noteLocal(0, fieldValueType().vinfo())
	a.noteLocal(1, fieldValueType().vinfo())
	context := g.callableConversionContext(a, 2)
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	context.planArithmeticScratch()
	a.growLocals(context.totalSlots)
	context.zeroArithmeticScratch()
	context.nextSlot = context.totalSlots
	context.bindings, context.overlay = map[string]binding{}, nil
	context.hint, context.hinted = valType{}, false
	context.boxed, context.localVersions = nil, nil
	return a, context
}

func (g *gen) dynamicTypeGuard(slot int, typ valType, miss string) {
	g.a.aload(slot)
	g.a.getfield(fieldValueClass, "identity", "Ljava/lang/String;")
	g.a.ldcString(typeIdentity(typ))
	g.a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
	g.a.ifBranch(0x99, miss)
}

func (g *gen) dynamicOperatorFailure(op string) {
	g.a.ldcString("incompatible dynamic operands for " + op)
	g.emitStringRaise()
}

func (g *gen) dynamicArithmeticLeaf(pool *constPool, name, desc string, expr *ast.BinaryExpression, types [2]valType, literals [2]bool, first int, selected valType) (methodInfo, error) {
	a, context := g.dynamicOperatorFrame(pool)
	entry := append([]vinfo(nil), a.locals...)
	second := 1 - first
	choices := dynamicOperatorTypes(types[second], expr.Operator)
	if literals[second] {
		choices = []valType{types[second]}
	}
	for _, other := range choices {
		next := context.fresh("dynamic_other_next")
		if !literals[second] {
			context.dynamicTypeGuard(second, other, next)
		}
		actuals := [2]valType{}
		actuals[first], actuals[second] = selected, other
		operation := ast.Bin(expr.Operator, ast.ID("$left"), ast.ID("$right"))
		inheritSyntaxSource(expr, operation)
		valid := selected.numeric() && other.numeric() && !selected.character && !other.character
		if selected.kind == kindString && other.kind == kindString && expr.Operator == "+" {
			valid = true
		}
		for i, operand := range []ast.Expression{expr.Left, expr.Right} {
			if literals[i] {
				if i == 0 {
					operation.Left = operand
				} else {
					operation.Right = operand
				}
				if actuals[1-i].integer() && !countOperator(expr.Operator) {
					actuals[i] = actuals[1-i]
					valid = valid && integerFits(integerLiteralValue(operand), actuals[i])
				}
				continue
			}
			typ := actuals[i]
			bound := context.allocSlot(typ)
			a.aload(i)
			a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
			context.unbox(typ)
			context.store(bound.slot, typ)
			context.bindings[[]string{"$left", "$right"}[i]] = bound
		}
		switch expr.Operator {
		case "//", "%", "/%", ".&", ".|", ".^", ".<<", ".>>":
			valid = valid && actuals[0].integer() && actuals[1].integer()
		case "^":
			valid = valid && (actuals[0].floating() || actuals[1].integer())
		}
		promotion := numericPromotion(actuals[0], actuals[1], expr.Operator)
		valid = valid && (!promotion.integer() || promotion.bits() <= 128)
		if valid {
			value, err := context.emitBinary(operation)
			if err != nil {
				return methodInfo{}, err
			}
			if err := context.emitSemanticValue(value); err != nil {
				return methodInfo{}, err
			}
			a.areturn()
		} else {
			context.dynamicOperatorFailure(expr.Operator)
		}
		a.setStack(nil)
		a.locals = append([]vinfo(nil), entry...)
		a.label(next)
	}
	context.dynamicOperatorFailure(expr.Operator)
	return a.finish(0x000a, name, desc)
}
