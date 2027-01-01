package graal

import "able/interpreter-go/pkg/ast"

// A private array whose text values come only from literals and copies within
// that array can carry exact UTF-8 sizes beside its scalar-replaced elements.
func canCacheScalarText(body *ast.BlockExpression, name string, literal *ast.ArrayLiteral, proof scalarArrayProof) bool {
	for _, element := range literal.Elements {
		if _, ok := element.(*ast.StringLiteral); !ok {
			return false
		}
	}
	safe, consumed := true, false
	read := func(expr ast.Expression) bool {
		index := scalarTextIndex(expr)
		ok := index != nil
		if !ok {
			return false
		}
		id, ok := index.Object.(*ast.Identifier)
		return ok && id.Name == name
	}
	walkScalarArrayAST(body, nil, false, func(node, _ ast.Node, barrier bool) {
		if assignment, ok := node.(*ast.AssignmentExpression); ok {
			if target, ok := assignment.Left.(*ast.IndexExpression); ok && read(target) {
				_, literal := assignment.Right.(*ast.StringLiteral)
				safe = safe && !barrier && assignment.Operator == ast.AssignmentAssign && (literal || read(assignment.Right))
			}
		}
		if call, ok := node.(*ast.FunctionCall); ok {
			if member, ok := call.Callee.(*ast.MemberAccessExpression); ok && read(member.Object) {
				if id, ok := member.Member.(*ast.Identifier); ok && id.Name == "len_bytes" {
					consumed = consumed || !barrier && !member.Safe && len(call.Arguments) == 0 && len(call.TypeArguments) == 0
				}
			}
		}
	})
	return safe && consumed && proof.safe
}

func (g *gen) emitScalarTextLength(member *ast.MemberAccessExpression, call *ast.FunctionCall) (valType, bool, error) {
	if g.scalarArrays == nil || g.inDynamicRealm() || member.Safe || len(call.Arguments) != 0 || len(call.TypeArguments) != 0 {
		return valType{}, false, nil
	}
	name, ok := member.Member.(*ast.Identifier)
	index := scalarTextIndex(member.Object)
	indexed := index != nil
	if !ok || name.Name != "len_bytes" || !indexed {
		return valType{}, false, nil
	}
	site, planned := g.scalarArrays.indexes[index]
	if !planned || len(site.array.byteSizes) == 0 {
		return valType{}, false, nil
	}
	receiver, err := g.inferMemberReceiver(member, call)
	if err != nil || receiver.kind != kindString {
		return valType{}, false, nil
	}
	if _, found, err := g.memberCallable(receiver, name.Name, nil, nil, member); found || err != nil {
		return valType{}, false, nil // A source callable owns its usual effects.
	}
	value, err := g.emitMemberReceiver(member, call)
	if err != nil {
		return valType{}, true, err
	}
	g.discard(value)
	g.load(site.byteSize.slot, longType())
	return longType(), true, nil
}
