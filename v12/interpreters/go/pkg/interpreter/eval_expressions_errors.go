package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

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
	if isStackOverflow(execErr) {
		return nil, execErr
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
