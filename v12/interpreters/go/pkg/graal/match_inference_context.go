package graal

import "able/interpreter-go/pkg/ast"

// Bound sibling values can constrain an otherwise unresolved empty factory.
// Do not retarget a call/literal that already has its own concrete type, and
// never speculatively scan a statement block with unbound locals.
func (g *gen) noteMatchArmContexts(expr *ast.MatchExpression) {
	var known []valType
	var pending []*ast.MatchClause
	for _, clause := range g.liveClauses(expr) {
		boundValue := false
		switch body := clause.Body.(type) {
		case *ast.Identifier:
			boundValue = true
		case *ast.MemberAccessExpression:
			_, boundValue = body.Object.(*ast.Identifier)
		}
		if !boundValue && !g.matchContextDependentBody(clause.Body) {
			continue
		}
		typ, err := g.probeMatchArmType(expr, clause)
		if err == nil {
			known = append(known, typ)
		} else if !boundValue {
			pending = append(pending, clause)
		}
	}
	if len(known) == 0 || len(pending) == 0 {
		return
	}
	context, err := g.joinFlowTypes(known)
	if err != nil || context.kind == kindNever {
		return
	}
	if g.matchContexts == nil {
		g.matchContexts = map[*ast.MatchClause]valType{}
	}
	for _, clause := range pending {
		g.matchContexts[clause] = context
	}
}

func (g *gen) matchContextDependentBody(expr ast.Expression) bool {
	if array, ok := expr.(*ast.ArrayLiteral); ok {
		return len(array.Elements) == 0
	}
	call, ok := expr.(*ast.FunctionCall)
	if !ok {
		return false
	}
	if _, _, array := g.arrayFactory(call); array {
		return true
	}
	if len(call.Arguments) != 0 {
		return false
	}
	switch callee := call.Callee.(type) {
	case *ast.Identifier:
		return true
	case *ast.MemberAccessExpression:
		_, named := callee.Object.(*ast.Identifier)
		return named && !callee.Safe
	}
	return false
}

func (g *gen) probeMatchArmType(expr *ast.MatchExpression, clause *ast.MatchClause) (valType, error) {
	saved := g.overlay
	defer func() { g.overlay = saved }()
	overlay, err := g.overlayOf(clause.Pattern)
	if err != nil {
		return valType{}, err
	}
	g.overlay = overlay
	defer g.enterMatchArm(expr, clause)()
	return g.inferHandleType(clause.Body)
}
