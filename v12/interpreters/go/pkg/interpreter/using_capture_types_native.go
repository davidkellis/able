//go:build !(js && wasm)

package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// staticLiteralTypeArguments returns the type arguments the checker inferred
// for a struct or map literal: for each one, the enclosing code's type
// parameter it names ("" for any other type) and its type expression.
func (i *Interpreter) staticLiteralTypeArguments(node ast.Node, count int) ([]string, []ast.TypeExpression, bool) {
	var args []typechecker.Type
	switch typ := i.runtimeInferenceFactsSnapshot()[node].(type) {
	case typechecker.StructInstanceType:
		args = typ.TypeArgs
	case typechecker.AppliedType:
		args = typ.Arguments
	case typechecker.MapType:
		args = []typechecker.Type{typ.Key, typ.Value}
	}
	if len(args) != count {
		return nil, nil, false
	}
	params := make([]string, count)
	exprs := make([]ast.TypeExpression, count)
	for index, arg := range args {
		if param, ok := arg.(typechecker.TypeParameterType); ok {
			params[index] = param.ParameterName
		}
		exprs[index] = inferredTypeExpression(arg)
	}
	return params, exprs, true
}
