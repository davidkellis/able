package typechecker

import (
	"fmt"
	"math/big"

	"able/interpreter-go/pkg/ast"
)

func (c *Checker) checkExpression(env *Environment, expr ast.Expression) ([]Diagnostic, Type) {
	if placeholder, ok := expr.(*ast.PlaceholderExpression); ok && c.placeholderArguments[placeholder] {
		c.infer.set(expr, UnknownType{})
		return nil, UnknownType{}
	}
	if placeholder, ok := expr.(*ast.PlaceholderExpression); ok {
		if typ, ok := c.placeholderTypes[placeholder]; ok {
			c.infer.set(expr, typ)
			return nil, typ
		}
	}
	if plan, ok := c.placeholderLambdaPlan(env, expr); ok {
		var diags []Diagnostic
		if call, ok := expr.(*ast.FunctionCall); ok && len(call.Using) != 0 && placeholderArgumentsOnly(call) {
			// Partial application fixes the call's selections (spec 10.3.5),
			// so the call is checked with its placeholders unknown.
			diags = c.checkPlaceholderUsingCall(env, call)
		} else if ok {
			diags = c.checkPlaceholderCallArity(env, call)
		} else if branch, ok := expr.(*ast.IfExpression); ok {
			diags = placeholderConditionDiagnostics(branch)
		}
		params := make([]Type, plan.paramCount)
		for i := range params {
			params[i] = UnknownType{}
		}
		fnType := FunctionType{Params: params, Return: UnknownType{}}
		c.infer.set(expr, fnType)
		return diags, fnType
	}
	switch e := expr.(type) {
	case *ast.IntegerLiteral:
		suffix := "i32"
		explicit := false
		if e.IntegerType != nil {
			suffix = string(*e.IntegerType)
			explicit = true
		}
		literal := new(big.Int)
		if e.Value != nil {
			literal = new(big.Int).Set(e.Value)
		}
		typ := IntegerType{Suffix: suffix, Literal: literal, Explicit: explicit}
		c.infer.set(e, typ)
		return c.suffixedLiteralFitDiagnostics(e), typ
	case *ast.FloatLiteral:
		suffix := "f64"
		if e.FloatType != nil {
			suffix = string(*e.FloatType)
		}
		typ := FloatType{Suffix: suffix}
		c.infer.set(e, typ)
		return floatLiteralFitDiagnostics(e, typ), typ
	case *ast.BooleanLiteral:
		typ := PrimitiveType{Kind: PrimitiveBool}
		c.infer.set(e, typ)
		return nil, typ
	case *ast.NilLiteral:
		typ := PrimitiveType{Kind: PrimitiveNil}
		c.infer.set(e, typ)
		return nil, typ
	case *ast.StringLiteral:
		typ := PrimitiveType{Kind: PrimitiveString}
		c.infer.set(e, typ)
		return nil, typ
	case *ast.CharLiteral:
		typ := PrimitiveType{Kind: PrimitiveChar}
		c.infer.set(e, typ)
		return nil, typ
	case *ast.IteratorLiteral:
		diags, iteratorType := c.checkIteratorLiteral(env, e)
		c.infer.set(e, iteratorType)
		return diags, iteratorType
	case *ast.LoopExpression:
		diags, loopType := c.checkLoopExpression(env, e, nil)
		c.infer.set(e, loopType)
		return diags, loopType
	case *ast.ImplicitMemberExpression:
		// `#name` is `self.name` on the implicit receiver (spec 7.6.2); without
		// a known receiver it stays unknown.
		if member := c.implicitMemberAccess(env, e); member != nil {
			diags, typ := c.checkExpression(env, member)
			c.infer.set(e, typ)
			return diags, typ
		}
		c.infer.set(e, UnknownType{})
		return nil, UnknownType{}
	case *ast.PlaceholderExpression:
		c.infer.set(e, UnknownType{})
		return nil, UnknownType{}
	case *ast.ArrayLiteral:
		return c.checkArrayLiteral(env, e)
	case *ast.MapLiteral:
		return c.checkMapLiteral(env, e, nil)
	case *ast.BlockExpression:
		return c.checkBlockExpressionWithExpectedType(env, e, nil)
	case *ast.IfExpression:
		return c.checkIfExpressionWithExpectedType(env, e, nil)
	case *ast.UnaryExpression:
		return c.checkUnaryExpression(env, e)
	case *ast.TypeCastExpression:
		return c.checkTypeCastExpression(env, e)
	case *ast.BinaryExpression:
		return c.checkBinaryExpression(env, e)
	case *ast.LambdaExpression:
		return c.checkLambdaExpression(env, e)
	case *ast.FunctionCall:
		return c.checkFunctionCallExpression(env, e)
	case *ast.AssignmentExpression:
		diags := c.checkAssignmentValue(env, e)
		result, ok := c.infer.get(e)
		if !ok {
			result = UnknownType{}
		}
		return diags, result
	case *ast.MemberAccessExpression:
		diags, typ := c.checkMemberAccess(env, e)
		if selection, selected := c.methodSelections[e]; selected && len(selection.Overloads) > 1 {
			// As a value, the context selects one of the overloads (spec 7.7).
			typ = FunctionOverloadType{Overloads: selection.Overloads}
			if receiver, _ := c.infer.get(e.Object); e.Safe && typeCanBeNil(receiver) {
				typ = safeAccessValueType(typ)
			}
			c.infer.set(e, typ)
		}
		return diags, typ
	case *ast.IndexExpression:
		return c.checkIndexExpression(env, e)
	case *ast.StructLiteral:
		return c.checkStructLiteral(env, e)
	case *ast.MatchExpression:
		return c.checkMatchExpression(env, e)
	case *ast.RangeExpression:
		return c.checkRangeExpression(env, e)
	case *ast.RescueExpression:
		return c.checkRescueExpression(env, e, nil)
	case *ast.OrElseExpression:
		return c.checkOrElseExpression(env, e, nil)
	case *ast.EnsureExpression:
		return c.checkEnsureExpression(env, e, nil)
	case *ast.BreakpointExpression:
		return c.checkBreakpointExpression(env, e, nil)
	case *ast.StringInterpolation:
		return c.checkStringInterpolation(env, e)
	case *ast.SpawnExpression:
		return c.checkSpawnExpression(env, e)
	case *ast.AwaitExpression:
		return c.checkAwaitExpression(env, e)
	case *ast.PropagationExpression:
		return c.checkPropagationExpression(env, e, nil)
	case *ast.UnwrapExpression:
		return c.checkUnwrapExpression(env, e, nil)
	case *ast.Identifier:
		if e.TypeReceiver != nil {
			typ := c.resolveTypeReference(e.TypeReceiver)
			c.infer.set(e, typ)
			return nil, typ
		}
		if typ, ok := env.Lookup(e.Name); ok {
			c.infer.set(e, typ)
			c.notePackageUse(env, e)
			return append(c.typeNameValueDiagnostics(env, e, typ), c.earlyPackageVariable(env, e)...), typ
		}
		if c.bodySelf.named(e.Name) && c.bodySelf.self != nil {
			c.infer.set(e, c.bodySelf.self)
			return nil, c.bodySelf.self
		}
		if c.typeParamInScope(e.Name) {
			typ := TypeParameterType{ParameterName: e.Name}
			c.infer.set(e, typ)
			return nil, typ
		}
		if c.allowDynamicLookups {
			c.infer.set(e, UnknownType{})
			return nil, UnknownType{}
		}
		diag := Diagnostic{Message: undefinedIdentifierMessage(env, e.Name), Node: expr}
		return []Diagnostic{diag}, UnknownType{}
	default:
		diag := Diagnostic{Message: fmt.Sprintf("typechecker: unsupported expression %T", expr), Node: expr}
		return []Diagnostic{diag}, UnknownType{}
	}
}

func (c *Checker) checkTypeCastExpression(env *Environment, expr *ast.TypeCastExpression) ([]Diagnostic, Type) {
	if expr.Optional {
		return c.checkOptionalCast(env, expr)
	}
	var diags []Diagnostic
	targetType := c.resolveTypeReference(expr.TargetType)
	var expected Type
	if CastTypesLiteral(expr.Expression) {
		expected = targetType
	}
	valueDiags, valueType := c.checkExpressionWithExpectedType(env, expr.Expression, expected)
	if _, number := primitiveNumericTarget(targetType); !number && !typeAssignable(valueType, targetType) {
		// `box(1) as Box u8` types the literal, as `[1] as Array u8` does.
		c.noteOpenExpression(env, expr.Expression)
		if adopted, ok := c.adoptCallContext(expr.Expression, valueType, targetType); ok {
			valueDiags, valueType = nil, adopted
		}
	}
	diags = append(diags, valueDiags...)
	c.infer.set(expr, targetType)
	if isUnknownType(valueType) || isUnknownType(targetType) {
		return diags, targetType
	}
	// typeAssignable lets ?T stand for T; a cast from a nullable source to a
	// non-nullable target is a narrowing (rule 5), whose member must match.
	if typeAssignable(valueType, targetType) && !c.nullableToNonNullable(valueType, targetType) {
		return diags, targetType
	}
	if isNumericType(valueType) && isNumericType(targetType) {
		return diags, targetType
	}
	if _, _, ok := interfaceFromType(targetType); ok {
		if detail := c.staticInterfaceUpcastAmbiguity(valueType, targetType); detail != "" {
			diags = append(diags, Diagnostic{
				Message: "typechecker: " + detail,
				Node:    expr.Expression,
			})
		}
		// An explicit interface cast is a runtime-checked upcast. The checker
		// may use a proven implementation for other decisions, but lack of that
		// proof must not reject the cast itself (spec §6.3.5 C1/N3).
		return diags, targetType
	}
	if nullable, ok := targetType.(NullableType); ok {
		if iface, args, ok := interfaceFromType(nullable.Inner); ok {
			if okImpl, _ := c.typeImplementsInterface(valueType, iface, args); okImpl {
				return diags, targetType
			}
		}
	}
	if iface, _, ok := interfaceFromType(targetType); ok && iface.InterfaceName == "Error" {
		if isResultType(valueType) {
			return diags, targetType
		}
	}
	if isErrorLikeType(c, valueType) {
		if name, ok := structName(targetType); ok && name != "" {
			return diags, targetType
		}
	}
	if c.castNarrows(valueType, targetType) {
		return diags, targetType
	}
	note := ""
	if result, ok := expr.TargetType.(*ast.ResultTypeExpression); ok {
		note = "; a cast has no `!`: write `as " + typeName(c.resolveTypeReference(result.InnerType)) + "`"
	}
	switch {
	case typeName(targetType) == "char" && isIntegerType(valueType):
		note = "; write `char.from_code(n)`, a method of able.text.string"
	case typeName(valueType) == "char" && isIntegerType(targetType):
		note = "; write `c.code()`, a method of able.text.string"
	}
	diags = append(diags, Diagnostic{
		Message: fmt.Sprintf("typechecker: cannot cast %s to %s%s", typeName(valueType), typeName(targetType), note),
		Node:    expr,
	})
	return diags, targetType
}

func isErrorLikeType(c *Checker, t Type) bool {
	if t == nil || isUnknownType(t) {
		return false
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
			if isErrorLikeType(c, member) {
				return true
			}
		}
	}
	return false
}

func (c *Checker) checkExpressionWithExpectedType(env *Environment, expr ast.Expression, expected Type) ([]Diagnostic, Type) {
	if expr == nil || expected == nil || isUnknownType(expected) {
		return c.checkExpression(env, expr)
	}
	if literal, floating := expr.(*ast.FloatLiteral); floating && literal.FloatType == nil {
		target := c.numericLiteralContext(expected)
		if misfit := floatLiteralFitDiagnostics(literal, target); len(misfit) != 0 {
			c.infer.set(expr, target)
			return misfit, target
		}
	}
	c.narrowLocalFromExpected(env, expr, expected)
	if index, ok := expr.(*ast.IndexExpression); ok && index != nil {
		c.narrowLocalFromIndexRead(env, index, expected)
	}
	if lambda, ok := expr.(*ast.LambdaExpression); ok && lambda != nil {
		// `?(A -> B)` and `!(A -> B)` type a lambda through their callable.
		inner := expected
		if nullable, ok := inner.(NullableType); ok {
			inner = nullable.Inner
		} else if success, ok := resultSuccessType(inner); ok {
			inner = success
		}
		if callable, ok := callableContext(inner); ok {
			return c.checkLambdaExpressionWithExpectedType(env, lambda, &callable)
		}
	}
	if expectedCallable, ok := callableContext(expected); ok {
		if lambda, ok := expr.(*ast.LambdaExpression); ok && lambda != nil {
			return c.checkLambdaExpressionWithExpectedType(env, lambda, &expectedCallable)
		}
		if identifier, ok := expr.(*ast.Identifier); ok && identifier != nil {
			diags, constrained, matched := c.constrainLocalLambdaArgument(
				env,
				identifier,
				expectedCallable,
			)
			if matched {
				c.infer.set(identifier, constrained)
				return diags, constrained
			}
		}
	}
	if _, callable := expected.(FunctionType); callable {
		// A placeholder lambda (`@ + x` returned as `i32 -> i32`) takes the
		// expected function type of its arity (spec 7.6.3).
		if _, lambda := c.placeholderLambdaPlan(env, expr); lambda {
			return c.checkPlaceholderArgument(env, expr, expected)
		}
	}
	if literal, ok := expr.(*ast.IteratorLiteral); ok && literal != nil {
		diags, typ := c.checkIteratorLiteral(env, literal, expected)
		c.infer.set(literal, typ)
		return diags, typ
	}
	if literal, ok := expr.(*ast.MapLiteral); ok {
		return c.checkMapLiteral(env, literal, expected)
	}
	if literal, ok := expr.(*ast.StructLiteral); ok && literal != nil {
		return c.checkStructLiteral(env, literal, expected)
	}
	if literal, ok := expr.(*ast.ArrayLiteral); ok && literal != nil {
		return c.checkArrayLiteralWithExpectedType(env, literal, expected)
	}
	if block, ok := expr.(*ast.BlockExpression); ok && block != nil {
		return c.checkBlockExpressionWithExpectedType(env, block, expected)
	}
	if call, ok := expr.(*ast.FunctionCall); ok && call != nil {
		if _, lambda := c.placeholderLambdaPlan(env, call); lambda {
			if _, callable := callableContext(expected); callable {
				return c.checkPlaceholderArgument(env, call, expected)
			}
			return c.checkExpression(env, call)
		}
		return c.checkFunctionCallExpressionWithExpectedReturn(env, call, expected)
	}
	if conditional, ok := expr.(*ast.IfExpression); ok && conditional != nil {
		return c.checkIfExpressionWithExpectedType(env, conditional, expected)
	}
	switch target := expr.(type) {
	case *ast.BinaryExpression:
		if target.Operator == "|>" || target.Operator == "|>>" {
			return c.checkPipe(env, target, expected)
		}
	case *ast.MemberAccessExpression:
		diags, typ := c.checkExpression(env, target)
		if c.retypeReceiver(env, target, nil, diags, typ, expected) {
			diags, typ = c.checkExpression(env, target)
			delete(c.receiverChecks, target.Object)
		}
		if callable, ok := c.overloadContext(typ, expected); !ok || !completeMonomorphicFunctionType(callable) {
			return diags, typ
		}
	case *ast.BreakpointExpression:
		return c.checkBreakpointExpression(env, target, expected)
	case *ast.LoopExpression:
		return c.checkLoopExpression(env, target, expected)
	case *ast.RescueExpression:
		return c.checkRescueExpression(env, target, expected)
	case *ast.EnsureExpression:
		return c.checkEnsureExpression(env, target, expected)
	case *ast.PropagationExpression, *ast.UnwrapExpression, *ast.OrElseExpression:
		if _, lambda := c.placeholderLambdaPlan(env, expr); !lambda {
			return c.checkOutcomeWithExpectedType(env, expr, expected)
		}
	}
	if match, ok := expr.(*ast.MatchExpression); ok && match != nil && !ast.HasVisiblePlaceholder(match.Subject) {
		return c.checkMatchExpressionWithExpectedType(env, match, expected)
	}
	if _, callable := callableContext(expected); callable {
		// A placeholder lambda (`@ + x` returned as `i32 -> i32`) takes the
		// expected function type of its arity (spec 7.6.3).
		if _, lambda := c.placeholderLambdaPlan(env, expr); lambda {
			return c.checkPlaceholderArgument(env, expr, expected)
		}
	}
	diags, actual := c.checkExpression(env, expr)
	if callable, ok := c.overloadContext(actual, expected); ok && completeMonomorphicFunctionType(callable) {
		contextDiags, resolved := c.contextualFunctionValue(expr, actual, callable)
		diags = append(diags, contextDiags...)
		actual = resolved
		c.infer.set(expr, actual)
	}
	if adopted, ok := c.adoptNumericLiteralContext(expr, actual, expected); ok {
		return diags, adopted
	}
	return append(diags, c.unboundedLiteralDiagnostics(expr, expected)...), actual
}

func (c *Checker) checkBlockExpressionWithExpectedType(env *Environment, e *ast.BlockExpression, expected Type) ([]Diagnostic, Type) {
	blockEnv := env.Extend()
	c.pushBlockImportFrame()
	defer c.popBlockImportFrame()
	c.defineLocalFunctions(blockEnv, e)
	var (
		diags      []Diagnostic
		resultType Type = UnknownType{}
	)
	if len(e.Body) == 0 {
		resultType = StructType{StructName: "void"} // `void` and `{}` (spec 4)
	}
	locals := localReturnInferenceFor(e.Body)
loop:
	for idx, stmt := range e.Body {
		diags = append(diags, c.inferLocalReturnsAt(blockEnv, locals, stmt)...)
		switch s := stmt.(type) {
		case *ast.ReturnStatement:
			diags = append(diags, c.checkStatement(blockEnv, s)...)
			break loop
		case *ast.AssignmentExpression:
			assignDiags := c.checkAssignmentValue(blockEnv, s)
			diags = append(diags, assignDiags...)
			if idx == len(e.Body)-1 {
				// The value stored, as converted; an index write may fail (14.1.1).
				if inferred, ok := c.infer.get(s); ok {
					resultType = inferred
				}
			}
		case ast.Expression:
			var exprDiags []Diagnostic
			var exprType Type
			if idx == len(e.Body)-1 {
				exprDiags, exprType = c.checkExpressionWithExpectedType(blockEnv, s, expected)
			} else {
				exprDiags, exprType = c.checkExpression(blockEnv, s)
			}
			diags = append(diags, exprDiags...)
			if idx == len(e.Body)-1 {
				resultType = exprType
			}
		default:
			stmtDiags, value := c.checkBlockStatement(blockEnv, s, idx == len(e.Body)-1, expected)
			diags = append(diags, stmtDiags...)
			if value != nil {
				resultType = value
			}
		}
	}
	diags = append(diags, c.unusedErrors(e.Body)...)
	if last := len(e.Body) - 1; last >= 0 {
		if value, ok := e.Body[last].(ast.Expression); ok {
			c.noteOpenExpression(blockEnv, value)
		}
	}
	if c.designatedBlockValue(resultType, expected) {
		resultType = expected
	}
	c.infer.set(e, resultType)
	return diags, resultType
}

func (c *Checker) checkFunctionCallExpressionWithExpectedReturn(env *Environment, e *ast.FunctionCall, expectedReturn Type) (diags []Diagnostic, resultType Type) {
	e.TypeArguments = c.writtenTypeArguments(e.TypeArguments)
	safeCall := false
	writtenExpectation := expectedReturn
	defer func() {
		if safeCall {
			resultType = safeAccessValueType(resultType)
			c.infer.set(e, resultType)
		}
		if result, unknown := c.resultOfUnknownArguments(e, resultType); unknown {
			resultType = result
			c.infer.set(e, resultType)
		}
		if member, ok := e.Callee.(*ast.MemberAccessExpression); ok {
			if c.retypeReceiver(env, member, e, diags, resultType, writtenExpectation) {
				safeCall = false // done by the second check
				defer c.retypingOnce(member)()
				diags, resultType = c.checkFunctionCallExpressionWithExpectedReturn(env, e, writtenExpectation)
				return
			}
		}
		c.noteOpenCall(e, resultType)
		c.explainEarlierUse(env, e, diags)
	}()
	var builtinName string
	if ident, ok := e.Callee.(*ast.Identifier); ok && ident != nil {
		builtinName = ident.Name
	}
	if yieldDiags, yielded := c.checkGeneratorYieldCall(env, e); yielded {
		return yieldDiags, StructType{StructName: "void"}
	}
	if rangeDiags, rangeType, isRange := c.checkRangeCall(env, e); isRange {
		return rangeDiags, rangeType
	}
	argTypes := make([]Type, len(e.Arguments))
	calleeType := Type(UnknownType{})
	calleeExpr := e.Callee
	if lambda, ok := calleeExpr.(*ast.LambdaExpression); ok && untypedLambdaParameters(lambda, len(e.Arguments)) {
		diags, resultType = c.checkLambdaCall(env, e, lambda, c.outcomeExpectation(expectedReturn, FunctionType{}))
		c.infer.set(e, resultType)
		return diags, resultType
	}
	if implicit, ok := calleeExpr.(*ast.ImplicitMemberExpression); ok {
		// `#name(...)` is the method call `self.name(...)` (spec 7.6.2).
		if member := c.implicitMemberAccess(env, implicit); member != nil {
			calleeExpr = member
		}
	}
	if member, ok := calleeExpr.(*ast.MemberAccessExpression); ok && member != nil {
		calleeDiags, inferred := c.checkMemberCallTarget(env, member, e)
		delete(c.receiverChecks, member.Object)
		diags = append(diags, calleeDiags...)
		calleeType = inferred
		receiver, _ := c.infer.get(member.Object)
		safeCall = member.Safe && typeCanBeNil(receiver)
		if safeCall {
			if nullable, ok := expectedReturn.(NullableType); ok {
				expectedReturn = nullable.Inner
			}
		}
		if selection, selected := c.methodSelections[member]; selected && len(selection.Overloads) > 1 {
			calleeType = FunctionOverloadType{Overloads: selection.Overloads}
			memberType := calleeType
			if safeCall {
				memberType = safeAccessValueType(memberType)
			}
			c.infer.set(e.Callee, memberType)
		}
		if calleeExpr != e.Callee {
			c.infer.set(e.Callee, calleeType)
		}
	} else if ident, ok := e.Callee.(*ast.Identifier); ok && ident != nil {
		if typ, ok := env.Lookup(ident.Name); ok {
			calleeType = typ
			c.infer.set(e.Callee, typ)
			c.notePackageUse(env, ident)
			diags = append(diags, c.earlyPackageVariable(env, ident)...)
		} else if c.allowDynamicLookups {
			calleeType = UnknownType{}
			c.infer.set(e.Callee, UnknownType{})
		} else {
			diags = append(diags, Diagnostic{
				Message: undefinedIdentifierMessage(env, ident.Name),
				Node:    e.Callee,
			})
		}
	} else {
		calleeDiags, inferred := c.checkTypeNamePosition(env, e.Callee)
		diags = append(diags, calleeDiags...)
		calleeType = inferred
	}

	if overloads, ok := calleeType.(FunctionOverloadType); ok {
		calleeType = arityEligibleCallee(overloads, e)
	}
	if fn, ok := calleeType.(FunctionType); ok {
		expectedReturn = c.outcomeExpectation(expectedReturn, fn)
	} else if _, overloaded := calleeType.(FunctionOverloadType); !overloaded {
		expectedReturn = c.outcomeExpectation(expectedReturn, FunctionType{})
	}

	// Arguments are checked after the callee so a generic call argument can be
	// inferred against its parameter type (§7.1.4).
	for i, arg := range e.Arguments {
		var argDiags []Diagnostic
		var argType Type
		if fn, ok := calleeType.(FunctionType); ok && i < len(fn.Params) && fn.Params[i] != nil && !c.typeUndetermined(fn.Params[i]) {
			c.narrowLocalFromExpected(env, arg, fn.Params[i])
		}
		c.noteOpenLiteralArgument(env, arg)
		c.noteOpenExpression(env, arg)
		expected := c.callArgumentExpectedType(calleeType, e, i, argTypes, arg, expectedReturn)
		if _, open := expected.(TypeParameterType); open {
			// The callee's own parameter, or the caller's of the same name;
			// the instantiated signature decides below.
			expected = nil
		}
		if expected == nil && overloadedFunctionArgument(env, arg) {
			if want, ok := c.argumentExpectedType(calleeType, e, i, argTypes, expectedReturn).(FunctionType); ok {
				expected = want
			}
		}
		if _, overloaded := calleeType.(FunctionOverloadType); overloaded && expected == nil && isLambda(arg) {
			expected = c.argumentExpectedType(calleeType, e, i, argTypes, expectedReturn)
		}
		if expected != nil {
			argDiags, argType = c.checkExpressionWithExpectedType(env, arg, expected)
		} else if want := argumentParameter(calleeType, i); e.PlaceholderCallableArgument(i) && c.literalBoundsPlaceholders(arg, want) {
			argDiags, argType = c.checkExpressionWithExpectedType(env, arg, want)
		} else if e.PlaceholderCallableArgument(i) {
			argDiags, argType = c.checkPlaceholderArgument(env, arg, c.argumentExpectedType(calleeType, e, i, argTypes, expectedReturn))
		} else {
			argDiags, argType = c.checkExpression(env, arg)
			argType = c.upcastArrayLiteral(arg, argType, argumentParameter(calleeType, i))
		}
		diags = append(diags, argDiags...)
		argTypes[i] = argType
	}
	argsForCheck := e.Arguments
	argTypesForCheck := argTypes

	resultType = UnknownType{}
	if overloads, ok := calleeType.(FunctionOverloadType); ok {
		if selected, ok := c.overloadForLambdas(env, e, overloads.Overloads, argsForCheck, argTypesForCheck, expectedReturn); ok {
			calleeType = selected // called like a function without overloads
			c.notePooledReceiver(e, selected.pooled)
		}
	}
	if overloads, ok := calleeType.(FunctionOverloadType); ok {
		overloadDiags, overloadType := c.checkOverloadedFunctionCall(env, e, overloads.Overloads, argsForCheck, argTypesForCheck, expectedReturn)
		diags = append(diags, overloadDiags...)
		resultType = overloadType
		diags = append(diags, c.checkBuiltinCallContext(builtinName, e)...)
		c.infer.set(e, resultType)
		return diags, resultType
	}
	if fnType, ok := calleeType.(FunctionType); ok {
		if ident, isIdentifier := e.Callee.(*ast.Identifier); isIdentifier {
			constraintDiags, constrained, matched := c.inferLocalLambdaInvocation(
				env,
				ident,
				e.Arguments,
				argTypesForCheck,
				expectedReturn,
			)
			diags = append(diags, constraintDiags...)
			if matched {
				if constrainedFunction, ok := constrained.(FunctionType); ok {
					fnType = constrainedFunction
					calleeType = constrainedFunction
					c.infer.set(e.Callee, constrainedFunction)
				}
			}
		}
		if isUnknownFunctionSignature(fnType) {
			diags = append(diags, c.checkCallObligations(env, e, fnType, argTypesForCheck)...)
			resultType = UnknownType{}
			c.infer.set(e, resultType)
			return diags, resultType
		}
		if len(e.TypeArguments) > 0 && len(sourceCallTypeParameters(fnType)) != len(e.TypeArguments) {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: function expects %d type arguments, got %d", len(sourceCallTypeParameters(fnType)), len(e.TypeArguments)),
				Node:    e,
			})
		}
		explicitTypeArgs := e.TypeArguments
		openLambdaResults(argsForCheck, argTypesForCheck)
		instantiated, instDiags := c.instantiateFunctionCall(fnType, e, argTypesForCheck, expectedReturn)
		ownParams := functionTypeParameterNames(fnType)
		lambdaDiags, retyped := c.checkCallableArguments(env, argsForCheck, argTypesForCheck, c.callbackParameters(instantiated), ownParams)
		// A callback typed from its parameter (`{ x => x * 2 }` for `T -> U`)
		// now has a result type: infer the call's remaining type arguments
		// from it (§7.1.4), as long as each round settles another one.
		remaining := mentionedParameterCount(instantiated, ownParams)
		for retyped && remaining > 0 {
			e.TypeArguments = explicitTypeArgs
			instantiated, instDiags = c.instantiateFunctionCall(fnType, e, argTypesForCheck, expectedReturn)
			open := ownParams
			next := mentionedParameterCount(instantiated, ownParams)
			if next == 0 || next >= remaining {
				open, next = nil, 0
			}
			lambdaDiags, _ = c.checkCallableArguments(env, argsForCheck, argTypesForCheck, c.callbackParameters(instantiated), open)
			remaining = next
		}
		if retyped && len(instDiags) > 0 {
			// `args.fold(expr) { tree, arg => App { tree, arg } }`: the lambda got
			// its result type before `expr` fixed B, and has another one now.
			inferred := e.TypeArguments
			e.TypeArguments = explicitTypeArgs
			if again, againDiags := c.instantiateFunctionCall(fnType, e, argTypesForCheck, expectedReturn); len(againDiags) == 0 {
				instantiated, instDiags = again, nil
			} else {
				e.TypeArguments = inferred
			}
		}
		if again, againDiags, ok := c.callbacksForExpectedReturn(env, fnType, e, explicitTypeArgs, instantiated, argTypesForCheck, expectedReturn); ok {
			instantiated, instDiags, lambdaDiags = again, nil, againDiags
		}
		diags = append(diags, instDiags...)
		c.recordCallableSelection(e, instantiated.Definition)
		c.narrowLocalsFromArguments(env, argsForCheck, argTypesForCheck, instantiated.Params)
		if member, ok := e.Callee.(*ast.MemberAccessExpression); ok {
			if c.narrowLocalFromMethodCall(env, member, argsForCheck, argTypesForCheck, expectedReturn) {
				e.TypeArguments = explicitTypeArgs
				return c.checkFunctionCallExpressionWithExpectedReturn(env, e, writtenExpectation)
			}
		}
		diags = append(diags, c.checkCallObligations(env, e, instantiated, argTypesForCheck)...)
		diags = append(diags, lambdaDiags...)
		expectedParams := instantiated.Params
		for i, argument := range argsForCheck {
			if i >= len(expectedParams) {
				break
			}
			if adopted, ok := c.adoptNumericLiteralContext(argument, argTypesForCheck[i], expectedParams[i]); ok {
				argTypesForCheck[i] = adopted
			} else if param, ok := normalizeSpecialType(expectedParams[i]).(TypeParameterType); ok && !ownParams[param.ParameterName] {
				diags = append(diags, c.unboundedLiteralDiagnostics(argument, param)...)
			}
		}
		optionalLast := hasOptionalLastParam(expectedParams)
		openParams := openCallParameters(fnType)
		if len(explicitTypeArgs) > 0 {
			openParams = nil // written arguments leave nothing to infer
		}
		argMatches := c.argumentFitsCall(e, openParams)
		argCount := len(argTypesForCheck)
		paramCount := len(expectedParams)
		minArgs := paramCount
		if optionalLast && paramCount > 0 {
			minArgs = paramCount - 1
		}
		if argCount > paramCount {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: function expects %d arguments, got %d", paramCount, argCount),
				Node:    e,
			})
			c.infer.set(e, instantiated.Return)
			return diags, instantiated.Return
		}
		if argCount < minArgs {
			compareCount := argCount
			for i := 0; i < compareCount; i++ {
				expected := expectedParams[i]
				if !argMatches(argTypesForCheck[i], expected) {
					diags = append(diags, c.argumentMismatch(i, argsForCheck[i], argTypesForCheck[i], expected))
				}
			}
			remaining := expectedParams[argCount:]
			resultType = FunctionType{Params: remaining, Return: instantiated.Return}
			c.infer.set(e, resultType)
			return diags, resultType
		}
		if optionalLast && argCount == paramCount-1 {
			expectedParams = expectedParams[:len(expectedParams)-1]
			paramCount = len(expectedParams)
		}
		compareCount := len(argTypes)
		if paramCount < compareCount {
			compareCount = paramCount
		}
		for i := 0; i < compareCount; i++ {
			expected := expectedParams[i]
			if !argMatches(argTypesForCheck[i], expected) {
				diags = append(diags, c.argumentMismatch(i, argsForCheck[i], argTypesForCheck[i], expected))
			}
		}
		resultType = c.callResultType(instantiated, argTypesForCheck)
	} else if applyReturn, applyDiags, matched := c.resolveApplyCall(calleeType, argTypesForCheck, e); matched {
		diags = append(diags, applyDiags...)
		diags = append(diags, c.checkCallObligations(env, e, FunctionType{}, nil)...)
		resultType = applyReturn
	} else if !isUnknownType(calleeType) {
		note := c.uncallableFieldNote(e.Callee)
		if typeIncludesNil(calleeType) {
			note += "; it may be nil: test it for nil before the call"
		}
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: cannot call non-callable value %s (missing Apply implementation)%s", typeName(calleeType), note),
			Node:    e.Callee,
		})
	}

	diags = append(diags, c.checkBuiltinCallContext(builtinName, e)...)

	c.infer.set(e, resultType)
	return diags, resultType
}

func (c *Checker) checkFunctionCallExpression(env *Environment, e *ast.FunctionCall) ([]Diagnostic, Type) {
	return c.checkFunctionCallExpressionWithExpectedReturn(env, e, UnknownType{})
}

func (c *Checker) resolveApplyCall(calleeType Type, argTypes []Type, call *ast.FunctionCall) (Type, []Diagnostic, bool) {
	var diags []Diagnostic
	fnType, ok, detail := FunctionType{}, false, ""
	if candidates := c.protocolCandidates(calleeType, "Apply", "apply"); len(candidates) != 0 {
		if fnType, ok = c.protocolMethod(calleeType, "Apply", "apply", argTypes); !ok {
			return UnknownType{}, []Diagnostic{{
				Message: fmt.Sprintf("typechecker: no Apply implementation of %s accepts these arguments", typeName(calleeType)),
				Node:    call,
			}}, true
		}
		if fnType.Params == nil {
			return UnknownType{}, nil, true
		}
	} else {
		fnType, ok, detail = c.lookupMethod(calleeType, "apply", true, true)
	}
	if ok {
		params := fnType.Params
		optionalLast := hasOptionalLastParam(params)
		if len(argTypes) > len(params) {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: Apply.apply expects %d arguments, got %d", len(params), len(argTypes)),
				Node:    call,
			})
		}
		if optionalLast && len(argTypes) == len(params)-1 {
			params = params[:len(params)-1]
		}
		compareCount := len(argTypes)
		if len(params) < compareCount {
			compareCount = len(params)
		}
		for i := 0; i < compareCount; i++ {
			expected := params[i]
			actual := argTypes[i]
			if isUnknownType(expected) || isUnknownType(actual) {
				continue
			}
			if !typeAssignable(actual, expected) {
				if msg, ok := literalMismatchMessage(actual, expected); ok {
					diags = append(diags, Diagnostic{
						Message: fmt.Sprintf("typechecker: %s", msg),
						Node:    call.Arguments[i],
					})
				} else {
					diags = append(diags, assignabilityDiagnostic(
						fmt.Sprintf("typechecker: argument %d has type %s, expected %s%s", i+1, typeName(actual), typeName(expected), c.ambiguityNote(actual, expected)),
						call.Arguments[i],
						actual,
						expected,
					))
				}
			}
		}
		if len(argTypes) < len(params) {
			return FunctionType{Params: params[len(argTypes):], Return: fnType.Return}, diags, true
		}
		return fnType.Return, diags, true
	} else if detail != "" {
		diags = append(diags, Diagnostic{
			Message: "typechecker: " + detail,
			Node:    call,
		})
	}
	switch t := calleeType.(type) {
	case TypeParameterType:
		for _, bound := range c.typeParamConstraints(t.ParameterName) {
			if res := c.resolveConstraintInterfaceType(bound); res.err == "" && res.iface.InterfaceName == "Apply" {
				return c.resolveApplyCall(bound, argTypes, call)
			}
		}
	case AppliedType:
		if iface, ok := t.Base.(InterfaceType); ok && iface.InterfaceName == "Apply" {
			ret := Type(UnknownType{})
			if len(t.Arguments) > 1 {
				ret = t.Arguments[1]
			}
			if len(argTypes) == 0 && len(t.Arguments) > 0 {
				if _, nullable := t.Arguments[0].(NullableType); !nullable {
					return FunctionType{Params: []Type{t.Arguments[0]}, Return: ret}, diags, true
				}
			} else if len(argTypes) != 1 {
				diags = append(diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: Apply.apply expects 1 argument, got %d", len(argTypes)),
					Node:    call,
				})
			} else if len(t.Arguments) > 0 && t.Arguments[0] != nil && !isUnknownType(t.Arguments[0]) && !isUnknownType(argTypes[0]) && !typeAssignable(argTypes[0], t.Arguments[0]) {
				diags = append(diags, assignabilityDiagnostic(
					fmt.Sprintf("typechecker: argument 1 has type %s, expected %s%s", typeName(argTypes[0]), typeName(t.Arguments[0]), c.ambiguityNote(argTypes[0], t.Arguments[0])),
					call.Arguments[0],
					argTypes[0],
					t.Arguments[0],
				))
			}
			return ret, diags, true
		}
	case InterfaceType:
		if t.InterfaceName == "Apply" {
			return UnknownType{}, nil, true
		}
	}
	if ok, _ := c.typeImplementsInterface(calleeType, InterfaceType{InterfaceName: "Apply"}, nil); ok {
		return UnknownType{}, nil, true
	}
	return UnknownType{}, nil, false
}

func mergeIteratorElementType(current Type, next Type) Type {
	if next == nil || isUnknownType(next) {
		return current
	}
	if current == nil || isUnknownType(current) {
		return next
	}
	if typeAssignable(next, current) {
		return current
	}
	if typeAssignable(current, next) {
		return next
	}
	return UnknownType{}
}

func mergeMapComponentType(current Type, candidate Type, label string, node ast.Node) (Type, []Diagnostic) {
	if current == nil || isUnknownType(current) {
		return candidate, nil
	}
	if candidate == nil || isUnknownType(candidate) {
		return current, nil
	}
	if typeAssignable(candidate, current) {
		return current, nil
	}
	if typeAssignable(current, candidate) {
		return candidate, nil
	}
	diag := Diagnostic{
		Message: fmt.Sprintf("typechecker: %s expects type %s, got %s", label, typeName(current), typeName(candidate)),
		Node:    node,
	}
	return current, []Diagnostic{diag}
}
