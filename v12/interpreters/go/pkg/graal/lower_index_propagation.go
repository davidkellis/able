package graal

import "able/interpreter-go/pkg/ast"

// Native array reads keep their success payload unboxed. Propagation handles
// the bounds Error at the read itself, before inspecting payload alternatives.
func (g *gen) nativeIndexPayload(expr ast.Expression) (valType, bool) {
	index, ok := expr.(*ast.IndexExpression)
	if !ok {
		return valType{}, false
	}
	value, err := g.inferType(index.Object)
	if err != nil || value.kind != kindArray || value.elem == nil {
		return valType{}, false
	}
	return *value.elem, true
}

// Consume an already evaluated receiver/key pair. Only this read's bounds
// failure returns early; exceptions from evaluating either operand still raise.
func (g *gen) emitPropagatingArrayRead(array valType, at ast.Node) (valType, error) {
	return g.emitNativeArrayRead(array, at, true)
}
