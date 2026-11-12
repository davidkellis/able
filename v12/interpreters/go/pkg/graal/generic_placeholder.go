package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

var genericPlaceholders map[ast.Expression]*ast.LambdaExpression

// Truthiness places no restriction on the operand type. Leave placeholder
// parameters generic and specialize the ordinary closure at each typed use.
func truthyPlaceholder(expr ast.Expression) bool {
	switch value := expr.(type) {
	case *ast.BinaryExpression:
		return value.Operator == "||" || value.Operator == "&&"
	case *ast.UnaryExpression:
		return value.Operator == ast.UnaryOperatorNot
	}
	return false
}

func genericPlaceholder(expr, body ast.Expression, arity int) *ast.LambdaExpression {
	if lambda := genericPlaceholders[expr]; lambda != nil {
		return lambda
	}
	if genericPlaceholders == nil {
		genericPlaceholders = map[ast.Expression]*ast.LambdaExpression{}
	}
	names := map[string]bool{}
	ast.Walk(expr, func(node ast.Node) bool {
		if id, ok := node.(*ast.Identifier); ok {
			names[id.Name] = true
		}
		return true
	})
	prefix := "__placeholder"
	for {
		collision := false
		for i := 1; i <= arity; i++ {
			collision = collision || names[fmt.Sprintf("%sParam%d", prefix, i)] || names[fmt.Sprintf("%sType%d", prefix, i)]
		}
		if !collision {
			break
		}
		prefix += "_"
	}
	params := make([]*ast.FunctionParameter, arity)
	generics := make([]*ast.GenericParameter, arity)
	for i := 0; i < arity; i++ {
		name := fmt.Sprintf("%sType%d", prefix, i+1)
		params[i] = ast.NewFunctionParameter(ast.ID(fmt.Sprintf("%sParam%d", prefix, i+1)), ast.Ty(name))
		generics[i] = ast.NewGenericParameter(ast.ID(name), nil)
	}
	lambda := ast.NewLambdaExpression(params, rewriteNamedPlaceholder(body, prefix+"Param"), nil, generics, nil, true)
	ast.SetSpan(lambda, expr.Span())
	genericPlaceholders[expr] = lambda
	return lambda
}
