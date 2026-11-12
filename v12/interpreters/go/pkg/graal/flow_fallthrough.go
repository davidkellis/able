package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) enterSequenceFacts() func() {
	previous := g.nonNilReads
	g.nonNilReads = make(map[string]bool, len(previous))
	for name, known := range previous {
		g.nonNilReads[name] = known
	}
	return func() { g.nonNilReads = previous }
}

// If all explicit arms transfer control, reaching the next statement proves
// their conditions false. Facts stay within this statement sequence; a break
// or continue cannot carry them outside its loop.
func (g *gen) noteFallthrough(stmt ast.Statement) {
	g.forgetWrittenFacts(stmt, false)
	expression, ok := stmt.(*ast.IfExpression)
	if !ok || expression.ElseBody != nil || !g.statementTerminates(expression.IfBody) {
		return
	}
	for _, clause := range expression.ElseIfClauses {
		if !g.statementTerminates(clause.Body) {
			return
		}
	}
	g.noteNonNilCondition(expression.IfCondition, false)
	for _, clause := range expression.ElseIfClauses {
		g.noteNonNilCondition(clause.Condition, false)
	}
}
