package interpreter

import (
	"fmt"
	"math"
	"math/big"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) evaluateExpression(node ast.Expression, env *runtime.Environment) (result runtime.Value, err error) {
	var state *evalState
	getState := func() *evalState {
		if state == nil {
			state = i.stateFromEnv(env)
		}
		return state
	}
	defer func() {
		err = i.wrapStandardRuntimeError(err)
		if err != nil {
			err = i.attachRuntimeContext(err, node, getState())
		}
	}()
	if node == nil {
		return runtime.NilValue{}, nil
	}
	var (
		serialSync *SerialExecutor
	)
	if serial, ok := i.executor.(*SerialExecutor); ok {
		var payload *asyncContextPayload
		if env != nil {
			payload = payloadFromState(i.runtimeDataFromEnv(env))
		}
		if payload == nil {
			serialSync = serial
			serialSync.beginSynchronousSection()
		}
	}
	defer func() {
		if serialSync != nil {
			serialSync.endSynchronousSection()
		}
	}()
	if value, ok, err := i.evaluateExpressionLeafFastPath(node, env); ok {
		return value, err
	}
	state = getState()
	if !state.hasPlaceholderFrame() {
		if value, ok, err := i.tryBuildPlaceholderFunctionWithState(node, env, state); err != nil {
			return nil, err
		} else if ok {
			return value, nil
		}
	}
	switch n := node.(type) {
	case *ast.StringLiteral:
		return runtime.StringValue{Val: n.Value}, nil
	case *ast.BooleanLiteral:
		return runtime.BoolValue{Val: n.Value}, nil
	case *ast.CharLiteral:
		if len(n.Value) == 0 {
			return nil, fmt.Errorf("empty char literal")
		}
		return runtime.CharValue{Val: []rune(n.Value)[0]}, nil
	case *ast.NilLiteral:
		return runtime.NilValue{}, nil
	case *ast.IntegerLiteral:
		if value, ok, err := i.genericNumericLiteralValue(n, env); ok {
			return value, err
		}
		if value, ok, err := i.contextualNumericLiteralValue(n); ok {
			return value, err
		}
		suffix := runtime.IntegerI32
		if n.IntegerType != nil {
			suffix = runtime.IntegerType(*n.IntegerType)
		}
		val := bigFromLiteral(n.Value)
		info, err := getIntegerInfo(suffix)
		if err != nil {
			return nil, err
		}
		if err := ensureFitsInteger(info, val); err != nil {
			return nil, err
		}
		return runtime.NewBigIntValue(val, suffix), nil
	case *ast.FloatLiteral:
		if value, ok, err := i.genericNumericLiteralValue(n, env); ok {
			return value, err
		}
		suffix := i.floatLiteralSuffix(n)
		val := n.Value
		if suffix == runtime.FloatF32 {
			val = float64(float32(val))
		}
		return runtime.FloatValue{Val: val, TypeSuffix: suffix}, nil
	case *ast.ArrayLiteral:
		values := make([]runtime.Value, 0, len(n.Elements))
		for _, el := range n.Elements {
			val, err := i.evaluateExpression(el, env)
			if err != nil {
				return nil, err
			}
			values = append(values, val)
		}
		return i.newArrayValue(values, len(values)), nil
	case *ast.TypeCastExpression:
		value, err := i.evaluateExpression(n.Expression, env)
		if err != nil {
			return nil, err
		}
		targetType := i.canonicalizeTypeExpressionCached(n.TargetType, env, i.typeExpressionReferencesAliasCached(n.TargetType))
		result, err := i.castValueToTypeInEnv(targetType, value, env)
		if err != nil && n.Optional {
			return runtime.NilValue{}, nil // `as?` (spec 6.3.5.1)
		}
		return result, err
	case *ast.StringInterpolation:
		var builder strings.Builder
		for _, part := range n.Parts {
			if part == nil {
				return nil, fmt.Errorf("string interpolation contains nil part")
			}
			if lit, ok := part.(*ast.StringLiteral); ok {
				builder.WriteString(lit.Value)
				continue
			}
			val, err := i.evaluateExpression(part, env)
			if err != nil {
				return nil, err
			}
			str, err := i.stringifyValue(val, env)
			if err != nil {
				return nil, err
			}
			builder.WriteString(str)
		}
		return runtime.StringValue{Val: builder.String()}, nil
	case *ast.BreakpointExpression:
		return i.evaluateBreakpointExpression(n, env)
	case *ast.RangeExpression:
		start, err := i.evaluateExpression(n.Start, env)
		if err != nil {
			return nil, err
		}
		endExpr, err := i.evaluateExpression(n.End, env)
		if err != nil {
			return nil, err
		}
		return i.evaluateRangeValues(start, endExpr, n.Inclusive, env)
	case *ast.StructLiteral:
		return i.evaluateStructLiteral(n, env)
	case *ast.MapLiteral:
		return i.evaluateMapLiteral(n, env)
	case *ast.MatchExpression:
		return i.evaluateMatchExpression(n, env)
	case *ast.PropagationExpression:
		return i.evaluatePropagationExpression(n, env)
	case *ast.UnwrapExpression:
		return i.evaluateUnwrapExpression(n, env)
	case *ast.OrElseExpression:
		return i.evaluateOrElseExpression(n, env)
	case *ast.EnsureExpression:
		return i.evaluateEnsureExpression(n, env)
	case *ast.MemberAccessExpression:
		return i.evaluateMemberAccess(n, env)
	case *ast.ImplicitMemberExpression:
		return i.evaluateImplicitMemberExpression(n, env)
	case *ast.IndexExpression:
		return i.evaluateIndexExpression(n, env)
	case *ast.UnaryExpression:
		return i.evaluateUnaryExpression(n, env)
	case *ast.PlaceholderExpression:
		return i.evaluatePlaceholderExpression(n, env)
	case *ast.Identifier:
		val, err := env.Get(n.Name)
		if err != nil {
			return nil, err
		}
		return val, nil
	case *ast.FunctionCall:
		return i.evaluateFunctionCall(n, env)
	case *ast.BinaryExpression:
		return i.evaluateBinaryExpression(n, env)
	case *ast.AssignmentExpression:
		return i.evaluateAssignment(n, env, false)
	case *ast.BlockExpression:
		return i.evaluateBlock(n, env)
	case *ast.LoopExpression:
		return i.evaluateLoopExpression(n, env)
	case *ast.IteratorLiteral:
		return i.evaluateIteratorLiteral(n, env)
	case *ast.IfExpression:
		return i.evaluateIfExpression(n, env)
	case *ast.RescueExpression:
		return i.evaluateRescueExpression(n, env)
	case *ast.SpawnExpression:
		i.ensureConcurrencyBuiltins()
		i.ensureMultiThread()
		if call, ok := n.Expression.(*ast.FunctionCall); ok {
			return i.evaluateSpawnCall(call, env)
		}
		task := i.makeAsyncTask(n.Expression, env)
		future := i.scheduleFutureTask(task, env)
		return future, nil
	case *ast.AwaitExpression:
		return i.evaluateAwaitExpression(n, env)
	case *ast.LambdaExpression:
		return i.evaluateLambdaExpression(n, env)
	default:
		return nil, fmt.Errorf("unsupported expression type: %s", n.NodeType())
	}
}

func (i *Interpreter) evaluateExpressionLeafFastPath(node ast.Expression, env *runtime.Environment) (runtime.Value, bool, error) {
	switch n := node.(type) {
	case *ast.StringLiteral:
		return runtime.StringValue{Val: n.Value}, true, nil
	case *ast.BooleanLiteral:
		return runtime.BoolValue{Val: n.Value}, true, nil
	case *ast.CharLiteral:
		if len(n.Value) == 0 {
			return nil, true, fmt.Errorf("empty char literal")
		}
		return runtime.CharValue{Val: []rune(n.Value)[0]}, true, nil
	case *ast.NilLiteral:
		return runtime.NilValue{}, true, nil
	case *ast.IntegerLiteral:
		if value, ok, err := i.genericNumericLiteralValue(n, env); ok {
			return value, true, err
		}
		if value, ok, err := i.contextualNumericLiteralValue(n); ok {
			return value, true, err
		}
		suffix := runtime.IntegerI32
		if n.IntegerType != nil {
			suffix = runtime.IntegerType(*n.IntegerType)
		}
		val := bigFromLiteral(n.Value)
		info, err := getIntegerInfo(suffix)
		if err != nil {
			return nil, true, err
		}
		if err := ensureFitsInteger(info, val); err != nil {
			return nil, true, err
		}
		return runtime.NewBigIntValue(val, suffix), true, nil
	case *ast.FloatLiteral:
		if value, ok, err := i.genericNumericLiteralValue(n, env); ok {
			return value, true, err
		}
		suffix := i.floatLiteralSuffix(n)
		val := n.Value
		if suffix == runtime.FloatF32 {
			val = float64(float32(val))
		}
		return runtime.FloatValue{Val: val, TypeSuffix: suffix}, true, nil
	case *ast.Identifier:
		val, err := env.Get(n.Name)
		if err != nil {
			return nil, true, undefinedVariable(n.Name)
		}
		return val, true, nil
	case *ast.LambdaExpression:
		val, err := i.evaluateLambdaExpression(n, env)
		return val, true, err
	default:
		return nil, false, nil
	}
}

func (i *Interpreter) evaluateIfExpression(expr *ast.IfExpression, env *runtime.Environment) (runtime.Value, error) {
	cond, err := i.evaluateCondition(expr.IfCondition, env)
	if err != nil {
		return nil, err
	}
	if i.isTruthy(cond) {
		return i.evaluateBlock(expr.IfBody, env)
	}
	for _, clause := range expr.ElseIfClauses {
		clauseCond, err := i.evaluateCondition(clause.Condition, env)
		if err != nil {
			return nil, err
		}
		if i.isTruthy(clauseCond) {
			return i.evaluateBlock(clause.Body, env)
		}
	}
	if expr.ElseBody != nil {
		return i.evaluateBlock(expr.ElseBody, env)
	}
	return runtime.NilValue{}, nil
}

func (i *Interpreter) evaluateMatchExpression(expr *ast.MatchExpression, env *runtime.Environment) (runtime.Value, error) {
	subject, err := i.evaluateExpression(expr.Subject, env)
	if err != nil {
		return nil, err
	}
	plans := i.matchExpressionClausePlans(expr)
	for idx, clause := range expr.Clauses {
		if clause == nil {
			continue
		}
		plan := plans[idx]
		clauseEnv, matched, transientEnv, transientBindings := i.matchPatternForClauseTransient(clause.Pattern, subject, env, plan)
		if !matched {
			i.releaseTransientClauseMatch(transientEnv, transientBindings)
			continue
		}
		if clause.Guard != nil {
			guardVal, err := i.evaluateTruthOperand(clause.Guard, clauseEnv)
			if err != nil {
				i.releaseTransientClauseMatch(transientEnv, transientBindings)
				return nil, err
			}
			if !i.isTruthy(guardVal) {
				i.releaseTransientClauseMatch(transientEnv, transientBindings)
				continue
			}
		}
		result, err := i.evaluateExpression(clause.Body, clauseEnv)
		i.releaseTransientClauseMatch(transientEnv, transientBindings)
		return result, err
	}
	if expr.Optional {
		return runtime.NilValue{}, nil // `match?`
	}
	return nil, i.matchErrorSignal("Non-exhaustive match")
}

func (i *Interpreter) evaluateRescueExpression(expr *ast.RescueExpression, env *runtime.Environment) (runtime.Value, error) {
	result, err := i.evaluateExpression(expr.MonitoredExpression, env)
	if err == nil {
		return result, nil
	}
	rs, ok := err.(raiseSignal)
	if !ok {
		return nil, err
	}
	plans := i.rescueExpressionClausePlans(expr)
	for idx, clause := range expr.Clauses {
		plan := plans[idx]
		clauseEnv, matched, transientEnv, transientBindings := i.matchPatternForClauseTransient(clause.Pattern, rs.value, env, plan)
		if !matched {
			i.releaseTransientClauseMatch(transientEnv, transientBindings)
			continue
		}
		state := i.stateFromEnv(clauseEnv)
		state.pushRaise(rs.value)
		if clause.Guard != nil {
			guardVal, gErr := i.evaluateTruthOperand(clause.Guard, clauseEnv)
			if gErr != nil {
				state.popRaise()
				i.releaseTransientClauseMatch(transientEnv, transientBindings)
				return nil, gErr
			}
			if !i.isTruthy(guardVal) {
				state.popRaise()
				i.releaseTransientClauseMatch(transientEnv, transientBindings)
				continue
			}
		}
		result, bodyErr := i.evaluateExpression(clause.Body, clauseEnv)
		state.popRaise()
		i.releaseTransientClauseMatch(transientEnv, transientBindings)
		if bodyErr != nil {
			return nil, bodyErr
		}
		return result, nil
	}
	return nil, rs
}

func (i *Interpreter) evaluatePropagationExpression(expr *ast.PropagationExpression, env *runtime.Environment) (runtime.Value, error) {
	val, err := i.evaluateExpression(expr.Expression, env)
	if err != nil {
		return nil, err
	}
	if isNilRuntimeValue(val) {
		return nil, returnSignal{value: runtime.NilValue{}, node: expr}
	}
	if errVal, ok := i.propagationErrorValue(val, env); ok {
		state := i.stateFromEnv(env)
		if len(state.returnTypes) > 0 && i.acceptsPropagationError(state.returnTypes[len(state.returnTypes)-1], val, env) {
			return nil, returnSignal{value: val, node: expr}
		}
		return nil, raiseSignal{value: errVal}
	}
	return val, nil
}

// evaluateUnwrapExpression implements postfix `!!` (spec §11.2.3): the value,
// or a raised exception — the original Error unchanged, or UnwrapError for nil.
func (i *Interpreter) evaluateUnwrapExpression(expr *ast.UnwrapExpression, env *runtime.Environment) (runtime.Value, error) {
	val, err := i.evaluateExpression(expr.Expression, env)
	if err != nil {
		return nil, err
	}
	return i.unwrapOrRaise(val, env)
}

// UnwrapFailure returns the exception `val!!` raises, or nil on success. It
// serves compiled code, which has no evaluation environment.
func (i *Interpreter) UnwrapFailure(val runtime.Value) runtime.Value {
	_, err := i.unwrapOrRaise(val, i.global)
	if signal, ok := err.(raiseSignal); ok {
		return signal.value
	}
	return nil
}

func (i *Interpreter) unwrapOrRaise(val runtime.Value, env *runtime.Environment) (runtime.Value, error) {
	if isNilRuntimeValue(val) {
		return nil, raiseSignal{value: i.StandardUnwrapErrorValue()}
	}
	if errVal, ok := i.propagationErrorValue(val, env); ok {
		return nil, raiseSignal{value: errVal}
	}
	return val, nil
}

func (i *Interpreter) evaluateOrElseExpression(expr *ast.OrElseExpression, env *runtime.Environment) (runtime.Value, error) {
	val, err := i.evaluateExpression(expr.Expression, env)
	if err != nil {
		return nil, err
	}
	failureKind := ""
	var failureValue runtime.Value
	if val == nil {
		failureKind = "nil"
	} else if val.Kind() == runtime.KindNil {
		failureKind = "nil"
	} else if errVal, ok := asErrorValue(val); ok {
		failureKind = "error"
		failureValue = errVal
	} else if i.matchesType(cachedSimpleTypeExpression("Error"), val) {
		failureKind = "error"
		failureValue = val
	}
	if failureKind != "" {
		handlerCapacity := blockLocalBindingCapacity(expr.Handler)
		var handlerEnv *runtime.Environment
		if expr.ErrorBinding != nil && failureKind == "error" {
			handlerCapacity++
			handlerEnv = runtime.NewEnvironmentWithSingleBinding(env, handlerCapacity, expr.ErrorBinding.Name, failureValue)
		} else {
			handlerEnv = runtime.NewEnvironmentWithValueCapacity(env, handlerCapacity)
		}
		result, handlerErr := i.evaluateBlock(expr.Handler, handlerEnv)
		if handlerErr != nil {
			return nil, handlerErr
		}
		if result == nil {
			return runtime.NilValue{}, nil
		}
		return result, nil
	}
	return val, nil
}

func (i *Interpreter) evaluateEnsureExpression(expr *ast.EnsureExpression, env *runtime.Environment) (runtime.Value, error) {
	var (
		tryResult runtime.Value = runtime.NilValue{}
		execErr   error
	)
	val, err := i.evaluateExpression(expr.TryExpression, env)
	if err == nil {
		if val != nil {
			tryResult = val
		}
	} else {
		execErr = err
	}
	if expr.EnsureBlock != nil {
		if _, ensureErr := i.evaluateBlock(expr.EnsureBlock, env); ensureErr != nil {
			return nil, ensureErr
		}
	}
	if execErr != nil {
		return nil, execErr
	}
	if tryResult == nil {
		return runtime.NilValue{}, nil
	}
	return tryResult, nil
}

func (i *Interpreter) evaluateBreakpointExpression(expr *ast.BreakpointExpression, env *runtime.Environment) (runtime.Value, error) {
	if expr.Label == nil {
		return nil, fmt.Errorf("Breakpoint expression requires label")
	}
	label := expr.Label.Name
	state := i.stateFromEnv(env)
	state.pushBreakpoint(label)
	defer state.popBreakpoint()
	for {
		val, err := i.evaluateBlock(expr.Body, env)
		if err != nil {
			switch sig := err.(type) {
			case breakSignal:
				if sig.label == label {
					return sig.value, nil
				}
				return nil, sig
			case continueSignal:
				if sig.label == label {
					continue
				}
				return nil, sig
			default:
				return nil, err
			}
		}
		if val == nil {
			return runtime.NilValue{}, nil
		}
		return val, nil
	}
}

func (i *Interpreter) evaluateUnaryExpression(expr *ast.UnaryExpression, env *runtime.Environment) (runtime.Value, error) {
	if value, ok := i.signedMinimumLiteral(expr); ok {
		return value, nil
	}
	operand, err := i.evaluateExpression(expr.Operand, env)
	if err != nil {
		return nil, err
	}
	if expr.Operator == "!" {
		operand, err = i.valueForTruth(operand, env)
		if err != nil {
			return nil, err
		}
	}
	return i.applyUnaryOperator(string(expr.Operator), operand)
}

func (i *Interpreter) applyUnaryOperator(operator string, operand runtime.Value) (runtime.Value, error) {
	rawOperand := unwrapInterfaceValue(operand)
	rawOperand = bytecodeMaterializeRawValue(rawOperand)
	switch operator {
	case "-":
		switch v := rawOperand.(type) {
		case runtime.IntegerValue:
			if result, ok, err := fastNegateSmallIntegerValue(v); ok {
				return result, err
			}
			neg := new(big.Int).Neg(v.BigInt())
			info, err := getIntegerInfo(v.TypeSuffix)
			if err != nil {
				return nil, err
			}
			if err := ensureFitsInteger(info, neg); err != nil {
				return nil, err
			}
			return runtime.NewBigIntValue(neg, v.TypeSuffix), nil
		case *runtime.IntegerValue:
			if v == nil {
				return nil, fmt.Errorf("unary '-' not supported for %T", operand)
			}
			if result, ok, err := fastNegateSmallIntegerValue(*v); ok {
				return result, err
			}
			neg := new(big.Int).Neg(v.BigInt())
			info, err := getIntegerInfo(v.TypeSuffix)
			if err != nil {
				return nil, err
			}
			if err := ensureFitsInteger(info, neg); err != nil {
				return nil, err
			}
			return runtime.NewBigIntValue(neg, v.TypeSuffix), nil
		case runtime.FloatValue:
			return runtime.FloatValue{Val: -v.Val, TypeSuffix: v.TypeSuffix}, nil
		case *runtime.FloatValue:
			if v == nil {
				return nil, fmt.Errorf("unary '-' not supported for %T", operand)
			}
			return runtime.FloatValue{Val: -v.Val, TypeSuffix: v.TypeSuffix}, nil
		default:
			if result, ok, err := i.applyUnaryInterface(operator, operand); ok {
				return result, err
			}
			return nil, fmt.Errorf("unary '-' not supported for %T", operand)
		}
	case "!":
		return runtime.BoolValue{Val: !i.isTruthy(operand)}, nil
	case "~", ".~":
		switch v := rawOperand.(type) {
		case runtime.IntegerValue:
			if strings.HasPrefix(string(v.TypeSuffix), "u") {
				width := integerBitWidth(v.TypeSuffix)
				if width <= 0 {
					return nil, fmt.Errorf("unsupported integer width for bitwise not")
				}
				mask := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(width)), big.NewInt(1))
				val := new(big.Int).Set(v.BigInt())
				if val.Sign() < 0 {
					return nil, fmt.Errorf("bitwise not on unsigned requires non-negative operand")
				}
				result := new(big.Int).Xor(mask, val)
				return runtime.NewBigIntValue(result, v.TypeSuffix), nil
			}
			neg := new(big.Int).Neg(new(big.Int).Add(v.BigInt(), big.NewInt(1)))
			return runtime.NewBigIntValue(neg, v.TypeSuffix), nil
		default:
			if result, ok, err := i.applyUnaryInterface(operator, operand); ok {
				return result, err
			}
			return nil, fmt.Errorf("unary '%s' not supported for %T", operator, operand)
		}
	default:
		return nil, fmt.Errorf("unsupported unary operator %s", operator)
	}
}

func fastNegateSmallIntegerValue(value runtime.IntegerValue) (runtime.Value, bool, error) {
	valueRef := &value
	if !valueRef.IsSmallRef() {
		return nil, false, nil
	}
	raw := valueRef.Int64FastRef()
	if raw == math.MinInt64 {
		return nil, false, nil
	}
	neg := -raw
	if err := ensureFitsInt64Type(value.TypeSuffix, neg); err != nil {
		return nil, true, err
	}
	return boxedOrSmallIntegerValue(value.TypeSuffix, neg), true, nil
}

// ApplyUnaryOperator exposes unary operator dispatch for compiled/runtime interop.
func (i *Interpreter) ApplyUnaryOperator(operator string, operand runtime.Value) (runtime.Value, error) {
	return i.applyUnaryOperator(operator, operand)
}

func (i *Interpreter) evaluateRangeValues(start runtime.Value, end runtime.Value, inclusive bool, env *runtime.Environment) (runtime.Value, error) {
	if result, err := i.tryInvokeRangeImplementation(start, end, inclusive, env); err != nil {
		return nil, err
	} else if result != nil {
		return result, nil
	}
	if !isIntegerValue(start) || !isIntegerValue(end) {
		return nil, fmt.Errorf("Range boundaries must be numeric")
	}
	startVal, err := rangeEndpoint(start)
	if err != nil {
		return nil, err
	}
	endVal, err := rangeEndpoint(end)
	if err != nil {
		return nil, err
	}
	step := 1
	if startVal > endVal {
		step = -1
	}
	elements := make([]runtime.Value, 0)
	for current := startVal; ; current += step {
		if step > 0 {
			if inclusive {
				if current > endVal {
					break
				}
			} else if current >= endVal {
				break
			}
		} else {
			if inclusive {
				if current < endVal {
					break
				}
			} else if current <= endVal {
				break
			}
		}
		elements = append(elements, runtime.NewSmallInt(int64(current), runtime.IntegerI32))
	}
	return &runtime.ArrayValue{Elements: elements}, nil
}

func (i *Interpreter) evaluateBinaryExpression(expr *ast.BinaryExpression, env *runtime.Environment) (runtime.Value, error) {
	leftVal, err := i.evaluateExpression(expr.Left, env)
	if err != nil {
		return nil, err
	}
	if expr.Operator == "|>" || expr.Operator == "|>>" {
		return i.evaluatePipeExpression(leftVal, expr.Right, env)
	}
	if expr.Operator == "&&" || expr.Operator == "||" {
		leftVal, err = i.valueForTruth(leftVal, env)
		if err != nil {
			return nil, err
		}
	}
	switch expr.Operator {
	case "&&":
		if !i.isTruthy(leftVal) {
			return leftVal, nil
		}
		return i.evaluateTruthOperand(expr.Right, env)
	case "||":
		if i.isTruthy(leftVal) {
			return leftVal, nil
		}
		return i.evaluateTruthOperand(expr.Right, env)
	default:
		rightVal, err := i.evaluateExpression(expr.Right, env)
		if err != nil {
			return nil, err
		}
		if expr.Operator == "+" {
			rawLeft := unwrapInterfaceValue(leftVal)
			rawRight := unwrapInterfaceValue(rightVal)
			if ls, ok := rawLeft.(runtime.StringValue); ok {
				if rs, ok := rawRight.(runtime.StringValue); ok {
					return runtime.StringValue{Val: ls.Val + rs.Val}, nil
				}
			}
		}
		return applyBinaryOperator(i, expr.Operator, leftVal, rightVal)
	}
}

func (p *placeholderAnalyzer) visitExpression(expr ast.Expression, root bool) error {
	if expr == nil {
		return nil
	}
	switch e := expr.(type) {
	case *ast.PlaceholderExpression:
		p.hasPlaceholder = true
		idx := 1
		if e.Index != nil {
			idx = *e.Index
		}
		if idx <= 0 {
			return fmt.Errorf("Placeholder index must be positive, found @%d", idx)
		}
		if idx > p.highestExplicit {
			p.highestExplicit = idx
		}
	case *ast.BinaryExpression:
		if e.Operator == "|>" || e.Operator == "|>>" {
			return nil
		}
		if err := p.visitExpression(e.Left, false); err != nil {
			return err
		}
		return p.visitExpression(e.Right, false)
	case *ast.UnaryExpression:
		return p.visitExpression(e.Operand, false)
	case *ast.FunctionCall:
		if !root {
			return nil
		}
		if err := p.visitExpression(e.Callee, false); err != nil {
			return err
		}
		for _, arg := range e.Arguments {
			if err := p.visitExpression(arg, false); err != nil {
				return err
			}
		}
		return nil
	case *ast.MemberAccessExpression:
		if err := p.visitExpression(e.Object, false); err != nil {
			return err
		}
		if memberExpr, ok := e.Member.(ast.Expression); ok {
			return p.visitExpression(memberExpr, false)
		}
		return nil
	case *ast.ImplicitMemberExpression:
		return nil
	case *ast.IndexExpression:
		if err := p.visitExpression(e.Object, false); err != nil {
			return err
		}
		return p.visitExpression(e.Index, false)
	case *ast.BlockExpression:
		for _, stmt := range e.Body {
			if err := p.visitStatement(stmt); err != nil {
				return err
			}
		}
		return nil
	case *ast.AssignmentExpression:
		if err := p.visitExpression(e.Right, false); err != nil {
			return err
		}
		if targetExpr, ok := e.Left.(ast.Expression); ok {
			return p.visitExpression(targetExpr, false)
		}
		return nil
	case *ast.StringInterpolation:
		for _, part := range e.Parts {
			if err := p.visitExpression(part, false); err != nil {
				return err
			}
		}
		return nil
	case *ast.StructLiteral:
		for _, field := range e.Fields {
			if field != nil {
				if err := p.visitExpression(field.Value, false); err != nil {
					return err
				}
			}
		}
		for _, src := range e.FunctionalUpdateSources {
			if err := p.visitExpression(src, false); err != nil {
				return err
			}
		}
		return nil
	case *ast.ArrayLiteral:
		for _, el := range e.Elements {
			if err := p.visitExpression(el, false); err != nil {
				return err
			}
		}
		return nil
	case *ast.RangeExpression:
		if err := p.visitExpression(e.Start, false); err != nil {
			return err
		}
		return p.visitExpression(e.End, false)
	case *ast.MatchExpression:
		if err := p.visitExpression(e.Subject, false); err != nil {
			return err
		}
		for _, clause := range e.Clauses {
			if clause == nil {
				continue
			}
			if clause.Guard != nil {
				if err := p.visitExpression(clause.Guard, false); err != nil {
					return err
				}
			}
			if err := p.visitExpression(clause.Body, false); err != nil {
				return err
			}
		}
		return nil
	case *ast.OrElseExpression:
		if err := p.visitExpression(e.Expression, false); err != nil {
			return err
		}
		return p.visitExpression(e.Handler, false)
	case *ast.RescueExpression:
		if err := p.visitExpression(e.MonitoredExpression, false); err != nil {
			return err
		}
		for _, clause := range e.Clauses {
			if clause == nil {
				continue
			}
			if clause.Guard != nil {
				if err := p.visitExpression(clause.Guard, false); err != nil {
					return err
				}
			}
			if err := p.visitExpression(clause.Body, false); err != nil {
				return err
			}
		}
		return nil
	case *ast.EnsureExpression:
		if err := p.visitExpression(e.TryExpression, false); err != nil {
			return err
		}
		return p.visitExpression(e.EnsureBlock, false)
	case *ast.IfExpression:
		if err := p.visitExpression(e.IfCondition, false); err != nil {
			return err
		}
		if err := p.visitExpression(e.IfBody, false); err != nil {
			return err
		}
		for _, clause := range e.ElseIfClauses {
			if clause == nil {
				continue
			}
			if err := p.visitExpression(clause.Condition, false); err != nil {
				return err
			}
			if err := p.visitExpression(clause.Body, false); err != nil {
				return err
			}
		}
		if e.ElseBody != nil {
			if err := p.visitExpression(e.ElseBody, false); err != nil {
				return err
			}
		}
		return nil
	case *ast.IteratorLiteral:
		return nil
	case *ast.LambdaExpression:
		return nil
	case *ast.SpawnExpression, *ast.AwaitExpression:
		return nil
	case *ast.Identifier,
		*ast.IntegerLiteral,
		*ast.FloatLiteral,
		*ast.BooleanLiteral,
		*ast.StringLiteral,
		*ast.CharLiteral,
		*ast.NilLiteral:
		return nil
	default:
		return nil
	}
	return nil
}

func (p *placeholderAnalyzer) visitStatement(stmt ast.Statement) error {
	if stmt == nil {
		return nil
	}
	if expr, ok := stmt.(ast.Expression); ok {
		return p.visitExpression(expr, false)
	}
	switch s := stmt.(type) {
	case *ast.ReturnStatement:
		if s.Argument != nil {
			return p.visitExpression(s.Argument, false)
		}
	case *ast.RaiseStatement:
		if s.Expression != nil {
			return p.visitExpression(s.Expression, false)
		}
	case *ast.ForLoop:
		if err := p.visitExpression(s.Iterable, false); err != nil {
			return err
		}
		return p.visitExpression(s.Body, false)
	case *ast.WhileLoop:
		if err := p.visitExpression(s.Condition, false); err != nil {
			return err
		}
		return p.visitExpression(s.Body, false)
	case *ast.BreakStatement:
		if s.Value != nil {
			return p.visitExpression(s.Value, false)
		}
	case *ast.ContinueStatement:
		return nil
	case *ast.YieldStatement:
		if s.Expression != nil {
			return p.visitExpression(s.Expression, false)
		}
	case *ast.PreludeStatement, *ast.ExternFunctionBody, *ast.ImportStatement, *ast.DynImportStatement, *ast.PackageStatement:
		return nil
	default:
		return nil
	}
	return nil
}

func (p *placeholderClosure) invoke(args []runtime.Value) (runtime.Value, error) {
	if len(args) != p.plan.paramCount {
		return nil, fmt.Errorf("Placeholder lambda expects %d arguments, got %d", p.plan.paramCount, len(args))
	}
	callEnv := runtime.NewEnvironment(p.env)
	state := p.interpreter.stateFromEnv(callEnv)
	state.pushPlaceholderFrame(p.plan.paramCount, args)
	defer state.popPlaceholderFrame()
	var result runtime.Value
	var err error
	if p.bytecode != nil {
		vm := p.interpreter.acquireBytecodeVM(callEnv)
		defer p.interpreter.releaseBytecodeVM(vm)
		result, err = vm.run(p.bytecode)
	} else {
		result, err = p.interpreter.evaluateExpression(p.expression, callEnv)
	}
	if err != nil {
		return nil, err
	}
	if result == nil {
		return runtime.NilValue{}, nil
	}
	return result, nil
}
