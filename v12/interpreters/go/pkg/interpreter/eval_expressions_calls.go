package interpreter

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func isVoidTypeExpr(expr ast.TypeExpression) bool {
	if expr == nil {
		return false
	}
	if simple, ok := expr.(*ast.SimpleTypeExpression); ok && simple.Name != nil {
		return simple.Name.Name == "void"
	}
	return false
}

func isVoidValue(value runtime.Value) bool {
	switch value.(type) {
	case runtime.VoidValue, *runtime.VoidValue:
		return true
	default:
		return false
	}
}

func isResultVoidType(expr ast.TypeExpression) bool {
	if expr == nil {
		return false
	}
	if res, ok := expr.(*ast.ResultTypeExpression); ok {
		return isVoidTypeExpr(res.InnerType)
	}
	return false
}

func canReuseFunctionClosureEnvForBytecode(slotProgram *bytecodeProgram, decl *ast.FunctionDefinition, call *ast.FunctionCall, closure *runtime.Environment) bool {
	if decl == nil {
		return false
	}
	return canReuseCallableClosureEnvForBytecode(slotProgram, callableNeedsExplicitRuntimeTypeBindings(decl), closure)
}

func (i *Interpreter) coerceReturnValue(returnType ast.TypeExpression, value runtime.Value, genericNames map[string]struct{}, env *runtime.Environment) (runtime.Value, error) {
	if returnType == nil {
		return value, nil
	}
	if typeExpressionUsesGenerics(returnType, genericNames) {
		return value, nil
	}
	returnTypeHasAlias := i.typeExpressionReferencesAliasCached(returnType)
	if !returnTypeHasAlias && isVoidTypeExpr(returnType) {
		return runtime.VoidValue{}, nil
	}
	var err error
	value, err = i.futureValueForExpectedType(returnType, value, env)
	if err != nil {
		return nil, err
	}
	if !returnTypeHasAlias {
		if coerced, ok, err := i.tryFastSimpleTypeCoercion(returnType, value); ok {
			return coerced, err
		}
	}
	canonical := i.canonicalizeTypeExpressionCached(returnType, env, returnTypeHasAlias)
	if isVoidTypeExpr(canonical) {
		return runtime.VoidValue{}, nil
	}
	if isVoidValue(value) {
		if i.matchesType(canonical, value) || isResultVoidType(canonical) {
			return runtime.VoidValue{}, nil
		}
		expected := ast.TypeLabel(canonical)
		return nil, i.returnTypeMismatch(expected, "void")
	}
	if simple, ok := canonical.(*ast.SimpleTypeExpression); ok && simple != nil && simple.Name != nil {
		name := normalizeKernelAliasName(simple.Name.Name)
		if !fastNamedStructTypeNameIsNonNominal(i, name) {
			if coerced, ok := exactNamedStructCoercionValueForName(value, name); ok {
				return coerced, nil
			}
		}
	}
	if info, ok := parseTypeExpression(canonical); ok && info.name != "" {
		if _, isInterface := i.interfaces[i.canonicalInterfaceName(info.name)]; isInterface {
			return i.coerceValueToTypeInEnv(canonical, value, env)
		}
	}
	if !i.matchesType(canonical, value) {
		expected := ast.TypeLabel(canonical)
		actual := value.Kind().String()
		if actualExpr := i.typeExpressionFromValue(value); actualExpr != nil {
			actual = ast.TypeLabel(actualExpr)
		}
		return nil, i.returnTypeMismatch(expected, actual)
	}
	coerced, err := i.coerceValueToTypeInEnv(canonical, value, env)
	if err != nil {
		return nil, err
	}
	return coerced, nil
}

func (i *Interpreter) coerceCallableReturnValue(fn *runtime.FunctionValue, returnType ast.TypeExpression, value runtime.Value, env *runtime.Environment) (runtime.Value, error) {
	if returnType == nil {
		return value, nil
	}
	if usesGenerics, head := i.functionReturnTypeUsesGenerics(fn, returnType); usesGenerics {
		if head != "" {
			return i.upcastGenericInterfaceReturn(head, value, env), nil
		}
		return value, nil
	}
	if i.isDynamicFunction(fn) {
		return i.dynamicReturnValue(fn, returnType, value, env)
	}
	return i.coerceReturnValue(returnType, value, nil, env)
}

func (i *Interpreter) evaluateFunctionCall(call *ast.FunctionCall, env *runtime.Environment) (runtime.Value, error) {
	if member, ok := call.Callee.(*ast.MemberAccessExpression); ok {
		target, err := i.evaluateExpression(member.Object, env)
		if err != nil {
			return nil, err
		}
		if member.Safe && isNilRuntimeValue(target) {
			return runtime.NilValue{}, nil
		}
		var evaluatedArgs []runtime.Value
		argsEvaluated := false
		evaluateArgs := func() ([]runtime.Value, error) {
			if argsEvaluated {
				return evaluatedArgs, nil
			}
			values := make([]runtime.Value, 0, len(call.Arguments))
			for _, argExpr := range call.Arguments {
				val, err := i.evaluateExpression(argExpr, env)
				if err != nil {
					return nil, err
				}
				values = append(values, val)
			}
			evaluatedArgs, argsEvaluated = values, true
			return values, nil
		}
		if ident, ok := member.Member.(*ast.Identifier); ok && ident != nil {
			if method, err := i.selectedInterfaceCallMethod(call, target, ident.Name, env); err != nil {
				return nil, err
			} else if method != nil {
				argValues, err := evaluateArgs()
				if err != nil {
					return nil, err
				}
				return i.callCallableValue(method, argValues, env, call)
			}
			if i.designatedInterfaceCall(call, target) {
				argValues, err := evaluateArgs()
				if err != nil {
					return nil, err
				}
				if method, err := i.designatedInterfaceCallMethod(call, target, ident.Name, argValues, env); err != nil || method != nil {
					if err != nil {
						return nil, err
					}
					return i.callCallableValue(method, argValues, env, call)
				}
			}
			receiverTypeHint := i.staticReceiverTypeForCall(call, env)
			if callable, injectedReceiver, hasInjectedReceiver, found, err := i.resolveDesignatedCallMemberCallable(member, env, target, ident.Name, receiverTypeHint); err != nil {
				return nil, err
			} else if found {
				argValues, err := evaluateArgs()
				if err != nil {
					return nil, err
				}
				if hasInjectedReceiver {
					result, err := i.callCallableValueWithInjectedReceiver(callable, injectedReceiver, argValues, env, call, false)
					return i.preserveInterfaceMethodSelfReturn(target, ident.Name, result, err)
				}
				result, err := i.callCallableValue(callable, argValues, env, call)
				return i.preserveInterfaceMethodSelfReturn(target, ident.Name, result, err)
			}
		}
		// When a member access appears in callee position, prefer methods over fields so
		// method names that overlap with struct fields still bind to the callable.
		calleeVal, err := i.memberAccessOnValueWithOptions(target, member.Member, env, true)
		if err != nil {
			return nil, err
		}
		argValues, err := evaluateArgs()
		if err != nil {
			return nil, err
		}
		result, err := i.callCallableValue(calleeVal, argValues, env, call)
		if ident, ok := member.Member.(*ast.Identifier); ok && ident != nil {
			return i.preserveInterfaceMethodSelfReturn(target, ident.Name, result, err)
		}
		return result, err
	}
	if ident, ok := call.Callee.(*ast.Identifier); ok && ident != nil {
		calleeVal, found := env.Lookup(ident.Name)
		argValues := make([]runtime.Value, 0, len(call.Arguments))
		for _, argExpr := range call.Arguments {
			val, err := i.evaluateExpression(argExpr, env)
			if err != nil {
				return nil, err
			}
			argValues = append(argValues, val)
		}
		if !found {
			if dotIdx := strings.Index(ident.Name, "."); dotIdx > 0 && dotIdx < len(ident.Name)-1 {
				head := ident.Name[:dotIdx]
				tail := ident.Name[dotIdx+1:]
				receiver, headFound := env.Lookup(head)
				if !headFound {
					if def, ok := env.StructDefinition(head); ok {
						receiver = def
					} else {
						receiver = runtime.TypeRefValue{TypeName: head}
					}
				}
				if callable, injectedReceiver, hasInjectedReceiver, found, err := i.resolveDirectCallMemberCallable(env, receiver, tail, nil); err != nil {
					return nil, err
				} else if found {
					if hasInjectedReceiver {
						return i.callCallableValueWithInjectedReceiver(callable, injectedReceiver, argValues, env, call, false)
					}
					return i.callCallableValue(callable, argValues, env, call)
				}
				member := ast.ID(tail)
				candidate, err := i.memberAccessOnValueWithOptions(receiver, member, env, true)
				if err != nil {
					return nil, err
				}
				return i.callCallableValue(candidate, argValues, env, call)
			}
			return nil, fmt.Errorf("Undefined variable '%s'", ident.Name)
		}
		return i.callCallableValue(calleeVal, argValues, env, call)
	}
	calleeVal, err := i.evaluateExpression(call.Callee, env)
	if err != nil {
		return nil, err
	}
	argValues := make([]runtime.Value, 0, len(call.Arguments))
	for _, argExpr := range call.Arguments {
		val, err := i.evaluateExpression(argExpr, env)
		if err != nil {
			return nil, err
		}
		argValues = append(argValues, val)
	}
	return i.callCallableValue(calleeVal, argValues, env, call)
}

func (i *Interpreter) invokeFunction(fn *runtime.FunctionValue, args []runtime.Value, env *runtime.Environment, call *ast.FunctionCall, argsMutable bool) (runtime.Value, error) {
	return i.invokeFunctionWithImplementations(fn, args, env, call, argsMutable, nil)
}

func (i *Interpreter) invokeFunctionWithImplementations(fn *runtime.FunctionValue, args []runtime.Value, env *runtime.Environment, call *ast.FunctionCall, argsMutable bool, selections typeParameterImplementations) (runtime.Value, error) {
	switch decl := fn.Declaration.(type) {
	case *ast.FunctionDefinition:
		if decl.Body == nil {
			return runtime.NilValue{}, nil
		}
		using := call != nil && len(call.Using) != 0
		if using {
			if selections == nil {
				var err error
				call, selections, err = i.prepareUsingCall(fn, decl, call, args, env)
				if err != nil {
					return nil, err
				}
			}
			i.hasCallImplementationSelections.Store(true)
		} else if call != nil && len(decl.GenericParams) > 0 {
			var err error
			call, selections, err = i.forwardCallImplementations(decl, call, env, fn.Closure)
			if err != nil {
				return nil, err
			}
			if selections == nil {
				if call, selections, err = i.forwardOwnerImplementations(fn, decl, call, env); err != nil {
					return nil, err
				}
			}
			if selections == nil {
				if call, selections, err = i.designatedCallImplementations(fn, decl, call, args, env); err != nil {
					return nil, err
				}
			}
			if selections == nil {
				if err := i.populateCallTypeArguments(decl, call, args); err != nil {
					return nil, err
				}
			}
		} else if call != nil && selections == nil && fn.MethodSet != nil {
			var err error
			if call, selections, err = i.forwardOwnerImplementations(fn, decl, call, env); err != nil {
				return nil, err
			}
			if selections == nil {
				if call, selections, err = i.designatedCallImplementations(fn, decl, call, args, env); err != nil {
					return nil, err
				}
			}
		}
		hasSelectedBounds := selections != nil
		if !hasSelectedBounds {
			selections = i.shadowedTypeParameterImplementations(decl, fn.Closure)
		}
		selections = i.receiverImplementations(fn, decl, args, selections)
		callPlan := i.functionRuntimeGenericBindingPlan(fn)
		paramCount := len(decl.Params)
		optionalLast := paramCount > 0 && isNullableParam(decl.Params[paramCount-1])
		expectedArgs := paramCount
		if decl.IsMethodShorthand {
			expectedArgs++
		}
		if !arityMatchesRuntime(expectedArgs, len(args), optionalLast) {
			name := "<anonymous>"
			if decl.ID != nil {
				name = decl.ID.Name
			}
			return nil, fmt.Errorf("Function '%s' expects %d arguments, got %d", name, expectedArgs, len(args))
		}
		missingOptional := optionalLast && len(args) == expectedArgs-1
		receiver, hasReceiver := resolveMethodSetReceiver(decl, args)
		if hasReceiver && !using {
			if err := i.enforceMethodSetConstraints(fn, receiver, env); err != nil {
				return nil, err
			}
		}
		needsCallLocalTypeBindings := hasReceiver && callPlan.callLocalUsed
		if !hasSelectedBounds && call != nil && len(decl.GenericParams) > 0 && callPlan.hasGenericConstraints {
			if err := i.enforceGenericConstraintsIfAny(decl, call, env); err != nil {
				return nil, err
			}
		}
		// Check for slot-enabled bytecode program.
		var slotProgram *bytecodeProgram
		var slotLayout *bytecodeFrameLayout
		if i.execMode == execModeBytecode {
			if p, ok := fn.Bytecode.(*bytecodeProgram); ok && p != nil && p.frameLayout != nil {
				slotProgram = p
				slotLayout = p.frameLayout
			}
		}
		// When slot execution never writes call-local env bindings, reusing the
		// closure env avoids per-call Environment allocation churn.
		reuseClosureEnv := canReuseCallableClosureEnvForBytecode(slotProgram, callPlan.explicitUsed, fn.Closure)
		if needsCallLocalTypeBindings || len(selections) != 0 {
			reuseClosureEnv = false
		}
		localEnv := fn.Closure
		var transientCallEnv *runtime.Environment
		callTypeBindings := functionCallTypeBindingSet{}
		if !reuseClosureEnv {
			callTypeBindings = i.functionCallTypeBindingSetWithPlanAndEnv(fn, decl, call, receiver, needsCallLocalTypeBindings, callPlan, env)
			if hasSelectedBounds {
				callTypeBindings.explicit = usingCallTypeBindings(fn, decl, call)
			}
			var reusableEnv *runtime.Environment
			if len(selections) == 0 {
				reusableEnv, _ = i.reusableBytecodeCallEnvForResolvedBindings(fn, decl, call, slotProgram, callTypeBindings)
			}
			if reusableEnv != nil {
				localEnv = reusableEnv
			} else if len(selections) == 0 && i.callableAllowsTransientCallEnvReuse(decl) {
				localEnv = i.acquireTransientCallEnvForBindingSets(
					fn.Closure,
					callTypeBindings.envValueCapacity(functionLocalBindingCapacityForLayout(decl, call, slotLayout)),
					callTypeBindings.explicit,
					callTypeBindings.callLocal,
				)
				transientCallEnv = localEnv
			} else {
				localEnv = runtime.NewEnvironmentWithBindingSets(
					fn.Closure,
					callTypeBindings.envValueCapacity(functionLocalBindingCapacityForLayout(decl, call, slotLayout)),
					callTypeBindings.explicit,
					callTypeBindings.callLocal,
				)
			}
		}
		localEnv.SetTypeParameterImplementations(selections)
		if transientCallEnv != nil {
			defer i.releaseTransientCallEnv(transientCallEnv)
		}
		bindArgs := args
		var mutableBindArgs []runtime.Value
		var implicitReceiver runtime.Value
		hasImplicit := false
		if decl.IsMethodShorthand {
			implicitReceiver = args[0]
			hasImplicit = true
			if len(args) > 1 {
				bindArgs = args[1:]
			} else {
				bindArgs = nil
			}
		} else {
			if paramCount > 0 && len(args) > 0 {
				implicitReceiver = args[0]
				hasImplicit = true
			}
		}
		if missingOptional {
			if mutableBindArgs == nil {
				if argsMutable {
					mutableBindArgs = bindArgs
				} else {
					mutableBindArgs = append([]runtime.Value(nil), bindArgs...)
					argsMutable = true
				}
				bindArgs = mutableBindArgs
			}
			bindArgs = append(bindArgs, runtime.NilValue{})
			mutableBindArgs = bindArgs
		}
		if len(bindArgs) != paramCount {
			name := "<anonymous>"
			if decl.ID != nil {
				name = decl.ID.Name
			}
			return nil, fmt.Errorf("Function '%s' expects %d arguments, got %d", name, paramCount, len(bindArgs))
		}
		if upcast, err := i.designatedArgumentUpcasts(fn, decl, call, bindArgs, env); err != nil {
			return nil, err
		} else if upcast != nil {
			bindArgs, argsMutable = upcast, true
		}
		if slotLayout != nil {
			coercedArgs, mutated, err := invokeFunctionBindArgsForSlotLayout(i, fn, env, slotLayout, bindArgs, argsMutable, call)
			if err != nil {
				return nil, err
			}
			bindArgs = coercedArgs
			argsMutable = mutated
		} else {
			for idx, param := range decl.Params {
				if param == nil {
					return nil, fmt.Errorf("function parameter %d is nil", idx)
				}
				arg := bindArgs[idx]
				paramType := i.canonicalizeTypeExpressionCached(param.ParamType, fn.Closure, i.typeExpressionReferencesAliasCached(param.ParamType))
				dynamic := i.isDynamicFunction(fn)
				if paramType != nil && !callPlan.paramUsesGeneric(idx) && (dynamic || !i.coerceValueToTypeWouldBeNoOp(paramType)) && !inlineCoercionUnnecessaryWithInterpreter(i, paramType, arg) {
					var coerced runtime.Value
					var err error
					if dynamic {
						coerced, err = i.dynamicArgument(fn, idx, paramType, arg, call, env)
					} else {
						coerced, err = i.coerceValueToTypeInEnv(paramType, arg, env)
					}
					if err != nil {
						return nil, err
					}
					if mutableBindArgs == nil {
						if argsMutable {
							mutableBindArgs = bindArgs
						} else {
							mutableBindArgs = append([]runtime.Value(nil), bindArgs...)
							argsMutable = true
						}
						bindArgs = mutableBindArgs
					}
					arg = coerced
					bindArgs[idx] = coerced
				}
				if bindSimpleIdentifierPatternIntoEnv(localEnv, param.Name, arg) {
					i.rememberPatternBindingTypes(ast.TypedP(param.Name, param.ParamType), localEnv)
					continue
				}
				if err := i.assignPattern(param.Name, arg, localEnv, true, nil); err != nil {
					return nil, err
				}
				i.rememberPatternBindingTypes(ast.TypedP(param.Name, param.ParamType), localEnv)
			}
		}
		if slotLayout == nil && decl.IsMethodShorthand {
			bindShorthandSelf(localEnv, decl, implicitReceiver)
		}
		localEnv = i.asyncCallableEnv(localEnv, env)
		if slotLayoutUsesImplicitReceiver(slotLayout, hasImplicit) {
			state := i.stateFromEnv(localEnv)
			if slotLayout == nil {
				state.pushImplicitReceiverForCall(implicitReceiver, localEnv, decl)
			} else {
				state.pushImplicitReceiver(implicitReceiver)
			}
			defer state.popImplicitReceiver()
		}
		if thunk, ok := fn.Bytecode.(CompiledThunk); ok && thunk != nil {
			var serialSync *SerialExecutor
			if serial, ok := i.executor.(*SerialExecutor); ok {
				var payload *asyncContextPayload
				if env != nil {
					payload = payloadFromState(i.runtimeDataFromEnv(env))
				}
				if payload == nil {
					payload = payloadFromState(i.runtimeDataFromEnv(localEnv))
				}
				if payload == nil {
					serialSync = serial
					serialSync.beginSynchronousSection()
				}
			}
			if serialSync != nil {
				defer serialSync.endSynchronousSection()
			}
			thunkArgs := args
			if bytecodeCallArgsNeedMaterialization(thunkArgs) {
				if argsMutable {
					bytecodeMaterializeRawFloatArgs(thunkArgs)
				} else {
					thunkArgs = bytecodeMaterializedCallArgs(thunkArgs)
				}
			}
			result, err := thunk(localEnv, thunkArgs)
			if err != nil {
				return nil, err
			}
			if result == nil {
				result = runtime.NilValue{}
			}
			return i.coerceCallableReturnValue(fn, decl.ReturnType, result, localEnv)
		}
		if i.execMode == execModeBytecode {
			if program, ok := fn.Bytecode.(*bytecodeProgram); ok && program != nil {
				vm := i.acquireBytecodeVM(localEnv)
				defer i.releaseBytecodeVM(vm)
				if slotProgram != nil {
					layout := slotProgram.frameLayout
					slots := vm.acquireSlotFrame(layout.slotCount)
					for idx := 0; idx < len(bindArgs) && idx < layout.paramSlots; idx++ {
						slots[idx] = bytecodeStackSnapshotValue(bindArgs[idx])
					}
					if layout.selfCallSlot >= 0 && layout.selfCallSlot < len(slots) {
						slots[layout.selfCallSlot] = fn
					}
					vm.slots = slots
				}
				result, err := vm.runDetached(program)
				if err != nil {
					if ret, ok := err.(returnSignal); ok {
						retVal := ret.value
						if retVal == nil {
							retVal = runtime.NilValue{}
						}
						if slotProgram != nil {
							return retVal, nil
						}
						coerced, err := i.coerceCallableReturnValue(fn, decl.ReturnType, retVal, localEnv)
						if err != nil {
							if ret.node != nil {
								return nil, i.attachRuntimeContext(err, ret.node, i.stateFromEnv(localEnv))
							}
							return nil, err
						}
						return coerced, nil
					}
					return nil, err
				}
				if result == nil {
					result = runtime.NilValue{}
				}
				if slotProgram != nil {
					return result, nil
				}
				return i.coerceCallableReturnValue(fn, decl.ReturnType, result, localEnv)
			}
			name := "<anonymous>"
			if decl.ID != nil && decl.ID.Name != "" {
				name = decl.ID.Name
			}
			return nil, fmt.Errorf("bytecode missing for function %s", name)
		}
		result, err := i.evaluateCallableBody(decl.Body, decl.ReturnType, localEnv)
		if err != nil {
			if ret, ok := err.(returnSignal); ok {
				retVal := ret.value
				if retVal == nil {
					retVal = runtime.NilValue{}
				}
				coerced, err := i.coerceCallableReturnValue(fn, decl.ReturnType, retVal, localEnv)
				if err != nil {
					if ret.node != nil {
						return nil, i.attachRuntimeContext(err, ret.node, i.stateFromEnv(localEnv))
					}
					return nil, err
				}
				return coerced, nil
			}
			return nil, err
		}
		if result == nil {
			result = runtime.NilValue{}
		}
		return i.coerceCallableReturnValue(fn, decl.ReturnType, result, localEnv)
	case *ast.LambdaExpression:
		if count := len(decl.Params); count > 0 && len(args) == count-1 && isNullableParam(decl.Params[count-1]) {
			args = append(append([]runtime.Value(nil), args...), runtime.NilValue{})
		}
		callPlan := i.functionRuntimeGenericBindingPlan(fn)
		if call != nil {
			if len(decl.GenericParams) > 0 {
				if err := i.populateCallTypeArguments(decl, call, args); err != nil {
					return nil, err
				}
			}
		}
		if call != nil && len(decl.GenericParams) > 0 && callPlan.hasGenericConstraints {
			if err := i.enforceGenericConstraintsIfAny(decl, call, env); err != nil {
				return nil, err
			}
		}
		if len(args) != len(decl.Params) {
			return nil, fmt.Errorf("Lambda expects %d arguments, got %d", len(decl.Params), len(args))
		}
		var slotProgram *bytecodeProgram
		var slotLayout *bytecodeFrameLayout
		if i.execMode == execModeBytecode {
			if p, ok := fn.Bytecode.(*bytecodeProgram); ok && p != nil && p.frameLayout != nil {
				slotProgram = p
				slotLayout = p.frameLayout
			}
		}
		reuseClosureEnv := canReuseCallableClosureEnvForBytecode(slotProgram, callPlan.explicitUsed, fn.Closure)
		localEnv := fn.Closure
		var transientCallEnv *runtime.Environment
		if !reuseClosureEnv {
			explicitBindings := i.explicitCallTypeBindingValuesIfAny(decl, call)
			if i.callableAllowsTransientCallEnvReuse(decl) {
				localEnv = i.acquireTransientCallEnvForBindingSets(
					fn.Closure,
					lambdaLocalBindingCapacityForLayout(decl, call, slotLayout),
					explicitBindings,
					nil,
				)
				transientCallEnv = localEnv
			} else {
				localEnv = runtime.NewEnvironmentWithBindings(
					fn.Closure,
					lambdaLocalBindingCapacityForLayout(decl, call, slotLayout),
					explicitBindings,
				)
			}
		}
		if transientCallEnv != nil {
			defer i.releaseTransientCallEnv(transientCallEnv)
		}
		bindArgs := args
		var implicitReceiver runtime.Value
		hasImplicit := false
		if len(decl.Params) > 0 && len(args) > 0 {
			implicitReceiver = args[0]
			hasImplicit = true
		}
		if slotLayout != nil {
			coercedArgs, _, err := invokeFunctionBindArgsForSlotLayout(i, fn, env, slotLayout, bindArgs, argsMutable, call)
			if err != nil {
				return nil, err
			}
			bindArgs = coercedArgs
		} else {
			for idx, param := range decl.Params {
				if param == nil {
					return nil, fmt.Errorf("lambda parameter %d is nil", idx)
				}
				if bindSimpleIdentifierPatternIntoEnv(localEnv, param.Name, bindArgs[idx]) {
					i.rememberPatternBindingTypes(ast.TypedP(param.Name, param.ParamType), localEnv)
					continue
				}
				if err := i.assignPattern(param.Name, bindArgs[idx], localEnv, true, nil); err != nil {
					return nil, err
				}
				i.rememberPatternBindingTypes(ast.TypedP(param.Name, param.ParamType), localEnv)
			}
		}
		localEnv = i.asyncCallableEnv(localEnv, env)
		if slotLayoutUsesImplicitReceiver(slotLayout, hasImplicit) {
			state := i.stateFromEnv(localEnv)
			if slotLayout == nil {
				state.pushImplicitReceiverForCall(implicitReceiver, localEnv, decl)
			} else {
				state.pushImplicitReceiver(implicitReceiver)
			}
			defer state.popImplicitReceiver()
		}
		if i.execMode == execModeBytecode {
			if program, ok := fn.Bytecode.(*bytecodeProgram); ok && program != nil {
				vm := i.acquireBytecodeVM(localEnv)
				defer i.releaseBytecodeVM(vm)
				if slotProgram != nil {
					slots := vm.acquireSlotFrame(slotLayout.slotCount)
					for idx := 0; idx < len(bindArgs) && idx < slotLayout.paramSlots; idx++ {
						slots[idx] = bytecodeStackSnapshotValue(bindArgs[idx])
					}
					vm.slots = slots
				}
				result, err := vm.runDetached(program)
				if err != nil {
					if ret, ok := err.(returnSignal); ok {
						retVal := ret.value
						if retVal == nil {
							retVal = runtime.NilValue{}
						}
						if slotProgram != nil {
							return retVal, nil
						}
						coerced, err := i.coerceCallableReturnValue(fn, decl.ReturnType, retVal, localEnv)
						if err != nil {
							if ret.node != nil {
								return nil, i.attachRuntimeContext(err, ret.node, i.stateFromEnv(localEnv))
							}
							return nil, err
						}
						return coerced, nil
					}
					return nil, err
				}
				if result == nil {
					result = runtime.NilValue{}
				}
				if slotProgram != nil {
					return result, nil
				}
				return i.coerceCallableReturnValue(fn, decl.ReturnType, result, localEnv)
			}
			return nil, fmt.Errorf("bytecode missing for lambda")
		}
		result, err := i.evaluateCallableBody(decl.Body, decl.ReturnType, localEnv)
		if err != nil {
			if ret, ok := err.(returnSignal); ok {
				retVal := ret.value
				if retVal == nil {
					retVal = runtime.NilValue{}
				}
				coerced, err := i.coerceCallableReturnValue(fn, decl.ReturnType, retVal, localEnv)
				if err != nil {
					if ret.node != nil {
						return nil, i.attachRuntimeContext(err, ret.node, i.stateFromEnv(localEnv))
					}
					return nil, err
				}
				return coerced, nil
			}
			return nil, err
		}
		if result == nil {
			result = runtime.NilValue{}
		}
		return i.coerceCallableReturnValue(fn, decl.ReturnType, result, localEnv)
	default:
		return nil, fmt.Errorf("calling unsupported function declaration %T", fn.Declaration)
	}
}

func (i *Interpreter) evaluateIteratorLiteral(expr *ast.IteratorLiteral, env *runtime.Environment) (runtime.Value, error) {
	iterCapacity := 1
	bindingName := "gen"
	if expr.Binding != nil && expr.Binding.Name != "" {
		bindingName = expr.Binding.Name
		if bindingName != "gen" {
			iterCapacity = 2
		}
	}
	iterEnv := runtime.NewEnvironmentWithValueCapacity(env, iterCapacity)
	instance := newGeneratorInstance(i, iterEnv, expr.Body)
	controller := instance.controllerValue()
	iterEnv.DefineWithoutMerge(bindingName, controller)
	if bindingName != "gen" {
		iterEnv.DefineWithoutMerge("gen", controller)
	}
	return runtime.NewIteratorValueWithRawError(func() (runtime.RawValue, bool, error) {
		return instance.nextRaw()
	}, instance.closeWithError), nil
}

func (i *Interpreter) evaluateLambdaExpression(expr *ast.LambdaExpression, env *runtime.Environment) (runtime.Value, error) {
	if expr == nil {
		return nil, fmt.Errorf("lambda expression is nil")
	}
	fnVal := &runtime.FunctionValue{Declaration: expr, Closure: env}
	if expr.Body != nil {
		program, err := i.lowerLambdaExpressionBytecodeWithEnv(expr, env)
		if err != nil {
			if i.execMode == execModeBytecode {
				return nil, err
			}
		} else {
			setFunctionBytecodeProgram(fnVal, program)
		}
	}
	return fnVal, nil
}
