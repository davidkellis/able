package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Untyped source parameters specialize through the same generic pipeline as
// explicit type parameters. Derived annotations never mutate the shared AST.
func inferFunctionParameters(fn *ast.FunctionDefinition) *ast.FunctionDefinition {
	var copyFn *ast.FunctionDefinition
	for i, param := range fn.Params {
		if param == nil || paramTypeExpr(param) != nil {
			continue
		}
		if copyFn == nil {
			cloned := *fn
			cloned.Params = append([]*ast.FunctionParameter(nil), fn.Params...)
			cloned.GenericParams = append([]*ast.GenericParameter(nil), fn.GenericParams...)
			copyFn = &cloned
		}
		name := fmt.Sprintf("$argument_%d", i)
		cloned := *param
		cloned.ParamType = ast.Ty(name)
		copyFn.Params[i] = &cloned
		copyFn.GenericParams = append(copyFn.GenericParams, ast.NewGenericParameter(ast.ID(name), nil))
	}
	if copyFn != nil {
		return copyFn
	}
	return fn
}

// Synthesized argument types are inferred from values, never supplied in <>.
func explicitTypeParameters(parameters []*ast.GenericParameter) []*ast.GenericParameter {
	var source []*ast.GenericParameter
	for _, parameter := range parameters {
		if !strings.HasPrefix(parameter.Name.Name, "$argument_") {
			source = append(source, parameter)
		}
	}
	return source
}
