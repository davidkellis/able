package graal

import "able/interpreter-go/pkg/ast"

// Native array reads keep their success payload unboxed. Propagation handles
// the bounds Error at the read itself, before inspecting payload alternatives.
func (g *gen) nativeIndexPayload(expr ast.Expression) (valType, bool) {
	index, ok := expr.(*ast.IndexExpression)
	if !ok {
		return valType{}, false
	}
	value, err := g.inferUnhinted(index.Object)
	if err != nil || value.kind != kindArray || value.elem == nil {
		return valType{}, false
	}
	return *value.elem, true
}

// Consume an already evaluated receiver/key pair. Only this read's bounds
// failure leaves early (see emitIndexFailure); exceptions from evaluating either operand still raise.
func (g *gen) emitPropagatingArrayRead(array valType, at ast.Node) (valType, error) {
	return g.emitNativeArrayRead(array, at, true)
}

// emitIndexFailure leaves an `xs[i]!` or `xs[i]!!` with the IndexError on the
// stack. Runtime-defined code is not checked before it runs, so there `!`
// raises where the return type has no room for the Error.
func (g *gen) emitIndexFailure(elem valType, at ast.Node) error {
	if g.unwrappingIndex || g.inDynamicRealm() && !g.assignable(errorType(), g.fn.ret) {
		g.wrapRaised()
		return nil
	}
	return g.emitPropagatedFailure(errorType(), outcomeType(kindResult, elem), at)
}
