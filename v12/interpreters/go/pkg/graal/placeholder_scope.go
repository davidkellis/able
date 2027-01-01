package graal

import "able/interpreter-go/pkg/ast"

// placeholderArgumentContexts extends the declared argument contexts with the
// parameters of a method called on a value (`xs.filter(@ > 4)`): an argument
// whose parameter expects a function is its own placeholder boundary (spec
// 7.6.3). Only methods without their own type parameters are consulted, and
// every visible candidate must agree.
func (g *gen) placeholderArgumentContexts(call *ast.FunctionCall) []valType {
	params := g.argumentContexts(call)
	copied := false
	for i, param := range params {
		callable, ok := g.applyContext(param)
		if !ok {
			continue
		}
		if !copied {
			params, copied = append([]valType(nil), params...), true
		}
		params[i] = callable
	}
	return params
}

func (g *gen) argumentContexts(call *ast.FunctionCall) []valType {
	if params := g.declaredArgumentContexts(call); params != nil {
		return params
	}
	// Binding a method target specializes it; do so only when an argument
	// holds a placeholder whose boundary depends on the parameter.
	placeholderArgument := false
	for _, arg := range call.Arguments {
		placeholderArgument = placeholderArgument || containsPlaceholder(arg)
	}
	if !placeholderArgument {
		return nil
	}
	if params := g.groupArgumentContexts(call); params != nil {
		return params
	}
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok || member.Safe {
		return nil
	}
	name, ok := member.Member.(*ast.Identifier)
	if !ok {
		return nil
	}
	if containsPlaceholder(member.Object) {
		// The receiver belongs to an enclosing placeholder lambda and has no
		// type yet; `@.filter(@ > 2)` still bounds its argument where every
		// method of that name declares a function there.
		return g.receiverPlaceholderContexts(name.Name, len(call.Arguments))
	}
	if owner, named := member.Object.(*ast.Identifier); named {
		if _, bound := g.lookupBinding(owner.Name); !bound {
			return nil
		}
	}
	receiver, err := g.inferUnhinted(member.Object)
	if err != nil || receiver.kind == 0 || receiver.kind == kindDyn {
		return nil
	}
	var found []valType
	var declared [][]*ast.FunctionParameter
	unbound := false
	for _, method := range methodTargetsNamed(name.Name) {
		if method.static || !g.methodSetVisible(method) {
			continue
		}
		receiver, bound, matches := g.receiverView(method, receiver, name.Name)
		if !matches {
			continue
		}
		if params := methodArgumentParameters(method.fn, len(call.Arguments)); params != nil {
			declared = append(declared, params)
		}
		if unbound || len(method.fn.GenericParams) != 0 || found != nil {
			// Generic or overloaded methods bound the placeholder only where
			// every candidate declares the same function type.
			unbound = true
			continue
		}
		sig, err := g.bindMethodTarget(method, receiver, bound, call.Arguments, nil)
		if err != nil || len(sig.params) != len(call.Arguments)+1 {
			unbound = true
			continue
		}
		found = sig.params[1:]
	}
	if unbound {
		return callableParameterContexts(declared, len(call.Arguments), 0)
	}
	if found == nil {
		contexts := g.interfaceArgumentContexts(receiver, name.Name, len(call.Arguments))
		// Without the kernel, one of its methods may still bound the argument.
		kernelRequired = kernelRequired || contexts == nil
		return contexts
	}
	return found
}

// inferUnhinted types an operand that does not have the type expected of the
// whole expression, such as the receiver of a call.
func (g *gen) inferUnhinted(expr ast.Expression) (valType, error) {
	hinted := g.hinted
	g.hinted = false
	defer func() { g.hinted = hinted }()
	return g.inferType(expr)
}

// methodArgumentParameters is the declared parameters of a method that the
// call's arguments fill, after the receiver.
func methodArgumentParameters(fn *ast.FunctionDefinition, args int) []*ast.FunctionParameter {
	if fn == nil {
		return nil
	}
	params := fn.Params
	if !fn.IsMethodShorthand && len(params) != 0 {
		params = params[1:]
	}
	if len(params) != args || !fn.IsMethodShorthand && len(fn.Params) == 0 {
		return nil
	}
	return appliedParameters(params, fn.GenericParams, fn.WhereClause)
}

func (g *gen) receiverPlaceholderContexts(name string, args int) []valType {
	var declared [][]*ast.FunctionParameter
	for _, method := range methodTargetsNamed(name) {
		if method.static || !g.methodSetVisible(method) {
			continue
		}
		if params := methodArgumentParameters(method.fn, args); params != nil {
			declared = append(declared, params)
		}
	}
	for _, method := range g.interfaceMethodsNamed(name) {
		if len(method.sig.Params) == args+1 {
			declared = append(declared, appliedParameters(method.sig.Params[1:], method.sig.GenericParams, method.sig.WhereClause))
		}
	}
	return openCallableContexts(declared, args)
}
