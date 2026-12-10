package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// An accepted handle type must never wait. Type assertions elsewhere remain
// nonblocking; only an expected value context requests this conversion.
func (i *Interpreter) futureValueForExpectedType(expected ast.TypeExpression, value runtime.Value, env *runtime.Environment) (runtime.Value, error) {
	future, ok := unwrapInterfaceValue(value).(*runtime.FutureValue)
	if !ok || future == nil || expected == nil {
		return value, nil
	}
	expected = i.canonicalizeTypeExpressionCached(expected, env, i.typeExpressionReferencesAliasCached(expected))
	if i.matchesType(expected, value) {
		return value, nil
	}
	return i.observeFuture(future, env)
}

func (i *Interpreter) observeFuture(future *runtime.FutureValue, env *runtime.Environment) (runtime.Value, error) {
	result, err := i.futureValueWithPayloadErr(future, payloadFromState(i.stateFromEnv(env)))
	if err != nil {
		return nil, err
	}
	_, failure, status := future.Snapshot()
	if status == runtime.FutureResolved {
		return result, nil
	}
	if errValue, ok := asErrorValue(failure); ok && errValue.Payload != nil {
		if original := errValue.Payload["original_raise"]; original != nil {
			return nil, raiseSignal{value: original}
		}
	}
	return nil, raiseSignal{value: result}
}

// Boolean contexts require the task's value, including when the task returns
// another task. Handle inspection and binding inference remain nonblocking.
func (i *Interpreter) valueForTruth(value runtime.Value, env *runtime.Environment) (runtime.Value, error) {
	for {
		future, ok := unwrapInterfaceValue(value).(*runtime.FutureValue)
		if !ok || future == nil {
			return value, nil
		}
		var err error
		value, err = i.observeFuture(future, env)
		if err != nil {
			return nil, err
		}
	}
}

func (i *Interpreter) evaluateTruthOperand(expr ast.Expression, env *runtime.Environment) (runtime.Value, error) {
	value, err := i.evaluateExpression(expr, env)
	if err != nil {
		return nil, err
	}
	return i.valueForTruth(value, env)
}

func (i *Interpreter) evaluateCondition(expr ast.Expression, env *runtime.Environment) (runtime.Value, error) {
	if assignment, ok := expr.(*ast.AssignmentExpression); ok {
		value, err := i.evaluateAssignment(assignment, env, true)
		if err != nil {
			return nil, i.attachRuntimeContext(err, assignment, i.stateFromEnv(env))
		}
		return i.valueForTruth(value, env)
	}
	return i.evaluateTruthOperand(expr, env)
}
