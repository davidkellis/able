package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) evaluateSpawnCall(call *ast.FunctionCall, env *runtime.Environment) (runtime.Value, error) {
	if value, placeholder, err := i.tryBuildPlaceholderFunction(call, env); placeholder || err != nil {
		if err != nil {
			return nil, err
		}
		return i.runPreparedSpawn(&preparedSpawnTarget{immediate: value}, env), nil
	}
	operand := call.Callee
	if member, ok := operand.(*ast.MemberAccessExpression); ok {
		operand = member.Object
	}
	value, err := i.evaluateExpression(operand, env)
	if err != nil {
		return nil, err
	}
	target, err := i.prepareSpawnTarget(call, value, env)
	if err != nil {
		return nil, err
	}
	if target.immediate != nil {
		return i.runPreparedSpawn(target, env), nil
	}
	args := make([]runtime.Value, len(call.Arguments))
	for index, expression := range call.Arguments {
		value, err := i.evaluateSpawnArgument(expression, env)
		if err != nil {
			return nil, err
		}
		args[index] = capturedSpawnValue(value)
	}
	target.invocation, err = i.normalizeSpawnInvocation(target.callee, args, env, target.call)
	if err != nil {
		return nil, err
	}
	if err := i.finishSpawnPreparation(target.invocation, env); err != nil {
		return nil, err
	}
	return i.runPreparedSpawn(target, env), nil
}
