package graal

import "able/interpreter-go/pkg/ast"

// An interface may have no methods: `interface Commutative {}` states a promise
// that bounds can ask for (spec 10.1). Implementations are found through their
// methods here, so such an interface gets one that no program can name.
func addMarkerMethod(def *ast.InterfaceDefinition) {
	if len(def.Signatures) != 0 || len(def.BaseInterfaces) != 0 {
		return
	}
	var params []*ast.FunctionParameter
	if _, constructor := def.SelfTypePattern.(*ast.GenericTypeExpression); !constructor {
		params = []*ast.FunctionParameter{ast.NewFunctionParameter(ast.ID("self"), ast.Ty("Self"))}
	}
	marker := ast.NewFunctionSignature(ast.ID("$marks$"+def.ID.Name), params, ast.Ty("void"), nil, nil, ast.Block())
	ast.Walk(marker, func(node ast.Node) bool {
		inheritSyntaxSource(def, node)
		return true
	})
	def.Signatures = []*ast.FunctionSignature{marker}
}
