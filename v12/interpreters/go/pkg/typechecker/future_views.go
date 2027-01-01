package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// taskType reports a type that is a task, `Future T`. A task is an ordinary
// value: only value() waits for its result (spec §12.2.3).
func taskType(typ Type) (FutureType, bool) {
	future, ok := normalizeSpecialType(expandAliasForUnion(typ)).(FutureType)
	return future, ok
}

// taskAdvice says how to get the result of a task written as node, or is
// empty when typ is no task.
func taskAdvice(node ast.Node, typ Type) string {
	future, ok := taskType(typ)
	if !ok {
		return ""
	}
	source := "task"
	if expr, ok := node.(ast.Expression); ok {
		if text := conditionSource(expr); text != "..." {
			source = text
		}
	}
	result := ""
	if outcome := futureOutcomeType(future.Result); !isUnknownType(outcome) {
		result = fmt.Sprintf(", a %s", typeName(outcome))
	}
	return fmt.Sprintf("`%s.value()` waits for the task's result%s", source, result)
}

// taskNote is taskAdvice at the end of a message.
func taskNote(node ast.Node, typ Type) string {
	if advice := taskAdvice(node, typ); advice != "" {
		return ": " + advice
	}
	if expr, ok := node.(ast.Expression); ok {
		return placeholderCallNote(expr)
	}
	return ""
}

// taskOperands refuses an operator on a task. Nil is compared like for any
// value that is never nil.
func (c *Checker) taskOperands(expr *ast.BinaryExpression, left, right Type) []Diagnostic {
	switch expr.Operator {
	case "&&", "||", "|>", "|>>":
		return nil
	}
	_, leftTask := taskType(left)
	_, rightTask := taskType(right)
	if !leftTask && !rightTask {
		return nil
	}
	equality := expr.Operator == "==" || expr.Operator == "!="
	if equality && (isNilType(left) || isNilType(right)) {
		return nil
	}
	if equality && !leftTask {
		if ok, _ := c.typeImplementsInterface(left, InterfaceType{InterfaceName: "PartialEq"}, []Type{right}); ok {
			return nil
		}
	}
	advice := taskNote(expr.Left, left)
	if !leftTask {
		advice = taskNote(expr.Right, right)
	}
	if equality && leftTask && rightTask {
		advice = "; `same(a, b)` asks whether two variables hold the same task" + advice
	}
	return []Diagnostic{{
		Message: fmt.Sprintf("typechecker: '%s' does not work on a task (left type %s, right type %s)%s", expr.Operator, typeName(left), typeName(right), advice),
		Node:    binaryDiagnosticNode(expr),
	}}
}
