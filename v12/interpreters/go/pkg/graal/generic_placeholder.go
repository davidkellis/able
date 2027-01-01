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

// callWithUsing reports a call whose `using` clause selects what its arguments
// carry into parameters of interface type: the conversion belongs to the call,
// so the placeholders keep the types that they are called with.
func callWithUsing(expr ast.Expression) bool {
	call, ok := expr.(*ast.FunctionCall)
	return ok && len(call.Using) != 0
}

// passesPlaceholderTo reports a call that passes a placeholder, whose inferred
// type is in types, as an argument of a type for which want holds.
func passesPlaceholderTo(call *ast.FunctionCall, types []valType, want func(valType) bool) bool {
	for _, arg := range call.Arguments {
		if placeholder, ok := arg.(*ast.PlaceholderExpression); ok {
			if index, err := placeholderIndex(placeholder); err == nil && index >= 1 && index <= len(types) && want(types[index-1]) {
				return true
			}
		}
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
