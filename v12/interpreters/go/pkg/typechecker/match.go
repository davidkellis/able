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
	var bools boolLiteralCoverage
	reach := c.newClauseReachability(subjectType)
	clauseProblems := false
	for _, clause := range expr.Clauses {
		if clause == nil {
			continue
		}
		reachDiags := c.checkClauseReachability(env, reach, clause)
		if expr.DeclarationElse && len(reachDiags) != 0 && clause == expr.Clauses[len(expr.Clauses)-1] {
			reachDiags = []Diagnostic{{Message: "typechecker: the else block can never run: the pattern matches every value (spec 5.4)", Node: expr}}
		}
		diags = append(diags, reachDiags...)
		clauseProblems = clauseProblems || len(reachDiags) != 0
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
		var bodyDiags []Diagnostic
		var bodyType Type
		if hasExpected {
			bodyDiags, bodyType = c.checkExpressionWithExpectedType(clauseEnv, clause.Body, expected)
		} else {
			bodyDiags, bodyType = c.checkExpression(clauseEnv, clause.Body)
		}
		diags = append(diags, bodyDiags...)
		if !reachable {
			bodyType = UnknownType{}
		}
		branchTypes = append(branchTypes, bodyType)
		branches = append(branches, clause.Body)
		if knownAlternatives && clause.Guard == nil {
			bools.note(clause.Pattern)
			uncovered := make([]Type, 0, len(remaining))
			for _, alternative := range remaining {
				if !c.clauseCovers(env, &bools, clause.Pattern, alternative) {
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
	branchTypes, adoptDiags := c.adoptBranchSiblings(branches, branchTypes)
	diags = append(diags, adoptDiags...)
	resultType := mergeBranchTypes(branchTypes)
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
