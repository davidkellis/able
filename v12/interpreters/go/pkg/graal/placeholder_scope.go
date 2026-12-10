package graal

import "able/interpreter-go/pkg/ast"

// A declared callable argument owns its placeholders. Searching for an outer
// shorthand lambda must not capture those parameters a second time.
func (g *gen) unclaimedPlaceholder(expr ast.Expression) bool {
	switch n := expr.(type) {
	case *ast.PlaceholderExpression:
		return true
	case *ast.FunctionCall:
		if placeholderCalleeOnly(n) {
			return false
		}
		if g.unclaimedPlaceholder(n.Callee) {
			return true
		}
		params := g.placeholderArgumentContexts(n)
		for i, arg := range n.Arguments {
			if i < len(params) && params[i].kind == kindFunc {
				continue
			}
			if g.unclaimedPlaceholder(arg) {
				return true
			}
		}
	case *ast.BinaryExpression:
		return !isPipe(n.Operator) && (g.unclaimedPlaceholder(n.Left) || g.unclaimedPlaceholder(n.Right))
	case *ast.UnaryExpression:
		return g.unclaimedPlaceholder(n.Operand)
	case *ast.TypeCastExpression:
		return g.unclaimedPlaceholder(n.Expression)
	case *ast.MemberAccessExpression:
		return g.unclaimedPlaceholder(n.Object)
	case *ast.IndexExpression:
		return g.unclaimedPlaceholder(n.Object) || g.unclaimedPlaceholder(n.Index)
	case *ast.ArrayLiteral, *ast.StructLiteral, *ast.StringInterpolation:
		parts, _ := placeholderLiteralParts(n)
		for _, part := range parts {
			if g.unclaimedPlaceholder(part) {
				return true
			}
		}
	case *ast.BlockExpression:
		for _, statement := range n.Body {
			if expr, ok := statement.(ast.Expression); ok && g.unclaimedPlaceholder(expr) {
				return true
			}
		}
	}
	return false
}

// placeholderArgumentContexts extends the declared argument contexts with the
// parameters of a method called on a value (`xs.filter(@ > 4)`): an argument
// whose parameter expects a function is its own placeholder boundary (spec
// 7.6.3). Only methods without their own type parameters are consulted, and
// every visible candidate must agree.
func (g *gen) placeholderArgumentContexts(call *ast.FunctionCall) []valType {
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
	if !ok || member.Safe || containsPlaceholder(member.Object) {
		return nil
	}
	name, ok := member.Member.(*ast.Identifier)
	if !ok {
		return nil
	}
	if owner, named := member.Object.(*ast.Identifier); named {
		if _, bound := g.lookupBinding(owner.Name); !bound {
			return nil
		}
	}
	receiver, err := g.inferType(member.Object)
	if err != nil || receiver.kind == 0 || receiver.kind == kindDyn {
		return nil
	}
	var found []valType
	var declared [][]*ast.FunctionParameter
	unbound := false
	for method := range methodTargetsNamed(name.Name) {
		if method.static || !g.methodSetVisible(method) {
			continue
		}
		bound, matches := method.receiverBindings(receiver)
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
		return g.interfaceArgumentContexts(name.Name, len(call.Arguments))
	}
	return found
}

// methodArgumentParameters is the declared parameters of a method that the
// call's arguments fill, after the receiver.
func methodArgumentParameters(fn *ast.FunctionDefinition, args int) []*ast.FunctionParameter {
	if fn == nil {
		return nil
	}
	switch {
	case fn.IsMethodShorthand && len(fn.Params) == args:
		return fn.Params
	case !fn.IsMethodShorthand && len(fn.Params) == args+1:
		return fn.Params[1:]
	}
	return nil
}
