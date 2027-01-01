package typechecker

import "able/interpreter-go/pkg/ast"

func (c *Checker) checkPropagationExpression(env *Environment, expr *ast.PropagationExpression, expected Type) ([]Diagnostic, Type) {
	bodyDiags, bodyType := c.checkOutcomeOperand(env, expr.Expression, expected)
	var diags []Diagnostic
	diags = append(diags, bodyDiags...)
	diags = append(diags, c.checkFailureOperand(expr, "'!'", bodyType)...)
	diags = append(diags, c.checkPropagationReturn(expr, bodyType)...)
	c.noteDeclaredFailures(expr, bodyType)
	success := stripOptionOrResultType(c, bodyType)
	if _, task := taskType(bodyType); task {
		success = UnknownType{} // reported: nothing waited for its result
	}
	c.infer.set(expr, success)
	return diags, success
}

// checkUnwrapExpression types postfix `!!` (spec §11.2.3): the operand's
// success type. Unlike `!`, it places no requirement on the enclosing return
// type, because failures are raised rather than returned.
func (c *Checker) checkUnwrapExpression(env *Environment, expr *ast.UnwrapExpression, expected Type) ([]Diagnostic, Type) {
	diags, operand := c.checkOutcomeOperand(env, expr.Expression, expected)
	diags = append(diags, c.checkFailureOperand(expr, "'!!'", operand)...)
	c.noteDeclaredFailures(expr, operand)
	success := stripOptionOrResultType(c, operand)
	if _, task := taskType(operand); task {
		success = UnknownType{}
	}
	c.infer.set(expr, success)
	return diags, success
}

func stripOptionOrResultType(c *Checker, t Type) Type {
	written := t
	t = normalizeSpecialType(expandAliasForUnion(t))
	if t == nil || isUnknownType(t) {
		return t
	}
	if c.unionIsError(t) {
		return buildUnionType()
	}
	switch v := t.(type) {
	case NullableType:
		return stripOptionOrResultType(c, v.Inner)
	case AppliedType:
		if name, ok := structName(v.Base); ok && name == "Result" && len(v.Arguments) > 0 {
			return stripOptionOrResultType(c, v.Arguments[0])
		}
		if unionBase, ok := v.Base.(UnionType); ok {
			if stripped, changed := stripFailureMembers(c, instantiateUnionTypeArgs(unionBase, v.Arguments).Variants); changed {
				return stripped
			}
		}
	case UnionLiteralType:
		if stripped, changed := stripFailureMembers(c, v.Members); changed {
			return stripped
		}
	case UnionType:
		if stripped, changed := stripFailureMembers(c, v.Variants); changed {
			return stripped
		}
	case MapType:
		return written // `HashMap K V` normalizes to a Map without its methods.
	}
	return t
}

// stripFailureMembers is the union of the members that are successes. A union
// without a failure member is unchanged: it keeps its name, and with it the
// methods declared for it.
func stripFailureMembers(c *Checker, variants []Type) (Type, bool) {
	var members []Type
	changed := false
	for _, member := range variants {
		if member == nil || isUnknownType(member) {
			continue
		}
		if isFailureType(c, member) {
			changed = true
			continue
		}
		stripped := stripOptionOrResultType(c, member)
		changed = changed || !sameType(stripped, member)
		members = append(members, stripped)
	}
	return buildUnionType(members...), changed
}

func (c *Checker) lookupErrorType() Type {
	if c == nil || c.global == nil {
		return StructType{StructName: "Error"}
	}
	if typ, ok := c.global.Lookup("Error"); ok && typ != nil {
		return typ
	}
	return StructType{StructName: "Error"}
}

func (c *Checker) checkRaiseStatement(env *Environment, stmt *ast.RaiseStatement) []Diagnostic {
	if stmt == nil {
		return nil
	}
	if stmt.Expression == nil {
		return []Diagnostic{{
			Message: "typechecker: raise requires an expression",
			Node:    stmt,
		}}
	}
	diags, raised := c.checkExpression(env, stmt.Expression)
	diags = append(diags, c.checkRaisedType(stmt, raised)...)
	c.infer.set(stmt, PrimitiveType{Kind: PrimitiveNil})
	return diags
}

func (c *Checker) checkRescueExpression(env *Environment, expr *ast.RescueExpression, expected Type) ([]Diagnostic, Type) {
	if expr == nil {
		return nil, UnknownType{}
	}

	var diags []Diagnostic
	monitoredDiags, monitoredType := c.checkExpressionWithExpectedType(env, expr.MonitoredExpression, expected)
	diags = append(diags, monitoredDiags...)

	branches, types := []ast.Expression{expr.MonitoredExpression}, []Type{monitoredType}
	errorType := c.lookupErrorType()
	reach := c.newClauseReachability(errorType)
	for _, clause := range expr.Clauses {
		if clause == nil {
			continue
		}
		diags = append(diags, c.checkClauseReachability(env, reach, clause)...)
		clauseEnv := env.Extend()
		if clause.Pattern != nil {
			if target, ok := clause.Pattern.(ast.AssignmentTarget); ok {
				diags = append(diags, c.bindWholePattern(clauseEnv, target, errorType, true, &patternIntent{clause: true})...)
			}
		}
		c.pushRescueContext()
		if clause.Guard != nil {
			guardDiags, guardType := c.checkExpression(clauseEnv, clause.Guard)
			diags = append(append(diags, guardDiags...), c.checkCondition("guard", clause.Guard, guardType)...)
		}
		bodyDiags, bodyType := c.checkExpressionWithExpectedType(clauseEnv, clause.Body, expected)
		diags = append(diags, bodyDiags...)
		branches, types = append(branches, clause.Body), append(types, bodyType)
		c.popRescueContext()
	}

	types, adoptDiags := c.adoptBranchSiblings(branches, types, expected)
	diags = append(diags, adoptDiags...)
	resultType := types[0]
	for _, typ := range types[1:] {
		resultType = mergeTypesAllowUnion(resultType, typ)
	}
	if isUnknownType(monitoredType) && !blockExits(expr.MonitoredExpression) {
		resultType = monitoredType // the handlers do not say what dynamic code returns
	}
	c.recordPatternCoverage(env, expr, errorType, expr.Clauses)
	c.infer.set(expr, resultType)
	return diags, resultType
}

func (c *Checker) checkOrElseExpression(env *Environment, expr *ast.OrElseExpression, expected Type) ([]Diagnostic, Type) {
	if expr == nil {
		return nil, UnknownType{}
	}

	var diags []Diagnostic
	exprDiags, exprType := c.checkOutcomeOperand(env, expr.Expression, expected)
	diags = append(diags, exprDiags...)
	diags = append(diags, c.checkOrOperand(expr, exprType)...)
	c.noteDeclaredFailures(expr, exprType)

	successType := stripOptionOrResultType(c, exprType)
	alwaysNil := exprType != nil && isNilType(normalizeSpecialType(expandAliasForUnion(exprType)))
	if alwaysNil {
		successType = UnknownType{} // only the handler yields a value
	}

	handlerType := Type(PrimitiveType{Kind: PrimitiveNil})
	handlerReturns := false
	if expr.Handler != nil {
		handlerEnv := env.Extend()
		if expr.ErrorBinding != nil {
			handlerEnv.Define(expr.ErrorBinding.Name, c.orFailureType(expr, exprType))
		}
		handlerDiags, inferredHandlerType := c.checkExpressionWithExpectedType(handlerEnv, expr.Handler, expected)
		diags = append(diags, handlerDiags...)
		handlerType = inferredHandlerType
		for _, stmt := range expr.Handler.Body {
			if stmt == nil {
				continue
			}
			if _, ok := stmt.(*ast.ReturnStatement); ok {
				handlerReturns = true
				break
			}
		}
	}

	resultType := successType
	if !handlerReturns && !isUnknownType(exprType) {
		// An unknown left side stays unknown: merging would drop it and claim
		// the handler's type alone.
		merged, adoptDiags := c.adoptBranchSiblings([]ast.Expression{expr.Expression, expr.Handler}, []Type{successType, handlerType}, expected)
		diags = append(diags, adoptDiags...)
		resultType = mergeTypesAllowUnion(merged[0], merged[1])
	}
	c.infer.set(expr, resultType)
	return diags, resultType
}

func (c *Checker) checkEnsureExpression(env *Environment, expr *ast.EnsureExpression, expected Type) ([]Diagnostic, Type) {
	if expr == nil {
		return nil, UnknownType{}
	}
	var diags []Diagnostic
	tryDiags, tryType := c.checkExpressionWithExpectedType(env, expr.TryExpression, expected)
	diags = append(diags, tryDiags...)

	if expr.EnsureBlock != nil {
		blockDiags, _ := c.checkExpression(env, expr.EnsureBlock)
		diags = append(diags, blockDiags...)
		diags = append(diags, c.unusedError(expr.EnsureBlock)...)
	}

	if tryType == nil {
		tryType = UnknownType{}
	}
	c.infer.set(expr, tryType)
	return diags, tryType
}

func (c *Checker) checkRethrowStatement(stmt *ast.RethrowStatement) []Diagnostic {
	if stmt == nil {
		return nil
	}
	// Without rescue-context tracking we simply allow rethrow.
	if !c.inRescueContext() {
		return []Diagnostic{{
			Message: "typechecker: rethrow is only valid inside rescue handlers",
			Node:    stmt,
		}}
	}
	c.infer.set(stmt, PrimitiveType{Kind: PrimitiveNil})
	return nil
}

func isFailureType(c *Checker, t Type) bool {
	if t == nil || isUnknownType(t) {
		return false
	}
	if prim, ok := t.(PrimitiveType); ok && prim.Kind == PrimitiveNil {
		return true
	}
	if iface, ok := t.(InterfaceType); ok && iface.InterfaceName == "Error" {
		return true
	}
	if name, ok := structName(t); ok && name == "Error" {
		return true
	}
	if ok, _ := c.typeImplementsInterface(t, InterfaceType{InterfaceName: "Error"}, nil); ok {
		return true
	}
	if union, ok := t.(UnionLiteralType); ok {
		for _, member := range union.Members {
			if isFailureType(c, member) {
				return true
			}
		}
	}
	return false
}
