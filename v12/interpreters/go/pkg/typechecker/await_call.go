package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

const awaitName = "await"

// awaitFunction is the type of the built-in `await` (spec 12.6). Its form for
// a list of several types has no Able type: checkAwaitCall works it out.
func awaitFunction(awaitable InterfaceType) Type {
	value := TypeParameterType{ParameterName: "T"}
	overload := func(param, result Type) FunctionType {
		return FunctionType{TypeParams: []GenericParamSpec{{Name: "T"}}, Params: []Type{param}, Return: result}
	}
	return FunctionOverloadType{Overloads: []FunctionType{
		overload(FutureType{Result: value}, futureOutcome(value)),
		overload(AppliedType{Base: StructType{StructName: "Channel"}, Arguments: []Type{value}}, NullableType{Inner: value}),
		overload(AppliedType{Base: awaitable, Arguments: []Type{value}}, value),
	}}
}

// builtinAwait reports that the name `await` means the built-in function here.
func builtinAwait(env *Environment) bool {
	typ, _ := env.Lookup(awaitName)
	function, ok := typ.(FunctionOverloadType)
	return ok && len(function.Overloads) == 3 && function.Overloads[0].Definition == nil
}

// checkAwaitCall types `await(x)` and, for an x without a method of that name,
// `x.await()`.
func (c *Checker) checkAwaitCall(env *Environment, call *ast.FunctionCall) (diags []Diagnostic, result Type, handled bool) {
	if len(call.TypeArguments) != 0 {
		return nil, nil, false
	}
	var operand ast.Expression
	switch callee := call.Callee.(type) {
	case *ast.Identifier:
		if callee.Name != awaitName || len(call.Arguments) != 1 || !builtinAwait(env) {
			return nil, nil, false
		}
		operand = call.Arguments[0]
	case *ast.MemberAccessExpression:
		name, ok := callee.Member.(*ast.Identifier)
		if !ok || name.Name != awaitName || callee.Safe || len(call.Arguments) != 0 || !builtinAwait(env) {
			return nil, nil, false
		}
		operand = callee.Object
		_, object := c.checkExpression(env, operand)
		if isUnknownType(object) {
			return nil, nil, false
		}
		if missing, _ := c.checkMemberCallTarget(env, callee, call); len(missing) == 0 {
			return nil, nil, false
		}
	default:
		return nil, nil, false
	}
	if ast.ContainsPlaceholder(operand) {
		return nil, nil, false
	}
	diags, typ := c.checkExpression(env, operand)
	if literal, ok := operand.(*ast.ArrayLiteral); ok && len(literal.Elements) == 0 {
		return append(diags, Diagnostic{Message: "typechecker: nothing to wait for: the list is empty", Node: operand}), UnknownType{}, true
	}
	if isUnknownType(typ) {
		return diags, UnknownType{}, true
	}
	if result, ok := c.awaitArmResult(typ); ok {
		return diags, result, true
	}
	element, ok, detail := c.checkedIterableElement(typ)
	if ok {
		if isUnknownType(element) {
			return diags, UnknownType{}, true
		}
		if result, ok := c.awaitArmResult(element); ok {
			return diags, result, true
		}
		detail = fmt.Sprintf("typechecker: await takes a list of tasks, channels and other Awaitable values, not of %s", typeName(element))
	}
	if detail == "" {
		detail = fmt.Sprintf("typechecker: await takes a task, a channel, another Awaitable value or a list of these (got %s)", typeName(typ))
	}
	return append(diags, Diagnostic{Message: detail, Node: operand}), UnknownType{}, true
}

// awaitArmResult is what `await` gives for an operand or list element of this
// type: what `value()` gives for a task, `receive()` for a channel and
// `commit()` for another Awaitable. Several types give the union of these.
func (c *Checker) awaitArmResult(arm Type) (Type, bool) {
	arm = normalizeSpecialType(expandAliasForUnion(arm))
	if arm == nil || isUnknownType(arm) {
		return UnknownType{}, false
	}
	var members []Type
	switch t := arm.(type) {
	case FutureType:
		return futureOutcome(t.Result), true
	case UnionLiteralType:
		members = t.Members
	case UnionType:
		members = t.Variants
	case AppliedType:
		if value, ok := kernelChannelElement(t); ok {
			return NullableType{Inner: value}, true
		}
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

// kernelChannelElement is T for the kernel's `Channel T`.
func kernelChannelElement(typ AppliedType) (Type, bool) {
	channel, ok := typ.Base.(StructType)
	if !ok || channel.StructName != "Channel" || len(typ.Arguments) != 1 {
		return nil, false
	}
	_, handle := channel.Fields["handle"]
	_, capacity := channel.Fields["capacity"]
	return typ.Arguments[0], handle && capacity
}
