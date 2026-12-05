package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func makePartialFunctionValue(target runtime.Value, bound []runtime.Value, call *ast.FunctionCall) *runtime.PartialFunctionValue {
	argsCopy := make([]runtime.Value, len(bound))
	copy(argsCopy, bound)
	return &runtime.PartialFunctionValue{
		Target:    target,
		BoundArgs: argsCopy,
		Call:      call,
	}
}

func mergePartialCallArgs(bound []runtime.Value, args []runtime.Value) []runtime.Value {
	if len(bound) == 0 {
		return args
	}
	if len(args) == 0 {
		return bound
	}
	total := len(bound) + len(args)
	merged := make([]runtime.Value, total)
	copy(merged, bound)
	copy(merged[len(bound):], args)
	return merged
}

func (i *Interpreter) callCallableValue(callee runtime.Value, args []runtime.Value, env *runtime.Environment, call *ast.FunctionCall) (runtime.Value, error) {
	return i.callCallableValueWithMutability(callee, args, env, call, false)
}

func (i *Interpreter) callCallableValueMutable(callee runtime.Value, args []runtime.Value, env *runtime.Environment, call *ast.FunctionCall) (runtime.Value, error) {
	return i.callCallableValueWithMutability(callee, args, env, call, true)
}

func (i *Interpreter) callCallableValueWithMutability(callee runtime.Value, args []runtime.Value, env *runtime.Environment, call *ast.FunctionCall, argsMutable bool) (runtime.Value, error) {
	return i.callCallableValueWithOptionalInjectedReceiver(callee, args, env, call, argsMutable, nil, false)
}

func (i *Interpreter) callCallableValueWithInjectedReceiver(callee runtime.Value, receiver runtime.Value, args []runtime.Value, env *runtime.Environment, call *ast.FunctionCall, argsMutable bool) (runtime.Value, error) {
	return i.callCallableValueWithOptionalInjectedReceiver(callee, args, env, call, argsMutable, receiver, true)
}

func (i *Interpreter) callCallableValueWithOptionalInjectedReceiver(callee runtime.Value, args []runtime.Value, env *runtime.Environment, call *ast.FunctionCall, argsMutable bool, injectedReceiver runtime.Value, hasInjectedReceiver bool) (runtime.Value, error) {
	if callee == nil {
		return nil, fmt.Errorf("call target missing function value")
	}
	if call != nil && len(call.Using) != 0 {
		if hasInjectedReceiver {
			return nil, fmt.Errorf("using on a member call is not implemented")
		}
		fn := i.selectUsingFunction(callee, call)
		if fn == nil || fn.MethodSet != nil {
			return nil, fmt.Errorf("using requires a checked generic function call")
		}
		if def, ok := fn.Declaration.(*ast.FunctionDefinition); ok && len(args) < minArgsForFunctionValue(fn) {
			invocation, selected, err := i.prepareUsingCall(def, call, args, env, fn.Closure)
			if err != nil {
				return nil, err
			}
			partial := makePartialFunctionValue(fn, args, invocation)
			partial.Using = selected
			return partial, nil
		}
		state := i.stateFromEnv(env)
		state.pushCallFrame(call)
		defer state.popCallFrame()
		return i.invokeFunction(fn, args, env, call, argsMutable)
	}
	switch fn := callee.(type) {
	case runtime.BoundMethodValue:
		if dynamicMethodReferenceValue(fn.Method) {
			return i.callCallableValueWithOptionalInjectedReceiver(fn.Method, args, env, call, argsMutable, fn.Receiver, true)
		}
	case *runtime.BoundMethodValue:
		if fn != nil && dynamicMethodReferenceValue(fn.Method) {
			return i.callCallableValueWithOptionalInjectedReceiver(fn.Method, args, env, call, argsMutable, fn.Receiver, true)
		}
	case runtime.PartialFunctionValue:
		merged := mergePartialCallArgs(fn.BoundArgs, args)
		if fn.Using != nil {
			return i.callUsingPartial(fn, merged, env, call)
		}
		return i.callCallableValueWithOptionalInjectedReceiver(fn.Target, merged, env, call, false, injectedReceiver, hasInjectedReceiver)
	case *runtime.PartialFunctionValue:
		if fn == nil {
			return nil, fmt.Errorf("partial function is nil")
		}
		merged := mergePartialCallArgs(fn.BoundArgs, args)
		if fn.Using != nil {
			return i.callUsingPartial(*fn, merged, env, call)
		}
		return i.callCallableValueWithOptionalInjectedReceiver(fn.Target, merged, env, call, false, injectedReceiver, hasInjectedReceiver)
	}
	if call != nil {
		state := i.stateFromEnv(env)
		state.pushCallFrame(call)
		defer state.popCallFrame()
	}
	var native runtime.NativeFunctionValue
	hasNative := false
	var directFunction *runtime.FunctionValue
	var overloads []*runtime.FunctionValue
	partialTarget := callee

	switch fn := callee.(type) {
	case *runtime.FunctionValue:
		if fn == nil {
			return nil, fmt.Errorf("function is nil")
		}
		directFunction = fn
	case *runtime.FunctionOverloadValue:
		if fn == nil {
			return nil, fmt.Errorf("function overload is nil")
		}
		overloads = functionOverloadsView(fn)
	case runtime.NativeFunctionValue:
		native = fn
		hasNative = true
	case *runtime.NativeFunctionValue:
		if fn == nil {
			return nil, fmt.Errorf("native function is nil")
		}
		native = *fn
		hasNative = true
	case runtime.NativeBoundMethodValue:
		native = fn.Method
		hasNative = true
		injectedReceiver = fn.Receiver
		hasInjectedReceiver = true
		partialTarget = fn.Method
	case *runtime.NativeBoundMethodValue:
		if fn == nil {
			return nil, fmt.Errorf("native bound method is nil")
		}
		native = fn.Method
		hasNative = true
		injectedReceiver = fn.Receiver
		hasInjectedReceiver = true
		partialTarget = fn.Method
	case runtime.DynRefValue:
		resolved, err := i.resolveDynRef(fn)
		if err != nil {
			return nil, err
		}
		return i.callCallableValueWithOptionalInjectedReceiver(resolved, args, env, call, argsMutable, injectedReceiver, hasInjectedReceiver)
	case *runtime.DynRefValue:
		if fn == nil {
			return nil, fmt.Errorf("dyn ref is nil")
		}
		resolved, err := i.resolveDynRef(*fn)
		if err != nil {
			return nil, err
		}
		return i.callCallableValueWithOptionalInjectedReceiver(resolved, args, env, call, argsMutable, injectedReceiver, hasInjectedReceiver)
	case runtime.BoundMethodValue:
		injectedReceiver = fn.Receiver
		hasInjectedReceiver = true
		if nfv, ok := fn.Method.(*runtime.NativeFunctionValue); ok && nfv != nil {
			native = *nfv
			hasNative = true
			partialTarget = fn.Method
		} else if nfv, ok := fn.Method.(runtime.NativeFunctionValue); ok {
			native = nfv
			hasNative = true
			partialTarget = fn.Method
		} else if methodFn, ok := fn.Method.(*runtime.FunctionValue); ok && methodFn != nil {
			directFunction = methodFn
			partialTarget = fn.Method
		} else {
			overloads = functionOverloadsView(fn.Method)
			partialTarget = fn.Method
		}
	case *runtime.BoundMethodValue:
		if fn == nil {
			return nil, fmt.Errorf("bound method is nil")
		}
		injectedReceiver = fn.Receiver
		hasInjectedReceiver = true
		if nfv, ok := fn.Method.(*runtime.NativeFunctionValue); ok && nfv != nil {
			native = *nfv
			hasNative = true
			partialTarget = fn.Method
		} else if nfv, ok := fn.Method.(runtime.NativeFunctionValue); ok {
			native = nfv
			hasNative = true
			partialTarget = fn.Method
		} else if methodFn, ok := fn.Method.(*runtime.FunctionValue); ok && methodFn != nil {
			directFunction = methodFn
			partialTarget = fn.Method
		} else {
			overloads = functionOverloadsView(fn.Method)
			partialTarget = fn.Method
		}
	default:
		overloads = functionOverloadsView(callee)
	}

	evalArgs := args
	if hasInjectedReceiver {
		evalArgs = prependReceiverCallArgs(injectedReceiver, args, argsMutable)
		argsMutable = true
	}

	if hasNative {
		if native.Arity >= 0 {
			provided := len(args)
			if provided > native.Arity {
				name := native.Name
				if name == "" {
					name = "(native)"
				}
				return nil, fmt.Errorf("Arity mismatch calling %s: expected %d, got %d", name, native.Arity, provided)
			}
			if provided < native.Arity {
				return makePartialFunctionValue(partialTarget, evalArgs, call), nil
			}
		}
		var callState any
		if !native.SkipContext && env != nil {
			callState = i.runtimeDataFromEnv(env)
		}
		return i.invokeNativeFunctionValue(native, env, callState, evalArgs)
	}
	if directFunction != nil {
		return i.callResolvedFunctionValue(directFunction, partialTarget, evalArgs, env, call, argsMutable)
	}

	if len(overloads) == 0 {
		if applyMethod, err := i.findApplyMethod(callee); err == nil && applyMethod != nil {
			bound := i.bindApplyMethod(callee, applyMethod)
			return i.callCallableValueWithOptionalInjectedReceiver(bound, args, env, call, false, nil, false)
		} else if err != nil {
			return nil, err
		}
		return nil, raiseSignal{value: runtime.ErrorValue{Message: fmt.Sprintf("calling non-function value of kind %s (%T)", callee.Kind(), callee)}}
	}

	if len(overloads) == 1 {
		only := overloads[0]
		minRequired := minArgsForFunctionValue(only)
		if len(evalArgs) < minRequired {
			return makePartialFunctionValue(partialTarget, evalArgs, call), nil
		}
		if i.matchesSingleRuntimeOverload(only, evalArgs) {
			return i.invokeFunction(only, evalArgs, env, call, argsMutable)
		}
		if mismatchErr := i.reportOverloadMismatch(only, evalArgs, call); mismatchErr != nil {
			return nil, mismatchErr
		}
		return nil, fmt.Errorf("No overloads of %s match provided arguments", overloadName(call))
	}

	if len(overloads) > 1 {
		minRequired := minArgsForOverloads(overloads)
		if len(evalArgs) < minRequired {
			return makePartialFunctionValue(partialTarget, evalArgs, call), nil
		}
	}

	selected, err := i.selectRuntimeOverload(overloads, evalArgs, call)
	if err != nil {
		return nil, err
	}
	if selected == nil {
		return nil, fmt.Errorf("No overloads of %s match provided arguments", overloadName(call))
	}
	return i.invokeFunction(selected, evalArgs, env, call, argsMutable)
}

func (i *Interpreter) evaluatePipeExpression(subject runtime.Value, rhs ast.Expression, env *runtime.Environment) (runtime.Value, error) {
	if placeholderCallable, ok, err := i.tryBuildPlaceholderFunction(rhs, env); err != nil {
		return nil, err
	} else if ok {
		result, callErr := i.callCallableValue(placeholderCallable, []runtime.Value{subject}, env, nil)
		if callErr != nil {
			return nil, fmt.Errorf("pipe RHS must be callable: %w", callErr)
		}
		if result == nil {
			return runtime.NilValue{}, nil
		}
		return result, nil
	}

	if call, isCall := rhs.(*ast.FunctionCall); isCall {
		calleeVal, err := i.evaluateExpression(call.Callee, env)
		if err != nil {
			return nil, err
		}
		argValues := make([]runtime.Value, 0, len(call.Arguments))
		for _, arg := range call.Arguments {
			val, evalErr := i.evaluateExpression(arg, env)
			if evalErr != nil {
				return nil, evalErr
			}
			argValues = append(argValues, val)
		}
		callArgs := append([]runtime.Value{subject}, argValues...)
		result, callErr := i.callCallableValue(calleeVal, callArgs, env, call)
		if callErr != nil {
			return nil, fmt.Errorf("pipe RHS must be callable: %w", callErr)
		}
		if result == nil {
			return runtime.NilValue{}, nil
		}
		return result, nil
	}

	rhsVal, err := i.evaluateExpression(rhs, env)
	if err != nil {
		return nil, err
	}
	callArgs := []runtime.Value{subject}

	result, err := i.callCallableValue(rhsVal, callArgs, env, nil)
	if err != nil {
		return nil, fmt.Errorf("pipe RHS must be callable: %w", err)
	}
	if result == nil {
		return runtime.NilValue{}, nil
	}
	return result, nil
}
