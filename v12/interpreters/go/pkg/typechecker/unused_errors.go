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
		c.noteUnusedFunction(expr, typ)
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

// awaitedTask gives the text of a call that waits for the end of a task, without
// its receiver: `value()` or `await(task)`.
func (c *Checker) awaitedTask(expr ast.Expression) string {
	task, form := TaskWait(expr)
	if task == nil {
		return ""
	}
	typ, known := c.infer.get(task)
	if _, future := taskType(typ); !known || !future {
		return ""
	}
	return form
}

// TaskWait gives `task` of `task.value()`, `task.await()` and `await(task)`
// with the text of the call, or nil.
func TaskWait(expr ast.Expression) (task ast.Expression, form string) {
	call, ok := expr.(*ast.FunctionCall)
	if !ok {
		return nil, ""
	}
	switch callee := call.Callee.(type) {
	case *ast.Identifier:
		if callee.Name == awaitName && len(call.Arguments) == 1 {
			return call.Arguments[0], "await(task)"
		}
	case *ast.MemberAccessExpression:
		name, ok := callee.Member.(*ast.Identifier)
		if ok && len(call.Arguments) == 0 && (name.Name == "value" || name.Name == awaitName) {
			return callee.Object, name.Name + "()"
		}
	}
	return nil, ""
}

// UnusedErrorMessage names the ways to deal with an error that a statement
// drops. wait is the call that waited for a task, if it is one.
func UnusedErrorMessage(typ, wait string) string {
	if wait != "" {
		return fmt.Sprintf("the task may have failed, and nothing uses its value: `%s!!` raises its failure, `%s or {}` only waits for the end (spec 11.2.5)", wait, wait)
	}
	return fmt.Sprintf("this value of type %s may be an error, and nothing uses it: handle it with `or { e => ... }`, return it with `!`, raise it with `!!`, or ignore it with `or {}` (spec 11.2.5)", typ)
}

// holdsError reports a type that is known to have an error among its values.
func (c *Checker) holdsError(t Type, active map[string]bool) bool {
	members, open := c.failureMembers(t)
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
