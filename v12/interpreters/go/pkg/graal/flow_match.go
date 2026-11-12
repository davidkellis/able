package graal

import "able/interpreter-go/pkg/ast"

// A match stores a snapshot of its subject. Residual alternatives describe
// the original local only if no arm or guard can reassign that local.
func (g *gen) enterMatchFacts(expr *ast.MatchExpression, clause *ast.MatchClause) func() {
	sequence := g.enterSequenceFacts()
	saved, hinted := g.hint, g.hinted
	if context, known := g.matchContexts[clause]; known {
		g.hint, g.hinted = context, true
	}
	leave := func() { sequence(); g.hint, g.hinted = saved, hinted }
	id, ok := expr.Subject.(*ast.Identifier)
	if !ok || g.flowWrites(expr, false)[id.Name] {
		return leave
	}
	subject, ready := g.matchSubject[expr]
	if !ready || subject.typ.kind != kindOption {
		return leave
	}
	remaining := patternAlternatives(subject.typ)
	for _, previous := range expr.Clauses {
		if previous == clause {
			if len(remaining) == 0 {
				return leave
			}
			for _, typ := range remaining {
				if typ.kind == kindNil {
					return leave
				}
			}
			g.nonNilReads[id.Name] = true
			return leave
		}
		if previous.Guard == nil {
			remaining = g.residualPatternTypes(previous.Pattern, remaining)
		}
	}
	return leave
}

func (g *gen) scanMatchArm(expr *ast.MatchExpression, clause *ast.MatchClause) error {
	defer g.enterMatchFacts(expr, clause)()
	if clause.Guard != nil {
		if err := g.scanCondition(clause.Guard); err != nil {
			return err
		}
	}
	return g.scanExpr(clause.Body)
}

func (g *gen) matchArmType(expr *ast.MatchExpression, clause *ast.MatchClause) (valType, error) {
	defer g.enterMatchFacts(expr, clause)()
	if clause.Guard != nil && g.statementTerminates(clause.Guard) {
		return valType{kind: kindNever}, nil
	}
	return g.inferHandleType(clause.Body)
}
