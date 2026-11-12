package graal

import "able/interpreter-go/pkg/ast"

// An unannotated binding captures a value, not a consumer-selected return lane.
// Native/static expressions keep their ordinary carrier and flow inference.
func (g *gen) inferStoredValue(expr ast.Expression) (valType, error) {
	if ret, native := g.nativeDynamicResult(expr); native {
		return ret, nil
	}
	if g.directDynamicResult(expr) {
		return dynamicValueType(), nil
	}
	return g.inferHandleType(expr)
}
