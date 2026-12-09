package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// A private operand keeps the callee selected before argument effects. It can
// remain on the bytecode stack while an argument suspends its caller.
type preparedSpawnTarget struct {
	callee     runtime.Value
	receiver   runtime.Value
	method     string
	call       *ast.FunctionCall
	immediate  runtime.Value
	invocation *preparedSpawnInvocation
	using      *ast.FunctionDefinition
}

func (*preparedSpawnTarget) Kind() runtime.Kind { return runtime.KindFunction }

type preparedSpawnInvocation struct {
	callee          runtime.Value
	arguments       []runtime.Value
	call            *ast.FunctionCall
	value           runtime.Value
	params          []*ast.FunctionParameter
	typesEnv        *runtime.Environment
	offset          int
	next            int
	implementations typeParameterImplementations
}

func capturedSpawnValue(value runtime.Value) runtime.Value {
	return bytecodeMaterializeRawValue(bytecodeSlotReadValue(value))
}

func (i *Interpreter) prepareSpawnTarget(call *ast.FunctionCall, operand runtime.Value, env *runtime.Environment) (*preparedSpawnTarget, error) {
	copy := *call
	copy.TypeArguments = append([]ast.TypeExpression(nil), call.TypeArguments...)
	prepared := &preparedSpawnTarget{call: &copy}
	if len(call.Using) != 0 {
		prepared.using = i.runtimeUsingCallTarget(call)
		if prepared.using == nil {
			return nil, fmt.Errorf("using requires a checked generic function call")
		}
	}
	operand = capturedSpawnValue(operand)
	member, method := call.Callee.(*ast.MemberAccessExpression)
	if !method {
		var err error
		prepared.callee, err = i.captureSpawnCallee(operand)
		return prepared, err
	}
	if member.Safe && isNilRuntimeValue(operand) {
		prepared.immediate = runtime.NilValue{}
		return prepared, nil
	}
	if name, named := member.Member.(*ast.Identifier); named && name != nil {
		prepared.receiver, prepared.method = operand, name.Name
		hint := i.staticReceiverTypeForCall(call, env)
		callee, receiver, injected, found, err := i.resolveDesignatedCallMemberCallable(member, env, operand, name.Name, hint)
		if err != nil {
			return nil, err
		}
		if found {
			callee, err = i.captureSpawnCallee(callee)
			if err != nil {
				return nil, err
			}
			prepared.callee = callee
			if injected {
				prepared.callee = runtime.BoundMethodValue{Receiver: capturedSpawnValue(receiver), Method: callee}
			}
			return prepared, nil
		}
	}
	callee, err := i.memberAccessOnValueWithOptions(operand, member.Member, env, true)
	if err != nil {
		return nil, err
	}
	prepared.callee, err = i.captureSpawnCallee(callee)
	return prepared, err
}

// A dynamic reference names a live binding. Freeze its callable before argument
// effects, just as a local function value or a stored callable field is frozen.
func (i *Interpreter) captureSpawnCallee(value runtime.Value) (runtime.Value, error) {
	switch ref := value.(type) {
	case runtime.BoundMethodValue:
		method, err := i.captureSpawnCallee(ref.Method)
		ref.Method = method
		return ref, err
	case *runtime.BoundMethodValue:
		if ref == nil {
			return nil, fmt.Errorf("spawn bound method is nil")
		}
		return i.captureSpawnCallee(*ref)
	case runtime.DynRefValue:
		return i.resolveDynRef(ref)
	case *runtime.DynRefValue:
		if ref == nil {
			return nil, fmt.Errorf("spawn dynamic reference is nil")
		}
		return i.resolveDynRef(*ref)
	default:
		return value, nil
	}
}

func (i *Interpreter) normalizeSpawnInvocation(callee runtime.Value, args []runtime.Value, env *runtime.Environment, call *ast.FunctionCall) (*preparedSpawnInvocation, error) {
	if callee == nil {
		return nil, fmt.Errorf("spawn call target missing function value")
	}
	result := &preparedSpawnInvocation{callee: callee, arguments: args, call: call}
	partial := func() (*preparedSpawnInvocation, error) {
		for index, argument := range args {
			value, err := materializeSpawnInteger(argument, nil)
			if err != nil {
				return nil, err
			}
			args[index] = value
		}
		result.value = makePartialFunctionValue(callee, args, call)
		return result, nil
	}
	var function *runtime.FunctionValue
	var overloads []*runtime.FunctionValue
	var receiver runtime.Value
	var native *runtime.NativeFunctionValue
	switch value := callee.(type) {
	case runtime.PartialFunctionValue:
		if value.Using != nil {
			return i.prepareUsingSpawn(value.Target, mergePartialCallArgs(value.BoundArgs, args), env, value.Call, value.Using)
		}
		return i.normalizeSpawnInvocation(value.Target, mergePartialCallArgs(value.BoundArgs, args), env, call)
	case *runtime.PartialFunctionValue:
		if value == nil {
			return nil, fmt.Errorf("spawn partial function is nil")
		}
		if value.Using != nil {
			return i.prepareUsingSpawn(value.Target, mergePartialCallArgs(value.BoundArgs, args), env, value.Call, value.Using)
		}
		return i.normalizeSpawnInvocation(value.Target, mergePartialCallArgs(value.BoundArgs, args), env, call)
	case runtime.DynRefValue:
		resolved, err := i.resolveDynRef(value)
		if err != nil {
			return nil, err
		}
		return i.normalizeSpawnInvocation(resolved, args, env, call)
	case *runtime.DynRefValue:
		if value == nil {
			return nil, fmt.Errorf("spawn dynamic reference is nil")
		}
		return i.normalizeSpawnInvocation(*value, args, env, call)
	case runtime.NativeFunctionValue:
		native = &value
	case *runtime.NativeFunctionValue:
		if value == nil {
			return nil, fmt.Errorf("spawn native function is nil")
		}
		native = value
	case runtime.NativeBoundMethodValue:
		native = &value.Method
	case *runtime.NativeBoundMethodValue:
		if value == nil {
			return nil, fmt.Errorf("spawn native method is nil")
		}
		native = &value.Method
	case runtime.BoundMethodValue:
		receiver = value.Receiver
		switch method := value.Method.(type) {
		case runtime.NativeFunctionValue:
			native = &method
		case *runtime.NativeFunctionValue:
			native = method
		case *runtime.FunctionValue:
			function = method
		default:
			overloads = functionOverloadsView(value.Method)
		}
	case *runtime.BoundMethodValue:
		if value == nil {
			return nil, fmt.Errorf("spawn bound method is nil")
		}
		return i.normalizeSpawnInvocation(*value, args, env, call)
	case *runtime.FunctionValue:
		function = value
	case *runtime.FunctionOverloadValue:
		overloads = functionOverloadsView(value)
	default:
		method, err := i.findApplyMethod(callee)
		if err != nil {
			return nil, err
		}
		if method == nil {
			return nil, fmt.Errorf("spawn target is not callable")
		}
		return i.normalizeSpawnInvocation(i.bindApplyMethod(callee, method), args, env, call)
	}
	if native != nil {
		if native.Arity >= 0 && len(args) < native.Arity {
			return partial()
		}
		if native.Arity >= 0 && len(args) > native.Arity {
			return nil, fmt.Errorf("Arity mismatch calling %s: expected %d, got %d", native.Name, native.Arity, len(args))
		}
		return result, nil
	}
	fullArgs := args
	if receiver != nil {
		fullArgs = prependReceiverCallArgs(receiver, args, false)
	}
	if function == nil {
		if len(overloads) == 0 {
			return nil, fmt.Errorf("spawn target has no callable overload")
		}
		if len(fullArgs) < minArgsForOverloads(overloads) {
			return partial()
		}
		var err error
		function, err = i.selectRuntimeOverload(overloads, spawnInferenceArguments(fullArgs), call)
		if err != nil {
			return nil, err
		}
		if function == nil {
			return nil, fmt.Errorf("No overloads of %s match provided arguments", overloadName(call))
		}
	}
	if len(fullArgs) < minArgsForFunctionValue(function) {
		// Preserve the bound receiver in the partial's target, rather than
		// counting it as an explicit argument of a native bound method.
		return partial()
	}
	if function.TypeQualified {
		if err := i.reportOverloadMismatch(function, spawnInferenceArguments(fullArgs), call); err != nil {
			return nil, err
		}
	}
	result.callee, result.arguments = function, fullArgs
	if err := i.prepareSpawnParameterTypes(result, function, env); err != nil {
		return nil, err
	}
	return result, nil
}

func (i *Interpreter) prepareSpawnParameterTypes(prepared *preparedSpawnInvocation, fn *runtime.FunctionValue, env *runtime.Environment) error {
	var generics []*ast.GenericParameter
	prepared.typesEnv = fn.Closure
	switch declaration := fn.Declaration.(type) {
	case *ast.FunctionDefinition:
		prepared.params, generics = declaration.Params, declaration.GenericParams
		if declaration.IsMethodShorthand {
			prepared.offset = 1
		}
		if len(generics) > 0 && prepared.implementations == nil {
			if err := i.populateCallTypeArguments(declaration, prepared.call, spawnInferenceArguments(prepared.arguments)); err != nil {
				return err
			}
		}
		receiver, found := resolveMethodSetReceiver(declaration, prepared.arguments)
		if found && prepared.implementations == nil {
			if err := i.enforceMethodSetConstraints(fn, receiver, env); err != nil {
				return err
			}
		}
		if len(generics) > 0 && prepared.implementations == nil {
			if err := i.enforceGenericConstraintsIfAny(declaration, prepared.call, env); err != nil {
				return err
			}
		}
		plan := i.functionRuntimeGenericBindingPlan(fn)
		bindings := i.functionCallTypeBindingSetWithPlanAndEnv(fn, declaration, prepared.call, receiver, found, plan, env)
		// Body-use analysis may omit T even when a parameter T needs caller
		// conversion. Preparation requires explicit and receiver bindings.
		if prepared.implementations != nil {
			bindings.explicit = usingCallTypeBindings(fn, declaration, prepared.call)
		} else {
			bindings.explicit = buildExplicitCallTypeBindingRuntimeValues(generics, prepared.call.TypeArguments)
		}
		if !bindings.empty() {
			prepared.typesEnv = runtime.NewEnvironmentWithBindingSets(fn.Closure, bindings.totalLen(), bindings.explicit, bindings.callLocal)
		}
	case *ast.LambdaExpression:
		prepared.params, generics = declaration.Params, declaration.GenericParams
		if len(generics) > 0 {
			if err := i.populateCallTypeArguments(declaration, prepared.call, spawnInferenceArguments(prepared.arguments)); err != nil {
				return err
			}
			if err := i.enforceGenericConstraintsIfAny(declaration, prepared.call, env); err != nil {
				return err
			}
			bindings := buildExplicitCallTypeBindingRuntimeValues(generics, prepared.call.TypeArguments)
			prepared.typesEnv = runtime.NewEnvironmentWithBindings(fn.Closure, len(bindings), bindings)
		}
	default:
		return nil
	}
	expected := len(prepared.params) + prepared.offset
	if len(prepared.arguments) == expected-1 && len(prepared.params) > 0 && isNullableParam(prepared.params[len(prepared.params)-1]) {
		prepared.arguments = append(append([]runtime.Value(nil), prepared.arguments...), runtime.NilValue{})
	}
	if len(prepared.arguments) != expected {
		return fmt.Errorf("spawn function expects %d arguments, got %d", expected, len(prepared.arguments))
	}
	return nil
}

func (i *Interpreter) finishSpawnPreparation(prepared *preparedSpawnInvocation, env *runtime.Environment) error {
	for prepared.next < len(prepared.params) {
		param := prepared.params[prepared.next]
		if param == nil {
			return fmt.Errorf("spawn parameter %d is nil", prepared.next)
		}
		typ := i.canonicalizeTypeExpressionCached(param.ParamType, prepared.typesEnv, i.typeExpressionReferencesAliasCached(param.ParamType))
		typ = resolveRuntimeTypeBindings(typ, prepared.typesEnv, map[string]struct{}{})
		index := prepared.next + prepared.offset
		value, err := materializeSpawnInteger(prepared.arguments[index], typ)
		if err != nil {
			return err
		}
		prepared.arguments[index] = value
		if typ != nil && !i.coerceValueToTypeWouldBeNoOp(typ) {
			value, err := i.coerceValueToTypeInEnv(typ, prepared.arguments[index], env)
			if err != nil {
				return err
			}
			prepared.arguments[index] = value
		}
		if simple, ok := typ.(*ast.SimpleTypeExpression); ok && simple != nil && simple.Name != nil && isPrimitiveName(normalizeKernelAliasName(simple.Name.Name)) && !i.matchesType(typ, prepared.arguments[index]) {
			return raiseSignal{value: runtime.ErrorValue{Message: fmt.Sprintf("Parameter type mismatch for spawn argument %d: expected %s, got %s",
				prepared.next+1, typeExpressionToString(typ), describeRuntimeValue(prepared.arguments[index]))}}
		}
		prepared.next++
	}
	for index, argument := range prepared.arguments {
		value, err := materializeSpawnInteger(argument, nil)
		if err != nil {
			return err
		}
		prepared.arguments[index] = value
	}
	return nil
}

func (i *Interpreter) runPreparedSpawn(target *preparedSpawnTarget, env *runtime.Environment) *runtime.FutureValue {
	return i.RunCompiledFuture(env, func(child *runtime.Environment) (runtime.Value, error) {
		if target.immediate != nil {
			return target.immediate, nil
		}
		prepared := target.invocation
		if prepared.value != nil {
			return prepared.value, nil
		}
		var result runtime.Value
		var err error
		if prepared.implementations != nil {
			fn := prepared.callee.(*runtime.FunctionValue)
			state := i.stateFromEnv(child)
			state.pushCallFrame(prepared.call)
			defer state.popCallFrame()
			result, err = i.invokeFunctionWithImplementations(fn, prepared.arguments, child, prepared.call, false, prepared.implementations)
		} else {
			result, err = i.callCallableValue(prepared.callee, prepared.arguments, child, prepared.call)
		}
		if target.receiver != nil && target.method != "" {
			return i.preserveInterfaceMethodSelfReturn(target.receiver, target.method, result, err)
		}
		return result, err
	})
}
