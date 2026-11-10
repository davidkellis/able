package typechecker

// Keep the receiver in generic inference after binding dot syntax. It must
// constrain both inferred and explicit type arguments, even for a nullary
// bound call or a callable whose receiver binder occurs nowhere else.
func (c *Checker) bindUfcsReceiver(fn FunctionType, object Type) (FunctionType, bool) {
	if len(fn.Params) == 0 {
		return FunctionType{}, false
	}
	if len(fn.TypeParams) == 0 {
		if !shouldBindSelfParam(fn, object) {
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
