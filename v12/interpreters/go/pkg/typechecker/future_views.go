package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// futureValueView returns the type a Future yields where its value is needed,
// as an operand or under `!` (spec §12.3.1); other types are unchanged.
func futureValueView(typ Type) Type {
	for range 16 {
		future, ok := normalizeSpecialType(expandAliasForUnion(typ)).(FutureType)
		if !ok {
			return typ
		}
		typ = future.Result
		if typ == nil {
			return UnknownType{}
		}
	}
	return typ
}

// evaluatedOperands applies the value view to a binary operator's operands.
// Comparing two handles for equality compares the handles themselves.
func evaluatedOperands(operator string, left, right Type) (Type, Type) {
	leftValue, rightValue := futureValueView(left), futureValueView(right)
	if operator == "==" || operator == "!=" {
		_, leftHandle := normalizeSpecialType(expandAliasForUnion(left)).(FutureType)
		_, rightHandle := normalizeSpecialType(expandAliasForUnion(right)).(FutureType)
		if leftHandle && rightHandle {
			return left, right
		}
	}
	return leftValue, rightValue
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
	resolved := c.awaitableInterface()
	if resolved == nil {
		return UnknownType{}, false
	}
	expected := AppliedType{Base: *resolved, Arguments: []Type{TypeParameterType{ParameterName: "Output"}}}
	if _, args, ok := c.implementedInterfaceArguments(expected, arm); ok && len(args) == 1 {
		return args[0], true
	}
	return UnknownType{}, false
}

// awaitableInterface finds the kernel's Awaitable even where the module does
// not import its name: the implementations in scope name it.
func (c *Checker) awaitableInterface() *InterfaceType {
	if resolved := c.interfaceFromName("Awaitable"); resolved.err == "" {
		return &resolved.iface
	}
	return nil
}
