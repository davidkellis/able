package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// An error that nobody looks at hides a failure, so a statement whose value may
// be an error has to say what becomes of it (spec 11.2.5). A Future keeps its
// error, and an assignment raises its own (spec 5.3).

// unusedErrors reports the statements before the last one of a body that drop a
// possible error.
func (c *Checker) unusedErrors(body []ast.Statement) []Diagnostic {
	var diags []Diagnostic
	for i, statement := range body {
		if i == len(body)-1 {
			break
		}
		if value, ok := statement.(ast.Expression); ok {
			diags = append(diags, c.unusedError(value)...)
		}
	}
	return diags
}

// unusedError reports the results of value that may be an error, where value
// itself is not used.
func (c *Checker) unusedError(value ast.Node) []Diagnostic {
	var diags []Diagnostic
	visitResults(value, false, func(result ast.Node, _ bool) {
		expr, ok := result.(ast.Expression)
		if !ok {
			return
		}
		if _, assignment := expr.(*ast.AssignmentExpression); assignment || c.alwaysReturns(expr) {
			return
		}
		typ, known := c.infer.get(expr)
		if known && c.holdsError(typ, map[string]bool{}) {
			diags = append(diags, Diagnostic{Message: "typechecker: " + UnusedErrorMessage(formatType(typ), c.awaitedTask(expr)), Node: expr})
		}
	})
	return diags
}

// alwaysReturns reports `e!` and `e!!` for an operand that is always an error.
func (c *Checker) alwaysReturns(expr ast.Expression) bool {
	var value ast.Expression
	switch e := expr.(type) {
	case *ast.PropagationExpression:
		value = e.Expression
	case *ast.UnwrapExpression:
		value = e.Expression
	default:
		return false
	}
	operand, known := c.infer.get(value)
	return known && c.alwaysError(operand, map[string]bool{})
}

// EndsInAssignment reports an expression of which an assignment can be the value.
func EndsInAssignment(expr ast.Expression) bool {
	found := false
	visitResults(expr, false, func(result ast.Node, _ bool) {
		_, assignment := result.(*ast.AssignmentExpression)
		found = found || assignment
	})
	return found
}

// awaitedTask reports a call of a task's `value`, which waits for its end.
func (c *Checker) awaitedTask(expr ast.Expression) bool {
	task := TaskOfValueCall(expr)
	if task == nil {
		return false
	}
	typ, known := c.infer.get(task)
	if !known {
		return false
	}
	_, future := expandAliasForUnion(typ).(FutureType)
	return future
}

// TaskOfValueCall gives `task` of `task.value()`, or nil.
func TaskOfValueCall(expr ast.Expression) ast.Expression {
	call, ok := expr.(*ast.FunctionCall)
	if !ok || len(call.Arguments) != 0 {
		return nil
	}
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok {
		return nil
	}
	if name, ok := member.Member.(*ast.Identifier); !ok || name.Name != "value" {
		return nil
	}
	return member.Object
}

// UnusedErrorMessage names the ways to deal with an error that a statement drops.
func UnusedErrorMessage(typ string, task bool) string {
	if task {
		return "the task may have failed, and nothing uses its value: `value()!!` raises its failure, `value() or {}` only waits for the end (spec 11.2.5)"
	}
	return fmt.Sprintf("this value of type %s may be an error, and nothing uses it: handle it with `or { e => ... }`, return it with `!`, raise it with `!!`, or ignore it with `or {}` (spec 11.2.5)", typ)
}

// holdsError reports a type that is known to have an error among its values.
func (c *Checker) holdsError(t Type, active map[string]bool) bool {
	members, open := failureMembers(t)
	if open || members == nil {
		return !open && !isNilType(normalizeSpecialType(expandAliasForUnion(t))) && isFailureType(c, t)
	}
	if active[t.Name()] {
		return false
	}
	active[t.Name()] = true
	for _, member := range members {
		if c.holdsError(member, active) {
			return true
		}
	}
	return false
}
