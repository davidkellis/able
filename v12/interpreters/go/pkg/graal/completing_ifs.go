package graal

import "able/interpreter-go/pkg/ast"

// noteCompletingIfs marks the `if`s without `else` that give the result of a
// callable returning a union with void but without nil, such as `!void`: not
// running a branch then completes the callable, as it does for `-> void`.
func (g *gen) noteCompletingIfs(body *ast.BlockExpression) {
	g.completingIfs = nil
	ret := valueType(g.fn.ret)
	if body == nil || ret.kind == kindUnit || !assignmentContainsVoid(ret) || typeIncludesNil(ret) {
		return
	}
	g.completingIfs = map[*ast.IfExpression]bool{}
	ast.ResultIfs(body, func(expr *ast.IfExpression) { g.completingIfs[expr] = true })
}

// missingBranchType is the type of the value an `if` without `else` has when
// no condition holds.
func (g *gen) missingBranchType(expr *ast.IfExpression) valType {
	if g.completingIfs[expr] {
		return unitType()
	}
	return nilType()
}
