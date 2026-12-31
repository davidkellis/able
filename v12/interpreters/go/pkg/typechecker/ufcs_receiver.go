package typechecker

// Keep the receiver in generic inference after binding dot syntax. It must
// constrain both inferred and explicit type arguments, even for a nullary
// bound call or a callable whose receiver binder occurs nowhere else.
func (c *Checker) bindUfcsReceiver(fn FunctionType, object Type) (FunctionType, bool) {
	if len(fn.Params) == 0 {
		return FunctionType{}, false
	}
	if len(fn.TypeParams) == 0 {
		if !shouldBindSelfParam(fn, object) && !c.typeAssignableToExpectedInterfaceMember(object, fn.Params[0]) {
			return FunctionType{}, false
		}
		return bindMethodType(fn), true
	}
	subst := make(map[string]Type)
	if len(c.inferTypeArguments(fn.Params[0], object, subst, nil, -1)) != 0 || !typeAssignable(object, substituteType(fn.Params[0], subst)) {
		return FunctionType{}, false
	}
	bound := bindMethodType(fn)
	bound.boundReceivers = append(append([]boundFunctionReceiver(nil), fn.boundReceivers...), boundFunctionReceiver{parameter: fn.Params[0], value: object})
	return bound, true
}

// parameterReceiverFits reports a function that `value.name(...)` may mean for a
// receiver of type parameter type: it must accept every type the parameter
// allows.
func (c *Checker) parameterReceiverFits(object TypeParameterType, fn FunctionType) bool {
	if len(fn.Params) == 0 {
		return false
	}
	if isTypeParameter(fn.Params[0]) || len(fn.TypeParams) != 0 {
		return true // its bounds are checked with the call
	}
	for _, bound := range c.typeParamConstraints(object.ParameterName) {
		if typeAssignable(bound, fn.Params[0]) || c.typeAssignableToExpectedInterfaceMember(bound, fn.Params[0]) {
			return true
		}
	}
	return false
}

func (c *Checker) typeParameterUfcsFunction(env *Environment, object TypeParameterType, name string) (Type, bool) {
	declared, ok := env.Lookup(name)
	if !ok {
		return nil, false
	}
	switch fn := declared.(type) {
	case FunctionType:
		if !c.parameterReceiverFits(object, fn) {
			return nil, false
		}
	case FunctionOverloadType:
		for _, overload := range fn.Overloads {
			if !c.parameterReceiverFits(object, overload) {
				return nil, false
			}
		}
	}
	return c.lookupUfcsFreeFunction(env, object, name)
}
