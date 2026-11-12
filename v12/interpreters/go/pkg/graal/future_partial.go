package graal

import "able/interpreter-go/pkg/ast"

// Future is the language's §12 handle boundary. Reuse the shared capture and
// function-value ABI for its intrinsic methods after ordinary callable lookup,
// just as direct calls try the callable pool before intrinsic dispatch.
func (g *gen) futurePartialMember(member *ast.MemberAccessExpression, receiver valType, args []ast.Expression, explicit []ast.TypeExpression, access bool) (*partialPlan, error) {
	if receiver.kind != kindFuture || !access {
		return nil, nil
	}
	name, ok := member.Member.(*ast.Identifier)
	if !ok || (name.Name != "status" && name.Name != "value" && name.Name != "cancel") {
		return nil, nil
	}
	if len(args) != 0 || len(explicit) != 0 {
		return nil, g.fail(member, "future %s takes no arguments or type parameters", name.Name)
	}
	result, err := g.futureMethodType(receiver, name.Name, member)
	if err != nil {
		return nil, err
	}
	return (&partialPlan{futureMethod: name.Name, receiver: receiver, ret: result, captures: []partialCapture{{expr: member.Object, typ: receiver}}}).finish(), nil
}
