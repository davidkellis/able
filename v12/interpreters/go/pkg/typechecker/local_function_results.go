package typechecker

import "able/interpreter-go/pkg/ast"

func (c *Checker) localFunctionBodyResult(body ast.Node, tail Type) Type {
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
	return buildUnionType(c.withoutOpenDuplicates(results)...)
}

// inferredBodyResult is an omitted return type (§7.1.1, §11.2.2): the tail and
// `return` values, plus the failure members `!` returns from the body.
func (c *Checker) inferredBodyResult(body ast.Node, tail Type) Type {
	result := c.localFunctionBodyResult(body, tail)
	failures := c.propagatedFailures()
	if result == nil || isUnknownType(result) || len(failures) == 0 {
		return result
	}
	return buildUnionType(append([]Type{result}, failures...)...)
}
