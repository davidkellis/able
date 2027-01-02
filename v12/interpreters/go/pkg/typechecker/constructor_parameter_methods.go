package typechecker

import "strings"

// lookupConstructorParameterMethod finds a method on a bounded constructor's
// application: `self.map(...)` where self is `Self A` in a default body of an
// interface `for F _`. The bound is restated for the application's arguments.
func (c *Checker) lookupConstructorParameterMethod(parameter TypeParameterType, receiver AppliedType, name string, typeName bool) (FunctionType, bool) {
	// `where C B: Extend B` bounds this very application.
	for _, bound := range c.typeParamConstraints(constraintSubjectKey(receiver)) {
		if method, ok := c.methodFromAppliedConstraint(receiver, bound, name, typeName); ok {
			return method, true
		}
	}
	for _, bound := range c.typeParamConstraints(parameter.ParameterName) {
		iface, args, ok := resolveInterfaceDecl(boundForConstructorApplication(bound, receiver.Arguments), nil)
		if !ok {
			continue
		}
		method, ok := iface.Methods[name]
		if !ok {
			continue
		}
		static := c.interfaceStaticMethod(iface, name)
		if static && !typeName {
			continue
		}
		subst := map[string]Type{"Self": parameter}
		for placeholder := range c.collectSelfPatternConstructorPlaceholders(iface) {
			subst[placeholder] = parameter
		}
		if !static && isExactSelfType(method.Params[0]) {
			// A base declared for ordinary types sees the whole application.
			subst = map[string]Type{"Self": receiver, appliedSelfConstructorSubstitution: parameter}
		}
		for i, param := range iface.TypeParams {
			subst[param.Name] = argumentOrUnknown(args, i)
		}
		method = substituteFunctionScope(method, subst)
		if static || typeName {
			return method, true
		}
		inferred := make(map[string]Type)
		if diags := c.inferTypeArguments(method.Params[0], receiver, inferred, nil, -1); len(diags) != 0 || !typeAssignable(receiver, substituteType(method.Params[0], inferred)) {
			continue // declared for another application of the constructor
		}
		return bindMethodType(substituteFunctionType(method, inferred)), true
	}
	return FunctionType{}, false
}

// interfaceStaticMethod reports a declared method without a receiver: its
// first parameter is neither Self nor, in a constructor interface, an
// application of it. A first parameter that merely accepts the receiver's
// type (`fn unit(a: A) -> Self A`) does not make it one.
func (c *Checker) interfaceStaticMethod(iface InterfaceType, name string) bool {
	method, ok := iface.Methods[name]
	if !ok {
		return false
	}
	return len(method.Params) == 0 || !interfaceSelfReceiver(method.Params[0]) && !typeContainsSelf(method.Params[0]) && !c.interfaceConstructorReceiver(iface, method.Params[0])
}

// methodFromAppliedConstraint finds a method an application's own bound gives
// it; Self there is the whole application.
func (c *Checker) methodFromAppliedConstraint(receiver Type, bound Type, name string, typeName bool) (FunctionType, bool) {
	iface, args, ok := resolveInterfaceDecl(bound, nil)
	if !ok {
		return FunctionType{}, false
	}
	method, ok := iface.Methods[name]
	static := ok && c.interfaceStaticMethod(iface, name)
	if !ok || static != typeName {
		return FunctionType{}, false
	}
	subst := map[string]Type{"Self": receiver}
	for i, param := range iface.TypeParams {
		subst[param.Name] = argumentOrUnknown(args, i)
	}
	method = substituteFunctionScope(method, subst)
	if !static {
		method = bindMethodType(method)
	}
	return method, true
}

// writtenArguments counts the arguments in the key of an application (`C A`),
// which has those of more than one word in parentheses.
func writtenArguments(subject string) int {
	count, depth := 0, 0
	for _, char := range subject {
		switch char {
		case '(':
			depth++
		case ')':
			depth--
		case ' ':
			if depth == 0 {
				count++
			}
		}
	}
	return count
}

// constructorStaticMethod finds a static method called on a bare constructor
// (`acc: C B := C.default()` where `C B: Default`). The expected type says
// which application is meant, so with several bounded ones the arguments stay
// open here.
func (c *Checker) constructorStaticMethod(parameter TypeParameterType, name string) (FunctionType, bool) {
	arity := 0
	for _, bound := range c.typeParamConstraints(parameter.ParameterName) {
		if iface, _, ok := resolveInterfaceDecl(bound, nil); ok {
			arity = max(arity, interfaceConstructorArity(iface))
		}
	}
	if arity == 0 {
		// `C A: Default` alone: one application says how many places C has.
		for _, scope := range c.constraintStack {
			for subject := range scope {
				if strings.HasPrefix(subject, parameter.ParameterName+" ") {
					arity = max(arity, writtenArguments(subject))
				}
			}
		}
	}
	if arity == 0 {
		return FunctionType{}, false
	}
	open := AppliedType{Base: parameter, Arguments: make([]Type, arity)}
	for i := range open.Arguments {
		open.Arguments[i] = UnknownType{}
	}
	for _, scope := range c.constraintStack {
		for subject, bounds := range scope {
			if !strings.HasPrefix(subject, parameter.ParameterName+" ") {
				continue
			}
			for _, bound := range bounds {
				if method, ok := c.methodFromAppliedConstraint(open, bound, name, true); ok {
					return method, true
				}
			}
		}
	}
	return FunctionType{}, false
}
