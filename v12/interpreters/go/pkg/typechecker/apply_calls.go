package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// A value that is not a function is called through the method `apply` of its
// type: `x(args)` is `x.apply(args)` (spec 7.4.4). The member call carries the
// whole rule: parameters, overloads, type arguments, `using`.

// Methods of a `methods` block and of the interface Apply take part.

const applyInterface = "Apply"

// callsValue reports that the member being looked up is such an `apply`.
func (c *Checker) callsValue() bool {
	return c.activeMemberAccess != nil && c.activeMemberAccess.Construct == ast.CallConstruct
}

// applyCall is that member call for `value(args)`, or nil if the callee's type
// is a function or has no such method.
func (c *Checker) applyCall(env *Environment, call *ast.FunctionCall, callee Type) *ast.FunctionCall {
	if uncallable(callee) {
		return nil
	}
	member := ast.ApplyMember(call.Callee)
	if access, ok := call.Callee.(*ast.MemberAccessExpression); ok {
		member.Safe = access.Safe
	}
	if !c.hasApply(env, callee) {
		return nil
	}
	applied := *call
	applied.Callee = member
	return &applied
}

// uncallable reports a type that `apply` has no say in.
func uncallable(typ Type) bool {
	switch typ.(type) {
	case nil, UnknownType, FunctionType, FunctionOverloadType:
		return true
	}
	return typeCanBeNil(typ) || isResultType(typ)
}

func (c *Checker) hasApply(env *Environment, typ Type) bool {
	_, method := c.applyMethod(env, typ)
	return method
}

// applyMethod is the type of `value.apply` for a value of the type.
func (c *Checker) applyMethod(env *Environment, typ Type) (Type, bool) {
	if _, parameter := typ.(TypeParameterType); parameter && len(c.protocolCandidates(typ, applyInterface, "apply")) == 0 {
		return nil, false
	}
	if iface, _, ok := interfaceFromType(typ); ok && iface.InterfaceName != applyInterface && !interfaceDeclInheritsFrom(iface, applyInterface, map[string]bool{}) {
		return nil, false
	}
	scope, member := env.Extend(), ast.ApplyMember(ast.ID("$applied"))
	scope.Define("$applied", typ)
	_, method := c.checkMemberAccessWithOptions(scope, member, true)
	if selection := c.methodSelections[member]; len(selection.Overloads) > 1 {
		method = FunctionOverloadType{Overloads: selection.Overloads}
	}
	switch method.(type) {
	case FunctionType, FunctionOverloadType:
		return method, true
	}
	return nil, false
}

// calledAsFunction is the function type that a value of type actual has where
// a function like target is expected: that of `{ args => value(args) }`.
func (c *Checker) calledAsFunction(actual Type, target FunctionType) (FunctionType, bool) {
	if uncallable(actual) || c.global == nil {
		return FunctionType{}, false
	}
	if _, primitive := actual.(PrimitiveType); primitive {
		return FunctionType{}, false
	}
	method, ok := c.applyMethod(c.global, actual)
	if !ok {
		return FunctionType{}, false
	}
	closed := true
	for _, param := range target.Params {
		closed = closed && param != nil && !containsUnknownType(param) && !typeHasTypeParameter(param)
	}
	if only, ok := method.(FunctionType); ok && (!closed || len(only.TypeParams) == 0) {
		return only, len(only.TypeParams) == 0 && len(only.Params) == len(target.Params)
	}
	if !closed {
		return FunctionType{}, false
	}
	scope, args := c.global.Extend(), make([]ast.Expression, len(target.Params))
	scope.Define("$applied", actual)
	for i, param := range target.Params {
		name := fmt.Sprintf("$passed%d", i)
		scope.Define(name, param)
		args[i] = ast.ID(name)
	}
	call := ast.NewFunctionCall(ast.ApplyMember(ast.ID("$applied")), args, nil, false)
	diags, result := c.checkFunctionCallExpression(scope, call)
	if len(diags) != 0 {
		return FunctionType{}, false
	}
	return FunctionType{Params: target.Params, Return: result}, true
}

// calledArgument is the type of an argument for a parameter of a function type.
func (c *Checker) calledArgument(actual, parameter Type) Type {
	if target, ok := callableOutcome(parameter); ok {
		if fn, called := c.calledAsFunction(actual, target); called {
			return fn
		}
	}
	return actual
}
