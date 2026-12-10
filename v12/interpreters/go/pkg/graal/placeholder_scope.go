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
	for method := range methodTargetsNamed(name.Name) {
		if method.static || !g.methodSetVisible(method) {
			continue
		}
		bound, matches := method.receiverBindings(receiver)
		if !matches {
			continue
		}
		if len(method.fn.GenericParams) != 0 || found != nil {
			return nil
		}
		sig, err := g.bindMethodTarget(method, receiver, bound, call.Arguments, nil)
		if err != nil || len(sig.params) != len(call.Arguments)+1 {
			return nil
		}
		found = sig.params[1:]
	}
	return found
}
