package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) prepareSpawnInvocation(target *preparedSpawnTarget, args []runtime.Value, env *runtime.Environment) (*preparedSpawnInvocation, error) {
	if target.using == nil {
		return i.normalizeSpawnInvocation(target.callee, args, env, target.call)
	}
	callee, receiver, hasReceiver := usingCallReceiver(target.callee, nil, false)
	if hasReceiver {
		args = prependReceiverCallArgs(receiver, args, false)
	}
	fn := usingFunctionDeclaration(callee, target.using)
	return i.prepareUsingSpawn(fn, args, env, target.call, nil)
}

func (i *Interpreter) prepareUsingSpawn(callee runtime.Value, args []runtime.Value, env *runtime.Environment, call *ast.FunctionCall, selections typeParameterImplementations) (*preparedSpawnInvocation, error) {
	fn, ok := callee.(*runtime.FunctionValue)
	if !ok || fn == nil {
		return nil, fmt.Errorf("using requires a checked generic function call")
	}
	if selections == nil {
		decl, ok := fn.Declaration.(*ast.FunctionDefinition)
		if !ok {
			return nil, fmt.Errorf("using requires a checked generic function call")
		}
		var err error
		call, selections, err = i.prepareUsingCall(fn, decl, call, spawnInferenceArguments(args), env)
		if err != nil {
			return nil, err
		}
	}
	prepared := &preparedSpawnInvocation{callee: fn, arguments: args, call: call, implementations: selections}
	if len(args) < minArgsForFunctionValue(fn) {
		args = append([]runtime.Value(nil), args...)
		for index, arg := range args {
			value, err := materializeSpawnInteger(arg, nil)
			if err != nil {
				return nil, err
			}
			args[index] = value
		}
		prepared.arguments = nil
		prepared.value = makeUsingPartial(fn, args, call, selections)
		return prepared, nil
	}
	if err := i.prepareSpawnParameterTypes(prepared, fn, env); err != nil {
		return nil, err
	}
	return prepared, nil
}
