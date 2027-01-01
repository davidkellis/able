package graal

import "able/interpreter-go/pkg/ast"

// The type expected of a match is that of its arms, not of what it looks at.
func (g *gen) matchInputType(expr *ast.MatchExpression) (valType, error) {
	defer g.withoutValueContext()()
	if g.directDynamicResult(expr.Subject) {
		return fieldValueType(), nil
	}
	return g.inferType(expr.Subject)
}

func (g *gen) emitMatchInput(expr *ast.MatchExpression) (valType, error) {
	defer g.withoutValueContext()()
	if g.directDynamicResult(expr.Subject) {
		typ, _, err := g.emitDynScalarCall(expr.Subject.(*ast.FunctionCall), "value")
		return typ, err
	}
	return g.emitExpr(expr.Subject)
}
