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

func (c *Checker) checkAwaitExpression(env *Environment, expr *ast.AwaitExpression) ([]Diagnostic, Type) {
	diags, iterType := c.checkExpression(env, expr.Expression)
	elemType, ok, iterableDetail := c.checkedIterableElement(iterType)
	if !ok && !isUnknownType(iterType) {
		message := fmt.Sprintf("typechecker: await expects an Iterable of Awaitable values (got %s)", typeName(iterType))
		if iterableDetail != "" {
			message = iterableDetail
		}
		diags = append(diags, Diagnostic{Message: message, Node: expr.Expression})
	}
	resultType, matched := c.awaitArmResult(elemType)
	if !matched && !isUnknownType(elemType) {
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: await expects Awaitable values (got %s)", typeName(elemType)),
			Node:    expr.Expression,
		})
	}
	c.infer.set(expr, resultType)
	return diags, resultType
}

// awaitArmResult is the type an arm yields when `await` commits to it. Arms
// of several types yield the union of their results (spec §12.6).
func (c *Checker) awaitArmResult(arm Type) (Type, bool) {
	arm = normalizeSpecialType(expandAliasForUnion(arm))
	if arm == nil || isUnknownType(arm) {
		return UnknownType{}, false
	}
	var members []Type
	switch t := arm.(type) {
	case FutureType:
		return t.Result, true
	case UnionLiteralType:
		members = t.Members
	case UnionType:
		members = t.Variants
	case AppliedType:
		if iface, ok := t.Base.(InterfaceType); ok && iface.InterfaceName == "Awaitable" {
			if len(t.Arguments) == 0 || t.Arguments[0] == nil {
				return UnknownType{}, true
			}
			return t.Arguments[0], true
		}
	}
	if members != nil {
		results := make([]Type, 0, len(members))
		for _, member := range members {
			result, ok := c.awaitArmResult(member)
			if !ok {
				return UnknownType{}, false
			}
			results = append(results, result)
		}
		return buildUnionType(results...), len(results) > 0
	}
	// commit yields the arm's Output.
	if candidates := c.protocolCandidates(arm, "Awaitable", "commit"); len(candidates) == 1 {
		return candidates[0].method.Return, true
	}
	return UnknownType{}, false
}
