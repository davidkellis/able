package graal

import "able/interpreter-go/pkg/ast"

// bindTypeReceiver makes the type that qualifies a call, as in
// `(Array f64).zero()` or `Self.make()`, resolve under its receiver name. The
// call then follows the same path as `T.zero()` for a type parameter T bound to
// that type. An unresolvable type stays unbound and is reported by that path.
func (g *gen) bindTypeReceiver(site ast.Node) {
	member, ok := site.(*ast.MemberAccessExpression)
	if call, isCall := site.(*ast.FunctionCall); isCall {
		member, ok = call.Callee.(*ast.MemberAccessExpression)
	}
	if !ok || member == nil {
		return
	}
	owner, ok := member.Object.(*ast.Identifier)
	if !ok || owner == nil || owner.TypeReceiver == nil {
		return
	}
	if _, bound := g.subst[owner.Name]; bound {
		return
	}
	typ, err := g.typeOf(owner.TypeReceiver)
	if err != nil {
		return
	}
	g.subst = copyEnv(g.subst)
	g.subst[owner.Name] = typ
}
