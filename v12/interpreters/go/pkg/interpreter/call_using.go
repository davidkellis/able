package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

type typeParameterImplementations map[string][]runtime.ImplementationNamespaceValue

func usingFunctionDeclaration(callee runtime.Value, target *ast.FunctionDefinition) *runtime.FunctionValue {
	if target == nil {
		return nil
	}
	for _, fn := range functionOverloadsView(callee) {
		if fn != nil && fn.Declaration == target {
			return fn
		}
	}
	return nil
}

func (i *Interpreter) invokeUsingCall(callee runtime.Value, args []runtime.Value, env *runtime.Environment, call *ast.FunctionCall, argsMutable bool, receiver runtime.Value, hasReceiver bool) (runtime.Value, error) {
	callee, receiver, hasReceiver = usingCallReceiver(callee, receiver, hasReceiver)
	definition := i.runtimeUsingCallTarget(call)
	fn := usingFunctionDeclaration(callee, definition)
	if fn == nil {
		return nil, fmt.Errorf("using requires a checked generic function or method call")
	}
	if hasReceiver {
		args = prependReceiverCallArgs(receiver, args, argsMutable)
		argsMutable = true
	}
	if len(args) < minArgsForFunctionValue(fn) {
		invocation, selected, err := i.prepareUsingCall(fn, definition, call, args, env)
		if err != nil {
			return nil, err
		}
		return makeUsingPartial(fn, args, invocation, selected), nil
	}
	state := i.stateFromEnv(env)
	state.pushCallFrame(call)
	defer state.popCallFrame()
	return i.invokeFunction(fn, args, env, call, argsMutable)
}

func usingCallReceiver(callee, receiver runtime.Value, hasReceiver bool) (runtime.Value, runtime.Value, bool) {
	switch bound := callee.(type) {
	case runtime.BoundMethodValue:
		callee, receiver, hasReceiver = bound.Method, bound.Receiver, true
	case *runtime.BoundMethodValue:
		if bound != nil {
			callee, receiver, hasReceiver = bound.Method, bound.Receiver, true
		}
	}
	return callee, receiver, hasReceiver
}

func (i *Interpreter) callUsingPartial(partial runtime.PartialFunctionValue, args []runtime.Value, env *runtime.Environment, call *ast.FunctionCall) (runtime.Value, error) {
	fn, ok := partial.Target.(*runtime.FunctionValue)
	if !ok || fn == nil {
		return nil, fmt.Errorf("using partial requires a generic function target")
	}
	if len(args) < minArgsForFunctionValue(fn) {
		return makeUsingPartial(fn, args, partial.Call, partial.Using), nil
	}
	if call != nil {
		state := i.stateFromEnv(env)
		state.pushCallFrame(call)
		defer state.popCallFrame()
	}
	return i.invokeFunctionWithImplementations(fn, args, env, partial.Call, false, partial.Using)
}

func makeUsingPartial(fn *runtime.FunctionValue, args []runtime.Value, call *ast.FunctionCall, selections typeParameterImplementations) *runtime.PartialFunctionValue {
	partial := makePartialFunctionValue(fn, args, call)
	partial.Using = selections
	return partial
}

func (i *Interpreter) prepareUsingCall(fn *runtime.FunctionValue, decl *ast.FunctionDefinition, call *ast.FunctionCall, args []runtime.Value, env *runtime.Environment) (*ast.FunctionCall, typeParameterImplementations, error) {
	plan := i.functionCallGenericPlan(decl)
	invocation := *call
	if len(invocation.TypeArguments) == 0 {
		invocation.TypeArguments = i.inferCallTypeArgumentsForArguments(plan, decl, args)
	}
	invocation.TypeArguments = i.resolveSelectedCallTypeArguments(invocation.TypeArguments, env)
	staticArgs, methodTypes := usingStaticOwnerTypeArguments(fn, decl, &invocation)
	methodArgs, err := mapTypeArgumentsByNames(plan.namesByIndex, plan.expectedCount, methodTypes, plan.callingCtx)
	if err != nil {
		return nil, nil, err
	}

	selected := make([]runtime.ImplementationNamespaceValue, len(call.Using))
	used := make([]bool, len(selected))
	for index, name := range call.Using {
		value, _ := lookupQualifiedValue(env, name.Name)
		switch impl := value.(type) {
		case runtime.ImplementationNamespaceValue:
			selected[index] = impl
		case *runtime.ImplementationNamespaceValue:
			if impl != nil {
				selected[index] = *impl
			}
		}
		if selected[index].MethodSet == nil || selected[index].InterfaceName == nil {
			return nil, nil, fmt.Errorf("using requires a visible named implementation: %s", name.Name)
		}
	}

	bindings := make(typeParameterImplementations, plan.expectedCount)
	for _, name := range plan.namesByIndex {
		bindings[name] = nil
	}
	var bounds []usingCallBound
	if fn.MethodSet != nil {
		owner := i.methodSetConstraintPlan(fn.MethodSet)
		var ownerArgs map[string]ast.TypeExpression
		if receiver, hasReceiver := resolveMethodSetReceiver(decl, args); hasReceiver {
			ownerArgs = i.methodSetConstraintBindings(fn.MethodSet, receiver)
		} else if len(staticArgs) != 0 {
			ownerNames := buildGenericParamNamesByIndex(fn.MethodSet.GenericParams)
			ownerArgs, err = mapTypeArgumentsByNames(ownerNames, len(ownerNames), staticArgs, plan.callingCtx)
			if err != nil {
				return nil, nil, err
			}
			ownerArgs["Self"] = substituteTypeParamsWithMap(fn.MethodSet.TargetType, ownerArgs)
		}
		if ownerArgs != nil {
			bounds = i.addUsingCallBounds(bounds, owner.constraints, ownerArgs, fn.Closure)
		}
		for index, bound := range bounds {
			// A method's own type parameter shadows the method-set parameter.
			if _, shadowed := plan.genericNames[bound.parameter]; shadowed {
				bounds[index].parameter = ""
			} else if _, generic := owner.genericNames[bound.parameter]; generic {
				bindings[bound.parameter] = nil
			}
		}
	}
	bounds = i.addUsingCallBounds(bounds, plan.constraints, methodArgs, fn.Closure)
	packageName := i.packageNameForEnvironment(env)
	for _, bound := range bounds {
		chosen := -1
		var implementationArgs map[string]ast.TypeExpression
		for index, impl := range selected {
			args, matches := i.matchUsingImplementation(impl, bound.subject, bound.ifaceType)
			if !matches {
				continue
			}
			if chosen >= 0 {
				return nil, nil, fmt.Errorf("using implementations %s and %s both match %s: %s", call.Using[chosen].Name, call.Using[index].Name, ast.TypeLabel(bound.subject), ast.TypeLabel(bound.ifaceType))
			}
			chosen, implementationArgs = index, args
		}
		if chosen < 0 {
			if err := i.enforceConstraintSpecSubjectForPackage(bound.constraintSpec, bound.subject, packageName); err != nil {
				return nil, nil, err
			}
			continue
		}
		if _, declared := bindings[bound.parameter]; bound.parameter == "" || !declared {
			return nil, nil, fmt.Errorf("using on this bound is not implemented")
		}
		impl := selected[chosen]
		// A named implementation cannot satisfy its own prerequisites.
		for _, requirement := range i.methodSetConstraintPlan(impl.MethodSet).constraints {
			subject := substituteTypeParamsWithMap(requirement.subject, implementationArgs)
			requirement.ifaceType = substituteTypeParamsWithMap(requirement.ifaceType, implementationArgs)
			if err := i.enforceConstraintSpecSubjectForPackage(requirement, subject, packageName); err != nil {
				return nil, nil, err
			}
		}
		used[chosen] = true
		bindings[bound.parameter] = append(bindings[bound.parameter], impl)
	}
	for index, matched := range used {
		if !matched {
			return nil, nil, fmt.Errorf("using implementation %s matches no direct bound of this call", call.Using[index].Name)
		}
	}
	return &invocation, bindings, nil
}

// The checker records the owner's inferred arguments before a static method's
// own type arguments. Instance methods recover owner arguments from self.
func usingStaticOwnerTypeArguments(fn *runtime.FunctionValue, decl *ast.FunctionDefinition, call *ast.FunctionCall) (owner, method []ast.TypeExpression) {
	args := call.TypeArguments
	if fn.TypeQualified && fn.MethodSet != nil {
		count := len(fn.MethodSet.GenericParams)
		if len(args) == count+len(decl.GenericParams) {
			return args[:count], args[count:]
		}
	}
	return nil, args
}

func usingCallTypeBindings(fn *runtime.FunctionValue, decl *ast.FunctionDefinition, call *ast.FunctionCall) []runtime.EnvironmentBinding {
	owner, method := usingStaticOwnerTypeArguments(fn, decl, call)
	var bindings []runtime.EnvironmentBinding
	if len(owner) != 0 {
		bindings = buildExplicitCallTypeBindingRuntimeValues(fn.MethodSet.GenericParams, owner)
	}
	return append(bindings, buildExplicitCallTypeBindingRuntimeValues(decl.GenericParams, method)...)
}

type usingCallBound struct {
	constraintSpec
	parameter string
}

func (i *Interpreter) addUsingCallBounds(bounds []usingCallBound, specs []constraintSpec, args map[string]ast.TypeExpression, closure *runtime.Environment) []usingCallBound {
	for _, spec := range specs {
		var parameter string
		if name, ok := spec.subject.(*ast.SimpleTypeExpression); ok && name.Name != nil && args[name.Name.Name] != nil {
			parameter = name.Name.Name
		}
		spec.subject = canonicalizeTypeExpression(substituteTypeParamsWithMap(spec.subject, args), closure, i.typeAliases)
		spec.ifaceType = canonicalizeTypeExpression(substituteTypeParamsWithMap(spec.ifaceType, args), closure, i.typeAliases)
		bounds = append(bounds, usingCallBound{constraintSpec: spec, parameter: parameter})
	}
	return bounds
}

func (i *Interpreter) matchUsingImplementation(impl runtime.ImplementationNamespaceValue, subject, iface ast.TypeExpression) (map[string]ast.TypeExpression, bool) {
	bound, ok := parseTypeExpression(iface)
	if !ok {
		return nil, false
	}
	name := i.canonicalInterfaceName(impl.InterfaceName.Name)
	base := i.canonicalInterfaceName(bound.name)
	if name != base {
		// The kernel base interfaces use Self as their sole argument.
		if !i.interfaceExtendsInterface(name, base, make(map[string]struct{})) ||
			(len(bound.typeArgs) != 0 && !(len(bound.typeArgs) == 1 && typeExpressionsEqual(bound.typeArgs[0], subject))) {
			return nil, false
		}
	} else if len(impl.InterfaceArgs) != len(bound.typeArgs) {
		return nil, false
	}
	generics := i.methodSetConstraintPlan(impl.MethodSet).genericNames
	args := make(map[string]ast.TypeExpression, len(generics))
	if !matchTypeExpressionTemplate(impl.MethodSet.TargetType, subject, generics, args) {
		return nil, false
	}
	if name == base {
		for index, arg := range impl.InterfaceArgs {
			if !matchTypeExpressionTemplate(arg, bound.typeArgs[index], generics, args) {
				return nil, false
			}
		}
	}
	return args, true
}

func (i *Interpreter) shadowedTypeParameterImplementations(decl *ast.FunctionDefinition, closure *runtime.Environment) typeParameterImplementations {
	if !i.hasCallImplementationSelections.Load() || len(decl.GenericParams) == 0 {
		return nil
	}
	var bindings typeParameterImplementations
	for _, name := range i.functionCallGenericPlan(decl).namesByIndex {
		if len(closure.TypeParameterImplementations(name)) != 0 {
			if bindings == nil {
				bindings = make(typeParameterImplementations)
			}
			bindings[name] = nil
		}
	}
	return bindings
}

func (i *Interpreter) selectedImplementations(expr ast.Expression, env *runtime.Environment) []runtime.ImplementationNamespaceValue {
	if !i.hasCallImplementationSelections.Load() {
		return nil
	}
	name, ok := i.checkedTypeParameter(expr)
	if !ok {
		return nil
	}
	return env.TypeParameterImplementations(name)
}

func (i *Interpreter) selectedMemberMethod(member *ast.MemberAccessExpression, name string, env *runtime.Environment) (runtime.Value, error) {
	if member == nil || name == "" {
		return nil, nil
	}
	var method runtime.Value
	var previous *ast.Identifier
	for _, impl := range i.selectedImplementations(member.Object, env) {
		candidate := impl.Methods[name]
		if candidate == nil || previous == impl.Name {
			continue
		}
		if method != nil {
			return nil, fmt.Errorf("using implementations %s and %s both supply %s", previous.Name, impl.Name.Name, name)
		}
		method, previous = candidate, impl.Name
	}
	return method, nil
}

func (i *Interpreter) resolveSelectedCallMemberCallable(member *ast.MemberAccessExpression, env *runtime.Environment, receiver runtime.Value, name string, hint ast.TypeExpression) (runtime.Value, runtime.Value, bool, bool, error) {
	if method, err := i.selectedMemberMethod(member, name, env); method != nil || err != nil {
		return method, receiver, true, method != nil, err
	}
	return i.resolveDirectCallMemberCallable(env, receiver, name, hint)
}

func (i *Interpreter) applySelectedBinaryOperator(op string, implementations []runtime.ImplementationNamespaceValue, left, right runtime.Value, env *runtime.Environment) (runtime.Value, bool, error) {
	switch op {
	case "==", "!=":
		for _, dispatch := range equalityInterfaces {
			if method := i.selectedOperatorMethod(implementations, dispatch); method != nil {
				return i.applyCachedEqualityDispatch(op, left, right, equalityDispatchCacheEntry{
					kind: equalityDispatchCacheMethod, dispatch: dispatch, method: method,
				})
			}
		}
	case "<", "<=", ">", ">=":
		for _, dispatch := range orderingInterfaces {
			if method := i.selectedOperatorMethod(implementations, dispatch); method != nil {
				result, err := i.callCallableValue2Mutable(method, unwrapInterfaceValue(left), unwrapInterfaceValue(right), env, nil)
				if err != nil {
					return nil, true, err
				}
				cmp, ok := orderingToCmp(result)
				if !ok {
					return nil, true, fmt.Errorf("comparison '%s' requires Ordering result from %s.%s", op, dispatch.interfaceName, dispatch.methodName)
				}
				return runtime.BoolValue{Val: comparisonOp(op, cmp)}, true, nil
			}
		}
	default:
		if dispatch, ok := operatorInterfaces[op]; ok {
			if method := i.selectedOperatorMethod(implementations, dispatch); method != nil {
				result, err := i.callCallableValue2Mutable(method, unwrapInterfaceValue(left), unwrapInterfaceValue(right), env, nil)
				return result, true, err
			}
		}
	}
	return nil, false, nil
}

func (i *Interpreter) applyUnaryOperatorInScope(op string, expr ast.Expression, operand runtime.Value, env *runtime.Environment) (runtime.Value, error) {
	if implementations := i.selectedImplementations(expr, env); len(implementations) != 0 {
		if dispatch, ok := unaryInterfaces[op]; ok {
			if method := i.selectedOperatorMethod(implementations, dispatch); method != nil {
				actual := bytecodeMaterializeRawValue(unwrapInterfaceValue(operand))
				return i.callCallableValue(method, []runtime.Value{actual}, env, nil)
			}
		}
	}
	return i.applyUnaryOperator(op, operand)
}

func (i *Interpreter) selectedOperatorMethod(implementations []runtime.ImplementationNamespaceValue, dispatch operatorDispatch) runtime.Value {
	// Operators refer to the kernel protocols even when a package defines its
	// own interface with the same short name.
	iface := i.canonicalInterfaceName("able.kernel." + dispatch.interfaceName)
	for _, impl := range implementations {
		if method := impl.Methods[dispatch.methodName]; method != nil &&
			i.interfaceExtendsInterface(impl.InterfaceName.Name, iface, make(map[string]struct{})) {
			return method
		}
	}
	return nil
}
