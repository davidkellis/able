package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) openIndexReceiver(expr *ast.IndexExpression) bool {
	if g.directDynamicResult(expr.Object) {
		return true
	}
	value, err := g.inferUnhinted(expr.Object)
	return err == nil && (g.openFieldReceiver(value) || g.inDynamicRealm() && g.unindexable(value, expr))
}

// Dynamic code is unchecked (spec 6.10): indexing a value that has no Index
// implementation raises when it runs.
func (g *gen) unindexable(value valType, expr *ast.IndexExpression) bool {
	switch value.kind {
	case kindArray, kindNever, kindVoid, kindDyn:
		return false
	}
	candidate, err := g.protocolMethod(value, "Index", "get", []ast.Expression{expr.Index}, expr)
	return err == nil && candidate == nil
}

func (g *gen) emitOpenIndexRead(expr *ast.IndexExpression) (valType, error) {
	receiver, err := g.emitExpectedRaw(expr.Object, fieldValueType())
	if err != nil {
		return valType{}, err
	}
	if err := g.emitSemanticValue(receiver); err != nil {
		return valType{}, err
	}
	g.a.invoke(0xb6, fieldValueClass, "valueView", "()"+fieldValueType().descriptor(), true)
	if err := g.emitBoundaryValue(expr.Index); err != nil {
		return valType{}, err
	}
	return g.emitKernelOperation(func() (valType, error) {
		g.a.invoke(0xb6, fieldValueClass, "index", methodDesc([]valType{fieldValueType()}, fieldValueType()), true)
		return dynamicValueType(), nil
	})
}
