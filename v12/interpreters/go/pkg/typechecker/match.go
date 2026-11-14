package typechecker

import "able/interpreter-go/pkg/ast"

func (c *Checker) checkMatchExpression(env *Environment, expr *ast.MatchExpression) ([]Diagnostic, Type) {
	var diags []Diagnostic
	if expr == nil {
		return nil, UnknownType{}
	}

	subjectDiags, subjectType := c.checkExpression(env, expr.Subject)
	diags = append(diags, subjectDiags...)

	branchTypes := make([]Type, 0, len(expr.Clauses))
	branches := make([]ast.Expression, 0, len(expr.Clauses))
	remaining, knownAlternatives := c.patternCoverageComponents(subjectType)
	reach := c.newClauseReachability(subjectType)
	for _, clause := range expr.Clauses {
		if clause == nil {
			continue
		}
		diags = append(diags, c.checkClauseReachability(env, reach, clause)...)
		clauseEnv := env.Extend()
		patternSubject := subjectType
		if knownAlternatives && len(remaining) == 1 && c.patternUniversallyIrrefutable(env, clause.Pattern) {
			patternSubject = remaining[0]
		}
		reachable := true
		if typed, ok := clause.Pattern.(*ast.TypedPattern); ok && typed.TypeAnnotation != nil && subjectType != nil && !isUnknownType(subjectType) {
			expected := c.resolveTypeReference(typed.TypeAnnotation)
			if expected != nil && !isUnknownType(expected) && !typeAssignable(subjectType, expected) {
				reachable = false
			}
		}
		if clause.Pattern != nil {
			if target, ok := clause.Pattern.(ast.AssignmentTarget); ok {
				diags = append(diags, c.bindPattern(clauseEnv, target, patternSubject, true, nil)...)
			}
		}
		if clause.Guard != nil {
			guardDiags, _ := c.checkExpression(clauseEnv, clause.Guard)
			diags = append(diags, guardDiags...)
		}
		bodyDiags, bodyType := c.checkExpression(clauseEnv, clause.Body)
		diags = append(diags, bodyDiags...)
		if !reachable {
			bodyType = UnknownType{}
		}
		branchTypes = append(branchTypes, bodyType)
		branches = append(branches, clause.Body)
		if knownAlternatives && clause.Guard == nil {
			uncovered := make([]Type, 0, len(remaining))
			for _, alternative := range remaining {
				if !c.patternIrrefutableForType(env, clause.Pattern, alternative) {
					uncovered = append(uncovered, alternative)
				}
			}
			remaining = uncovered
		}
	}

	branchTypes, adoptDiags := c.adoptBranchSiblings(branches, branchTypes)
	diags = append(diags, adoptDiags...)
	resultType := mergeBranchTypes(branchTypes)
	c.recordPatternCoverage(env, expr, subjectType, expr.Clauses)
	c.infer.set(expr, resultType)
	return diags, resultType
}
