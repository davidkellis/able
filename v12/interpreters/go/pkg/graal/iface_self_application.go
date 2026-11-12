package graal

import "able/interpreter-go/pkg/ast"

// appliesOwnerToOtherArguments reports whether a method signature applies its
// own interface to arguments other than the interface's parameters
// (`fn enumerate(self: Self) -> Iterator (Indexed T)` in `Iterator T`).
// Resolving such a signature while instantiating the interface would
// instantiate `Iterator (Indexed i32)`, then `Iterator (Indexed (Indexed
// i32))`, without end; the method is a template resolved per call instead.
func appliesOwnerToOtherArguments(sig *ast.FunctionSignature, iface *ifaceLayout) bool {
	if sig == nil || iface == nil {
		return false
	}
	owner := iface
	if owner.template != nil {
		owner = owner.template
	}
	name := owner.name
	params := owner.typeParams
	if name == "" || len(params) == 0 {
		return false
	}
	found := false
	visit := func(node ast.Node) bool {
		if found {
			return false
		}
		applied, ok := node.(*ast.GenericTypeExpression)
		if !ok || applied == nil {
			return true
		}
		base, ok := typeNameOf(applied.Base)
		if !ok || base != name {
			return true
		}
		if len(applied.Arguments) != len(params) {
			found = true
			return false
		}
		for i, argument := range applied.Arguments {
			if argName, simple := typeNameOf(argument); !simple || argName != params[i] {
				found = true
				return false
			}
			if _, isSimple := argument.(*ast.SimpleTypeExpression); !isSimple {
				found = true
				return false
			}
		}
		return true
	}
	if sig.ReturnType != nil {
		ast.Walk(sig.ReturnType, visit)
	}
	for _, param := range sig.Params {
		if param != nil && param.ParamType != nil {
			ast.Walk(param.ParamType, visit)
		}
	}
	return found
}
