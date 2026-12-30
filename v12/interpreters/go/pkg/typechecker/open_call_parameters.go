package typechecker

import "slices"

// CheckWithoutImports tells the checker that the module's imports are not
// loaded. A call whose arguments depend on an imported declaration then leaves
// some of the callee's type parameters open. Their names mean nothing at the
// call, so its result and callback types become unknown instead of naming a
// parameter that may not exist there, or is another one of the same name.
//
// imported reports a name that an import or the kernel binds: an annotation
// with that name does not declare a type parameter (spec 7.1.5).
func (c *Checker) CheckWithoutImports(imported func(name string) bool) {
	c.importsMissing, c.importedName = true, imported
}

// openParameters maps the type parameters an instantiated call left open to
// the unknown type when imports are missing.
func (c *Checker) openParameters(inst FunctionType) map[string]Type {
	if !c.importsMissing || len(inst.TypeParams) == 0 {
		return nil
	}
	open := make(map[string]Type, len(inst.TypeParams))
	for _, param := range inst.TypeParams {
		if param.Name != "" {
			open[param.Name] = UnknownType{}
		}
	}
	return open
}

// callResultType is the type of a call. A parameter the call left open that is
// spelled like one in scope here (`Array.new()` in `fn f<T>`) is still open, not
// that one.
func (c *Checker) callResultType(inst FunctionType, argTypes []Type) Type {
	open := c.openParameters(inst)
	for _, param := range inst.TypeParams {
		if open == nil && c.typeParamInScope(param.Name) {
			open = make(map[string]Type)
		}
		if open != nil && c.typeParamInScope(param.Name) {
			open[param.Name] = UnknownType{}
		}
	}
	if c.leavesResultForLater(inst, argTypes) {
		if unionMentionsParameters(inst.Return, functionTypeParameterNames(inst)) {
			// `?Unknown` would be taken for nil, its only known member.
			return UnknownType{}
		}
		// `items.map { item => item * scale.factor }` where `scale` is a
		// parameter whose type a later check of the enclosing lambda knows.
		for _, param := range inst.TypeParams {
			if open == nil {
				open = make(map[string]Type)
			}
			if _, known := open[param.Name]; !known {
				open[param.Name] = UnknownType{}
			}
		}
	}
	return substituteType(inst.Return, open)
}

// unionMentionsParameters reports an option, result or union within typ that has
// one of the named type parameters.
func unionMentionsParameters(typ Type, names map[string]bool) bool {
	found := false
	walkType(typ, func(part Type) {
		switch part.(type) {
		case NullableType, UnionLiteralType, UnionType:
			found = found || typeMentionsParameters(part, names)
		default:
			if _, ok := resultSuccessType(part); ok {
				found = found || typeMentionsParameters(part, names)
			}
		}
	})
	return found
}

// leavesResultForLater reports a call in a lambda whose parameter types are not
// known yet, when an argument depends on them: its type is unknown, or a
// callback's result is still the callee's own parameter.
func (c *Checker) leavesResultForLater(inst FunctionType, argTypes []Type) bool {
	if c.openLambdas == 0 {
		return false
	}
	own := functionTypeParameterNames(inst)
	return slices.ContainsFunc(argTypes, func(typ Type) bool {
		return containsUnknownType(typ) || typeMentionsParameters(typ, own)
	})
}

// callbackParameters are the parameter types callable arguments are checked
// against. A callback's own result may stay open: it is inferred from the body.
func (c *Checker) callbackParameters(inst FunctionType) []Type {
	open := c.openParameters(inst)
	if len(open) == 0 {
		return inst.Params
	}
	params := make([]Type, len(inst.Params))
	for i, param := range inst.Params {
		params[i] = param
		if callable, ok := callableContext(param); ok {
			inputs := make([]Type, len(callable.Params))
			for j, input := range callable.Params {
				inputs[j] = substituteType(input, open)
			}
			callable.Params = inputs
			params[i] = callable
		}
	}
	return params
}
