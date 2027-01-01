package typechecker

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

func (c *Checker) checkIfExpressionWithExpectedType(
	env *Environment,
	expr *ast.IfExpression,
	expected Type,
) ([]Diagnostic, Type) {
	var diagnostics []Diagnostic
	// Names a condition introduces are scoped to its branch (spec 8.1.1).
	ifEnv := env.Extend()
	c.markConditionAssignment(expr.IfCondition)
	conditionDiagnostics, conditionType := c.checkExpression(ifEnv, expr.IfCondition)
	diagnostics = append(append(diagnostics, conditionDiagnostics...), c.checkCondition("if", expr.IfCondition, conditionType)...)

	branchTypes := make([]Type, 0, 2+len(expr.ElseIfClauses))
	branches := make([]ast.Expression, 0, 2+len(expr.ElseIfClauses))
	checkBranch := func(env *Environment, branch ast.Expression) {
		branches = append(branches, branch)
		if branch == nil {
			branchTypes = append(branchTypes, UnknownType{})
			return
		}
		var branchDiagnostics []Diagnostic
		var branchType Type
		if expected != nil && !isUnknownType(expected) {
			branchDiagnostics, branchType = c.checkExpressionWithExpectedType(env, branch, expected)
		} else {
			branchDiagnostics, branchType = c.checkExpression(env, branch)
		}
		diagnostics = append(diagnostics, branchDiagnostics...)
		branchTypes = append(branchTypes, branchType)
	}

	checkBranch(ifEnv, expr.IfBody)
	for _, clause := range expr.ElseIfClauses {
		if clause == nil {
			continue
		}
		clauseEnv := env.Extend()
		c.markConditionAssignment(clause.Condition)
		clauseDiagnostics, clauseType := c.checkExpression(clauseEnv, clause.Condition)
		diagnostics = append(append(diagnostics, clauseDiagnostics...), c.checkCondition("if", clause.Condition, clauseType)...)
		checkBranch(clauseEnv, clause.Body)
	}
	if expr.ElseBody != nil {
		checkBranch(env, expr.ElseBody)
	} else {
		var missing Type = PrimitiveType{Kind: PrimitiveNil}
		if c.completing[expr] {
			missing = StructType{StructName: "void"}
		}
		branchTypes = append(branchTypes, missing)
		branches = append(branches, nil)
	}
	if expected == nil || isUnknownType(expected) {
		var adoptDiagnostics []Diagnostic
		branchTypes, adoptDiagnostics = c.adoptBranchSiblings(branches, branchTypes, expected)
		diagnostics = append(diagnostics, adoptDiagnostics...)
	}

	resultType := c.joinBranches(branches, branchTypes)
	if expected != nil && !isUnknownType(expected) {
		allContextual := true
		for _, branchType := range branchTypes {
			if !c.typeAssignableInExpectedContext(branchType, expected) {
				allContextual = false
				break
			}
		}
		if allContextual {
			resultType = expected
		}
	}
	c.infer.set(expr, resultType)
	return diagnostics, resultType
}

// noteCompletingIfs marks the `if`s without `else` that give the result of a
// callable returning a union with void but without nil, such as `!void`: not
// running a branch then completes the callable, as it does for `-> void`.
func (c *Checker) noteCompletingIfs(body ast.Expression, result Type) {
	members := expectedMembers(result)
	completes := slices.ContainsFunc(members, isVoidType) && !typeIncludesNil(result)
	ast.ResultIfs(body, func(expr *ast.IfExpression) {
		if completes {
			if c.completing == nil {
				c.completing = map[*ast.IfExpression]bool{}
			}
			c.completing[expr] = true
		} else {
			delete(c.completing, expr) // another expected type tried before
		}
	})
}

// joinBranches is the union of the branches' types. In a lambda whose parameter
// types are not known yet, a branch that waits for them leaves the whole
// undetermined: the other branches alone (`nil`) would fix it too narrowly.
func (c *Checker) joinBranches(branches []ast.Expression, types []Type) Type {
	if c.openLambdas > 0 {
		for i, typ := range types {
			if branches[i] != nil && isUnknownType(typ) && !blockExits(branches[i]) {
				return UnknownType{}
			}
		}
	}
	c.noteSiblingFunctions(types)
	return buildUnionType(c.withoutOpenDuplicates(types)...)
}

func (c *Checker) typeAssignableInExpectedContext(actual, expected Type) bool {
	return !c.rejectsParameterValue(actual, expected, nil) && c.convertsInExpectedContext(actual, expected)
}

// convertsInExpectedContext is typeAssignableInExpectedContext where a type
// parameter in expected may be one that a call still has to infer.
func (c *Checker) convertsInExpectedContext(actual, expected Type) bool {
	return !ambiguousLiteralUnion(actual, expected) && (c.typeAssignableAsWhole(actual, expected) || c.unionMembersAssignable(actual, expected))
}

// unionMembersAssignable reports whether each member of actual converts into
// some member of expected, however the two unions are nested or spelled. Only
// void itself fits a void member.
func (c *Checker) unionMembersAssignable(actual, expected Type) bool {
	sources, known := c.patternCoverageComponents(actual)
	if !known {
		return false
	}
	targets, known := c.patternCoverageComponents(expected)
	if !known || len(sources) == 1 && len(targets) == 1 {
		return false
	}
	for _, source := range sources {
		fits := false
		for _, target := range targets {
			if isVoidType(source) || isVoidType(target) || isNilType(source) || isNilType(target) {
				fits = sameType(source, target)
			} else {
				fits = typeFits(source, target) || c.typeAssignableToExpectedInterfaceMember(source, target)
			}
			if fits {
				break
			}
		}
		if !fits {
			return false
		}
	}
	return true
}

func (c *Checker) typeAssignableAsWhole(actual, expected Type) bool {
	if actual == nil || isUnknownType(actual) {
		return true
	}
	if success, ok := resultSuccessType(expandAliasForUnion(expected)); ok {
		return c.resultMemberAssignable(actual, success)
	}
	if typeAssignable(actual, expected) || c.functionConverts(actual, expected) {
		return true
	}
	if _, ok := normalizeResultReturn(actual, expected); ok {
		return true
	}
	if c.typeAssignableToExpectedInterfaceMember(actual, expected) {
		return true
	}
	nullable, ok := expected.(NullableType)
	if !ok {
		return false
	}
	if primitive, ok := actual.(PrimitiveType); ok && primitive.Kind == PrimitiveNil {
		return true
	}
	if _, alreadyNullable := actual.(NullableType); alreadyNullable {
		return false
	}
	if isVoidType(nullable.Inner) {
		return typeFits(actual, nullable.Inner)
	}
	if typeAssignable(actual, nullable.Inner) {
		return true
	}
	if _, ok := normalizeResultReturn(actual, nullable.Inner); ok {
		return true
	}
	return c.typeAssignableToExpectedInterfaceMember(actual, nullable.Inner)
}
