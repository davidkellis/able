package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Collection uses ordinary for lowering, including the iterator's defining
// sentinel and close/ensure behavior. No container names select this path.
func (g *gen) awaitCollection(expr *ast.AwaitExpression) (ast.Expression, error) {
	if block := g.awaitCollections[expr]; block != nil {
		return block, nil
	}
	if _, literal := expr.Expression.(*ast.ArrayLiteral); literal {
		return expr.Expression, nil
	}
	typ, err := g.inferHandleType(expr.Expression)
	if err != nil || typ.kind == kindArray {
		return expr.Expression, err
	}
	element, known := g.iteratorValueElement(typ)
	if !known {
		produced := ast.NewFunctionCall(constructMember(expr.Expression, "Iterable", "iterator"), nil, nil, false)
		iterator, err := g.inferHandleType(produced)
		if err != nil {
			return nil, g.fail(expr, "await iterable needs an Iterator: %v", err)
		}
		element, known = g.iteratorValueElement(iterator)
	}
	if !known {
		return expr.Expression, nil
	}
	annotation, ok := resolvedTypeExpression(arrayType(element))
	if !ok {
		return nil, g.fail(expr, "await iterable element type is unavailable")
	}
	if g.awaitCollections == nil {
		g.awaitCollections = map[*ast.AwaitExpression]*ast.BlockExpression{}
	}
	name := fmt.Sprintf("$await_collection_%d", len(g.awaitCollections))
	values, item := ast.ID(name), ast.ID(name+"_item")
	decl := ast.NewAssignmentExpression(ast.AssignmentDeclare, ast.NewTypedPattern(values, annotation), ast.Arr())
	append := ast.NewFunctionCall(ast.Member(values, "push"), []ast.Expression{item}, nil, false)
	loop := ast.NewForLoop(item, expr.Expression, ast.NewBlockExpression([]ast.Statement{append}))
	block := ast.NewBlockExpression([]ast.Statement{decl, loop, values})
	ast.SetSpan(block, expr.Span())
	g.awaitCollections[expr] = block
	return block, nil
}
