package graal

import "able/interpreter-go/pkg/ast"

// Calls that a language construct makes (`for`, `print`, `${}`) go to the
// method of its interface; functions in scope and inherent methods of the same
// name take no part (spec 9.4). Operators and indexes use protocolMethod.

// constructMember is `object.name` as a construct defined through protocol
// calls it.
func constructMember(object ast.Expression, protocol, name string) *ast.MemberAccessExpression {
	member := ast.NewMemberAccessExpression(object, ast.ID(name))
	member.Construct = protocol
	return member
}

// constructOf gives the interface of the construct that makes the call at
// site, or "" for a call that the source writes.
func constructOf(site []ast.Node) string {
	for _, node := range site {
		if member, ok := node.(*ast.MemberAccessExpression); ok && member.Construct != "" && member.Construct != ast.CallConstruct {
			return member.Construct
		}
	}
	return ""
}

// interfaceOf is the only interface whose methods take part in the call at
// site, or "".
func interfaceOf(site []ast.Node) string {
	if len(site) != 0 {
		if member, ok := site[0].(*ast.MemberAccessExpression); ok && member.Construct == ast.CallConstruct {
			return applyProtocol
		}
	}
	return constructOf(site)
}

func ownsProtocol(method boundMethod, protocol string) bool {
	return interfaceHasProtocol(method.iface, protocol, map[*ifaceLayout]bool{})
}

// emitOwnText calls the to_string of Display on the value on the stack, if its
// type implements Display.
func (g *gen) emitOwnText(typ valType, at ast.Node) (valType, bool, error) {
	candidate, found, err := g.memberCallable(typ, "to_string", nil, nil, at, constructMember(nil, "Display", "to_string"))
	if !found || err != nil {
		return valType{}, found, err
	}
	return g.emitCandidate(candidate, typ, at)
}
