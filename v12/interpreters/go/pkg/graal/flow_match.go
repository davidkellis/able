package graal

import "able/interpreter-go/pkg/ast"

// A clause body is inferred and lowered under the context its pattern
// established. The subject binding keeps its declared type in every arm:
// Able has no flow narrowing (spec 4.6.2).
func (g *gen) enterMatchArm(expr *ast.MatchExpression, clause *ast.MatchClause) func() {
	saved, hinted := g.hint, g.hinted
	if context, known := g.matchContexts[clause]; known {
		g.hint, g.hinted = context, true
	}
	return func() { g.hint, g.hinted = saved, hinted }
}

func (g *gen) scanMatchArm(expr *ast.MatchExpression, clause *ast.MatchClause) error {
	defer g.enterMatchArm(expr, clause)()
	if clause.Guard != nil {
		if err := g.scanCondition(clause.Guard); err != nil {
			return err
		}
	}
	return g.scanExpr(clause.Body)
}

func (g *gen) matchArmType(expr *ast.MatchExpression, clause *ast.MatchClause) (valType, error) {
	defer g.enterMatchArm(expr, clause)()
	if clause.Guard != nil && g.statementTerminates(clause.Guard) {
		return valType{kind: kindNever}, nil
	}
	return g.inferHandleType(clause.Body)
}

func (g *gen) scanBlockArm(block *ast.BlockExpression) error {
	if block == nil {
		return nil
	}
	return g.scanStmts(block.Body)
}
