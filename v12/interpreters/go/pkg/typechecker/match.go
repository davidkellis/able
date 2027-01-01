package typechecker

import "able/interpreter-go/pkg/ast"

func (c *Checker) checkMatchExpression(env *Environment, expr *ast.MatchExpression) ([]Diagnostic, Type) {
	return c.checkMatchExpressionWithExpectedType(env, expr, nil)
}

// With an expected type, every clause body is checked against it; the match
// has that type when every body fits, otherwise the union of the bodies'
// types (spec 8.1.2), so a body that fits no member is reported where the
// value is used.
func (c *Checker) checkMatchExpressionWithExpectedType(env *Environment, expr *ast.MatchExpression, expected Type) ([]Diagnostic, Type) {
	var diags []Diagnostic
	hasExpected := expected != nil && !isUnknownType(expected)
	if expr == nil {
		return nil, UnknownType{}
	}

	subjectDiags, subjectType := c.checkExpression(env, expr.Subject)
	diags = append(diags, subjectDiags...)

	branchTypes := make([]Type, 0, len(expr.Clauses))
	branches := make([]ast.Expression, 0, len(expr.Clauses))
	remaining, knownAlternatives := c.patternCoverageComponents(subjectType)
	var joint jointCoverage
	reach := c.newClauseReachability(subjectType)
	reach.declaration = expr.DeclarationElse
	clauseProblems := false
	for _, clause := range expr.Clauses {
		if clause == nil {
			continue
		}
		reachDiags := c.checkClauseReachability(env, reach, clause)
		if expr.DeclarationElse && clause == expr.Clauses[len(expr.Clauses)-1] {
			reachDiags = nil // an `else` may follow an irrefutable pattern (spec 5.4)
		}
		diags = append(diags, reachDiags...)
		clauseProblems = clauseProblems || len(reachDiags) != 0
		clauseEnv := env.Extend()
		patternSubject := subjectType
		if knownAlternatives && c.patternUniversallyIrrefutable(env, clause.Pattern) {
			if len(remaining) == 1 {
				patternSubject = remaining[0]
			} else if member, found := c.remainingMember(subjectType, remaining); found {
				patternSubject = member
			}
		} else if rest := buildUnionType(remaining...); knownAlternatives && len(remaining) != 0 && unnamedStructPattern(clause.Pattern) && c.mayHoldAnyStruct(subjectType) && !c.mayHoldAnyStruct(rest) {
			patternSubject = rest // `case { at }` after `case e: Error` on a `!Token`
		}
		if clause.Pattern != nil {
			if target, ok := clause.Pattern.(ast.AssignmentTarget); ok {
				diags = append(diags, c.bindWholePattern(clauseEnv, target, patternSubject, true, &patternIntent{clause: true})...)
			}
		}
		if clause.Guard != nil {
			guardDiags, guardType := c.checkExpression(clauseEnv, clause.Guard)
			diags = append(append(diags, guardDiags...), c.checkCondition("guard", clause.Guard, guardType)...)
		}
		var bodyDiags []Diagnostic
		var bodyType Type
		if hasExpected {
			bodyDiags, bodyType = c.checkExpressionWithExpectedType(clauseEnv, clause.Body, expected)
		} else {
			bodyDiags, bodyType = c.checkExpression(clauseEnv, clause.Body)
		}
		diags = append(diags, bodyDiags...)
		if c.oneCallsBody && len(reachDiags) != 0 && !expr.DeclarationElse {
			continue // the clause is there for the types of other calls
		}
		if len(reachDiags) != 0 {
			bodyType = UnknownType{} // the clause is reported; its value never exists
		}
		branchTypes = append(branchTypes, bodyType)
		branches = append(branches, clause.Body)
		if knownAlternatives && clause.Guard == nil {
			uncovered := make([]Type, 0, len(remaining))
			for _, alternative := range remaining {
				if !c.clauseCovers(env, &joint, clause.Pattern, alternative) {
					uncovered = append(uncovered, alternative)
				}
			}
			remaining = uncovered
		}
	}

	if !clauseProblems { // an impossible or unreachable clause is reported already
		diags = append(diags, c.nonExhaustiveMatchDiagnostic(env, expr, subjectType, reach)...)
	}
	if expr.Optional { // `match?` evaluates to nil when no clause matches
		branchTypes = append(branchTypes, PrimitiveType{Kind: PrimitiveNil})
		branches = append(branches, nil)
	}
	if expr.DeclarationElse && len(expr.Clauses) != 0 {
		if block := expr.Clauses[len(expr.Clauses)-1]; block != nil && !blockExits(block.Body) {
			diags = append(diags, Diagnostic{
				Message: "typechecker: an else block must not complete normally: end every path with return, raise, rethrow, break or continue (spec 5.4)",
				Node:    expr,
			})
		}
	}
	branchTypes, adoptDiags := c.adoptBranchSiblings(branches, branchTypes, expected)
	diags = append(diags, adoptDiags...)
	resultType := c.joinBranches(branches, branchTypes)
	if hasExpected {
		fits := true
		for _, branchType := range branchTypes {
			if !c.typeAssignableInExpectedContext(branchType, expected) {
				fits = false
				break
			}
		}
		if fits {
			resultType = expected
		} else if isUnknownType(resultType) {
			resultType = buildUnionType(branchTypes...)
		}
	}
	c.recordPatternCoverage(env, expr, subjectType, expr.Clauses)
	c.infer.set(expr, resultType)
	return diags, resultType
}
