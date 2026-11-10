package typechecker

import "able/interpreter-go/pkg/ast"

func (c *Checker) localFunctionBodyResult(body *ast.BlockExpression, tail Type) Type {
	results := []Type{tail}
	ast.Walk(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FunctionDefinition, *ast.LambdaExpression, *ast.SpawnExpression, *ast.IteratorLiteral:
			return false
		case *ast.ReturnStatement:
			if result, checked := c.infer.get(n); checked {
				results = append(results, result)
			}
			return false
		}
		return true
	})
	return buildUnionType(results...)
}
