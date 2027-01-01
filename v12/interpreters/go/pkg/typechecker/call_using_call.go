package typechecker

import (
	"maps"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// A `using` clause also selects what a `using` declaration around only its
// call would: the method of receiver syntax and the implementations that
// arguments carry into parameters of interface type (spec 10.3.5).

// usingMember is the method that a clause of the member call being checked
// selects for the receiver, bound to it. It is called even if a function in
// scope or an inherent method has the same name.
func (c *Checker) usingMember(env *Environment, expr *ast.MemberAccessExpression, name string, object Type) (FunctionType, bool) {
	if c.activeMemberCall != expr || len(c.memberCallUsing) == 0 || name == "" || object == nil || isUnknownType(object) {
		return FunctionType{}, false
	}
	if _, _, isInterface := interfaceFromType(object); isInterface || c.isTypeNamespaceReceiver(env, expr) || c.interfaceMemberObjectIsTypeNamespace(env, expr.Object) {
		return FunctionType{}, false
	}
	for _, selected := range c.memberCallUsing {
		impl := lookupUsingImplementation(env, selected.Name)
		if impl == nil {
			continue
		}
		method, _, ok := c.lookupImplementationNamespaceMethod(ImplementationNamespaceType{Impl: impl}, name)
		if !ok || len(method.Params) == 0 || method.receiverParam == "" && !shouldBindSelfParam(method, object) {
			continue
		}
		bindings, _, matches := c.matchImplementationTarget(object, impl.Target, impl.TypeParams)
		if !matches {
			continue
		}
		// proveCallItself proves what the implementation itself requires.
		method.Obligations = method.Obligations[:len(method.Obligations)-len(impl.Obligations)]
		bindings = maps.Clone(bindings)
		if bindings == nil {
			bindings = map[string]Type{}
		}
		bindings["Self"] = object
		if c.usingReceivers == nil {
			c.usingReceivers = map[*ast.MemberAccessExpression]Type{}
		}
		c.usingReceivers[expr] = object
		return bindMethodType(substituteFunctionScope(method, bindings)), true
	}
	return FunctionType{}, false
}

// proveCallItself notes the listed implementations that the call uses besides
// those that prove bounds of the callee.
func (c *Checker) proveCallItself(call *ast.FunctionCall, fn FunctionType, argTypes []Type) []Diagnostic {
	var diags []Diagnostic
	note := func(clash string) {
		if clash != "" && len(diags) == 0 {
			diags = []Diagnostic{{Message: "typechecker: " + clash, Node: call}}
		}
	}
	if member, ok := call.Callee.(*ast.MemberAccessExpression); ok {
		if subject := c.usingReceivers[member]; subject != nil {
			name, _ := member.Member.(*ast.Identifier)
			for _, selection := range c.callUsing.selections {
				if _, _, supplies := c.lookupImplementationNamespaceMethod(ImplementationNamespaceType{Impl: selection.impl}, name.Name); supplies {
					note(c.proveUsing(subject, selection.impl))
				}
			}
		} else {
			for _, function := range c.usingFunctions[member] {
				if function.Definition == fn.Definition { // called with the receiver as an argument
					note(c.proveCarried(function.pooled.instance, c.infer[member.Object]))
				}
			}
		}
	}
	for i, argument := range argTypes {
		if i < len(fn.Params) {
			note(c.proveCarried(fn.Params[i], argument))
		}
	}
	return diags
}

// proveUsing proves that subject has the interface of a listed implementation,
// or says why that fails.
func (c *Checker) proveUsing(subject Type, impl *ImplementationSpec) string {
	bindings, _, ok := c.matchImplementationTarget(subject, impl.Target, impl.TypeParams)
	if !ok {
		return ""
	}
	bindings = maps.Clone(bindings)
	if bindings == nil {
		bindings = map[string]Type{}
	}
	bindings["Self"] = subject
	_, _, detail := c.selectedCallImplementation(subject, impl.Interface, substituteTypes(impl.InterfaceArgs, bindings))
	return detail
}

// proveCarried proves the interfaces of a parameter's type for the value that
// is converted to it.
func (c *Checker) proveCarried(param, argument Type) string {
	if argument == nil || isUnknownType(argument) {
		return ""
	}
	param, argument = normalizeSpecialType(param), normalizeSpecialType(argument)
	switch t := param.(type) {
	case NullableType:
		if nullable, ok := argument.(NullableType); ok {
			argument = nullable.Inner
		}
		return c.proveCarried(t.Inner, argument)
	case UnionLiteralType:
		for _, member := range t.Members {
			if clash := c.proveCarried(member, argument); clash != "" {
				return clash
			}
		}
		return ""
	}
	iface, args, ok := interfaceFromType(param)
	if !ok {
		return ""
	}
	if _, _, already := interfaceFromType(argument); already {
		return "" // it keeps the implementation that it was converted with
	}
	if union, ok := argument.(UnionLiteralType); ok {
		for _, member := range union.Members {
			c.selectedCallImplementation(member, iface, args)
		}
	}
	_, _, detail := c.selectedCallImplementation(argument, iface, args)
	return detail
}

func (c *Checker) noteCallSelections(call *ast.FunctionCall, selections []callUsingSelection) {
	if c.callSelections == nil {
		c.callSelections = map[*ast.FunctionCall][]designation{}
	}
	var items []designation
	for _, selection := range selections {
		items = append(items, designation{name: selection.name, impl: selection.impl})
	}
	c.callSelections[call] = items
}

// argumentFitsCall is argumentFits for the arguments of call, whose `using`
// clause may supply what a parameter of interface type asks of them.
func (c *Checker) argumentFitsCall(call *ast.FunctionCall, open map[string]bool) func(actual, expected Type) bool {
	fits, items := c.argumentFits(open), c.callSelections[call]
	if len(items) == 0 {
		return fits
	}
	return func(actual, expected Type) bool {
		defer func(outer *designationSet) { c.designations = outer }(c.designations)
		all := items
		if c.designations != nil {
			all = append(slices.Clone(c.designations.items), items...)
		}
		c.designations = newDesignationSet(all)
		return fits(actual, expected)
	}
}
