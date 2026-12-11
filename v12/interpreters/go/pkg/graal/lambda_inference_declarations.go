package graal

import "able/interpreter-go/pkg/ast"

// The callable probe has no imported declaration environment. Its speculative
// generic inference must not change declarations or call syntax used by the
// JVM lowerer. Only the requested lambda annotations escape the probe.
func preserveLambdaProbeDeclarations(module *ast.Module) func() {
	var restore []func()
	ast.Walk(module, func(node ast.Node) bool {
		switch declaration := node.(type) {
		case *ast.FunctionCall:
			arguments := declaration.TypeArguments
			restore = append(restore, func() { declaration.TypeArguments = arguments })
		case *ast.FunctionDefinition:
			parameters, inferred, where := declaration.GenericParams, declaration.InferredGenericParams, declaration.WhereClause
			restore = append(restore, func() {
				declaration.GenericParams, declaration.InferredGenericParams, declaration.WhereClause = parameters, inferred, where
			})
		case *ast.FunctionSignature:
			parameters, inferred, where := declaration.GenericParams, declaration.InferredGenericParams, declaration.WhereClause
			restore = append(restore, func() {
				declaration.GenericParams, declaration.InferredGenericParams, declaration.WhereClause = parameters, inferred, where
			})
		case *ast.ImplementationDefinition:
			parameters, where := declaration.GenericParams, declaration.WhereClause
			restore = append(restore, func() { declaration.GenericParams, declaration.WhereClause = parameters, where })
		case *ast.MethodsDefinition:
			parameters, where := declaration.GenericParams, declaration.WhereClause
			restore = append(restore, func() { declaration.GenericParams, declaration.WhereClause = parameters, where })
		case *ast.StructDefinition:
			// The probe checks one module without its imports, so it would
			// read imported and kernel type names as implicit parameters.
			parameters, where := declaration.GenericParams, declaration.WhereClause
			restore = append(restore, func() { declaration.GenericParams, declaration.WhereClause = parameters, where })
		}
		return true
	})
	return func() {
		for _, apply := range restore {
			apply()
		}
	}
}
