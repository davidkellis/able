package typechecker

import "able/interpreter-go/pkg/ast"

func (c *Checker) checkSpawnExpression(env *Environment, expr *ast.SpawnExpression) ([]Diagnostic, Type) {
	c.pushAsyncContext()
	c.taskBodyDepth++
	bodyDiags, bodyType := c.checkExpression(env, expr.Expression)
	c.taskBodyDepth--
	c.popAsyncContext()
	result := FutureType{Result: bodyType}
	c.infer.set(expr, result)
	return bodyDiags, result
}
