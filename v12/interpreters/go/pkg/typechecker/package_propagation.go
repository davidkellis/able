package typechecker

import "able/interpreter-go/pkg/ast"

// packageLevelPropagation rejects `!` outside every function and lambda body
// (§11.2.2): no function receives the failure.
func packageLevelPropagation(module *ast.Module) []Diagnostic {
	var diags []Diagnostic
	for _, stmt := range module.Body {
		ast.Walk(stmt, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.FunctionDefinition, *ast.LambdaExpression, *ast.ImplementationDefinition,
				*ast.MethodsDefinition, *ast.InterfaceDefinition, *ast.ExternFunctionBody:
				return false
			case *ast.PropagationExpression:
				diags = append(diags, Diagnostic{
					Message: "typechecker: `!` at package level has no enclosing function to receive the failure; handle it with or, else or match",
					Node:    n,
				})
			}
			return true
		})
	}
	return diags
}
