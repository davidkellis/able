package graal

import "able/interpreter-go/pkg/ast"

// upcastArrayLiteral types an array literal where `Array (P C)` is expected and
// C is still open: each element fixes C through its implementation of P and is
// then viewed as `P C`. bind and resolve work in the declaring scope.
func (g *gen) upcastArrayLiteral(value ast.Expression, declared ast.TypeExpression, ifaces map[string]*ifaceLayout, params map[string]bool, bound map[string]valType, bind func(ast.TypeExpression, valType, map[string]valType) error, resolve func(ast.TypeExpression, map[string]valType) (valType, error)) (valType, bool) {
	literal, ok := value.(*ast.ArrayLiteral)
	array, applied := declared.(*ast.GenericTypeExpression)
	if !ok || !applied || len(literal.Elements) == 0 || len(array.Arguments) != 1 {
		return valType{}, false
	}
	element, applied := array.Arguments[0].(*ast.GenericTypeExpression)
	if name, _ := typeNameOf(array.Base); !applied || name != "Array" {
		return valType{}, false
	}
	if name, ok := typeNameOf(element.Base); !ok || params[name] || ifaces[name] == nil {
		return valType{}, false
	}
	defer g.withoutValueContext()()
	trial := copyEnv(bound)
	types := make([]valType, len(literal.Elements))
	for i, item := range literal.Elements {
		typ, err := g.inferHandleType(item)
		if err != nil || bind(element, typ, trial) != nil {
			return valType{}, false
		}
		types[i] = typ
	}
	want, err := resolve(element, trial)
	if err != nil {
		return valType{}, false
	}
	for _, typ := range types {
		if !g.assignable(typ, want) {
			return valType{}, false
		}
	}
	return g.trackArray(arrayType(want)), true
}
