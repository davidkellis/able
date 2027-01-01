package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) awaitResultType(expr *ast.AwaitExpression) (valType, error) {
	if g.openAwaitOf(expr) != nil {
		return dynamicValueType(), nil
	}
	_, typ, found, err := g.sourceAwaitArms(expr)
	if !found && err == nil {
		err = g.awaitOperandFailure(expr)
	}
	return typ, err
}
