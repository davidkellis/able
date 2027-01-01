package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) openFieldReceiver(value valType) bool {
	return value.kind == kindFieldValue && value.openValue || g.inDynamicRealm() && containsOpenFieldCarrier(value, nil)
}

func (g *gen) emitMemberObject(expr *ast.MemberAccessExpression) (valType, error) {
	defer g.withoutValueContext()()
	if g.inDynamicRealm() && g.directDynamicResult(expr.Object) {
		return g.emitExpectedRaw(expr.Object, fieldValueType())
	}
	return g.emitExpr(expr.Object)
}

func containsOpenFieldCarrier(value valType, seen map[string]bool) bool {
	switch value.kind {
	case kindFieldValue:
		return true
	case kindOption, kindResult:
		return value.elem != nil && containsOpenFieldCarrier(*value.elem, seen)
	case kindUnion:
		if seen[value.class] {
			return false
		}
		if seen == nil {
			seen = map[string]bool{}
		}
		seen[value.class] = true
		if layout := unionValueLayout(value); layout != nil {
			for _, variant := range layout.variants {
				if containsOpenFieldCarrier(variant, seen) {
					return true
				}
			}
		}
	}
	return false
}

func (g *gen) openFieldName(expr *ast.MemberAccessExpression) (string, error) {
	switch name := expr.Member.(type) {
	case *ast.Identifier:
		return name.Name, nil
	case *ast.IntegerLiteral:
		if name.Value != nil && name.Value.Sign() >= 0 {
			return name.Value.String(), nil
		}
	}
	return "", g.fail(expr, "field access requires a name or nonnegative position")
}

// The erased host boundary keeps a semantic value. Generated nominal field
// projections preserve its actual width, identity and nested sum payloads.
func (g *gen) emitOpenFieldRead(expr *ast.MemberAccessExpression, receiver valType) (valType, error) {
	name, err := g.openFieldName(expr)
	if err != nil {
		return valType{}, err
	}
	if err := g.emitSemanticValue(receiver); err != nil {
		return valType{}, err
	}
	g.captureNativeMemberReceiver(expr)
	called := g.calledMember == expr && errorMethodName(name)
	return g.emitKernelOperation(func() (valType, error) {
		g.a.ldcString(name)
		g.a.iconst(boolInt(expr.Safe))
		if called {
			g.a.invoke(0xb6, fieldValueClass, "errorMethod", methodDesc(append([]valType{stringType(), boolType()}, g.pushErrorMemberTypes()...), fieldValueType()), true)
			return dynamicValueType(), nil
		}
		g.a.invoke(0xb6, fieldValueClass, "field", "(Ljava/lang/String;Z)"+fieldValueType().descriptor(), true)
		return dynamicValueType(), nil
	})
}

// pushErrorMemberTypes pushes the names of the types that ErrorMembers gives
// the methods of an error and their results.
func (g *gen) pushErrorMemberTypes() []valType {
	params := make([]valType, 0, 5)
	for _, typ := range []valType{callableShapeType(nil, stringType()), callableShapeType(nil, errorCauseType()), errorType(), nilType(), stringType()} {
		g.a.ldcString(typeIdentity(typ))
		params = append(params, stringType())
	}
	return params
}
