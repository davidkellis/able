package main

import "able/interpreter-go/pkg/ast"

// Infer an otherwise untyped generic factory result (`m := HashMap.new()`)
// from later method calls on the local in this lexical block, the way
// inferMemberReceiver infers `HashMap.new().set(k, v)`. Every call must agree
// on one receiver type. This changes only typing; evaluation order and the
// ordinary checks of each call are unchanged.
func (g *gen) methodCallContext(name string, initializer ast.Expression, following []ast.Statement) (valType, bool) {
	if structure, union := g.receiverFactoryOwner(initializer); structure == nil && union == nil {
		return valType{}, false
	}
	previous, hinted := g.hint, g.hinted
	g.hinted = false
	defer func() { g.hint, g.hinted = previous, hinted }()
	var selected valType
	have, conflict := false, false
	for _, statement := range following {
		ast.Walk(statement, func(node ast.Node) bool {
			if conflict {
				return false
			}
			switch value := node.(type) {
			case *ast.FunctionDefinition, *ast.LambdaExpression, *ast.IteratorLiteral, *ast.SpawnExpression, *ast.RescueExpression:
				return false
			case *ast.BlockExpression:
				for _, child := range value.Body {
					if declaration, ok := child.(*ast.AssignmentExpression); ok && declaration.Operator == ast.AssignmentDeclare && patternNames(declaration.Left, name) {
						return false
					}
				}
			case *ast.ForLoop:
				if patternNames(value.Pattern, name) {
					return false
				}
			case *ast.MatchClause:
				if patternNames(value.Pattern, name) {
					return false
				}
			case *ast.FunctionCall:
				member, ok := value.Callee.(*ast.MemberAccessExpression)
				if !ok || member.Safe {
					break
				}
				owner, ok := member.Object.(*ast.Identifier)
				if !ok || owner.Name != name {
					break
				}
				probe := &ast.MemberAccessExpression{Object: initializer, Member: member.Member}
				ast.SetSpan(probe, member.Span())
				typ, err := g.inferMemberReceiver(probe, value)
				delete(g.receiverContexts, probe)
				if err != nil {
					break
				}
				if have && (!selected.same(typ) || conflictingTypeEvidence(selected, typ)) {
					conflict = true
					return false
				}
				selected, have = typ, true
			}
			return true
		})
	}
	if conflict || !have {
		return valType{}, false
	}
	return selected, true
}
