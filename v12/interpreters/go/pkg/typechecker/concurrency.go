package typechecker

import "able/interpreter-go/pkg/ast"

func (c *Checker) checkSpawnExpression(env *Environment, expr *ast.SpawnExpression) ([]Diagnostic, Type) {
	c.pushAsyncContext()
	c.taskBodyDepth++
	c.deferredDepth++
	// The task body is its own propagation context, like a lambda body: `!`
	// leaves the task, not the enclosing function, and its failure fails the
	// task's Future (value() and implicit evaluation surface it, §12.2), so
	// the enclosing return type need not accept it.
	defer c.enterTaskBody()()
	c.pushReturnType(nil)
	bodyDiags, bodyType := c.checkExpression(env, expr.Expression)
	// A propagated nil is the task's result (§12.2.2).
	for _, failure := range c.propagatedFailures() {
		if isNilType(failure) {
			bodyType = buildUnionType(bodyType, failure)
			break
		}
	}
	c.popReturnType()
	c.deferredDepth--
	c.taskBodyDepth--
	c.popAsyncContext()
	result := FutureType{Result: bodyType}
	c.infer.set(expr, result)
	return bodyDiags, result
}
