package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// designatedCallImplementations binds the designations in effect at a
// generic call to the bounds of the callee's own type parameters whose
// subjects they cover (§10.3.5). It returns nil selections when no bound is
// covered, so the call proceeds as an ordinary one.
func (i *Interpreter) designatedCallImplementations(fn *runtime.FunctionValue, decl *ast.FunctionDefinition, call *ast.FunctionCall, args []runtime.Value, env *runtime.Environment) (*ast.FunctionCall, typeParameterImplementations, error) {
	if call == nil || decl == nil || len(decl.GenericParams) == 0 || !i.hasDesignations.Load() {
		return call, nil, nil
	}
	scope := i.designationScopeFor(call)
	if scope == nil {
		return call, nil, nil
	}
	impls, err := i.resolveDesignationScope(scope, env)
	if err != nil || len(impls) == 0 {
		return call, nil, err
	}
	plan := i.functionCallGenericPlan(decl)
	if plan == nil || len(plan.constraints) == 0 {
		return call, nil, nil
	}
	invocation := *call
	if len(invocation.TypeArguments) == 0 {
		invocation.TypeArguments = i.inferCallTypeArgumentsForArguments(plan, decl, args)
	}
	invocation.TypeArguments = i.resolveSelectedCallTypeArguments(invocation.TypeArguments, env)
	_, methodTypes := usingStaticOwnerTypeArguments(fn, decl, &invocation)
	methodArgs, err := mapTypeArgumentsByNames(plan.namesByIndex, plan.expectedCount, methodTypes, plan.callingCtx)
	if err != nil {
		return call, nil, nil
	}
	var bindings typeParameterImplementations
	for _, bound := range i.addUsingCallBounds(nil, plan.constraints, methodArgs, fn.Closure) {
		if bound.parameter == "" {
			continue
		}
		for _, impl := range impls {
			if _, matches := i.matchUsingImplementation(impl, bound.subject, bound.ifaceType); matches {
				if bindings == nil {
					bindings = make(typeParameterImplementations, plan.expectedCount)
				}
				bindings[bound.parameter] = append(bindings[bound.parameter], impl)
				break
			}
		}
	}
	if bindings == nil {
		return call, nil, nil
	}
	for _, name := range plan.namesByIndex {
		if _, bound := bindings[name]; !bound {
			bindings[name] = nil
		}
	}
	i.hasCallImplementationSelections.Store(true)
	return &invocation, bindings, nil
}

// designatedUsingBound supplies a bound that a per-call `using` clause left
// uncovered from the designations in effect at the call.
func (i *Interpreter) designatedUsingBound(call *ast.FunctionCall, subject, iface ast.TypeExpression, env *runtime.Environment) (runtime.ImplementationNamespaceValue, bool) {
	if !i.hasDesignations.Load() {
		return runtime.ImplementationNamespaceValue{}, false
	}
	impls, err := i.resolveDesignationScope(i.designationScopeFor(call), env)
	if err != nil {
		return runtime.ImplementationNamespaceValue{}, false
	}
	for _, impl := range impls {
		if _, matches := i.matchUsingImplementation(impl, subject, iface); matches {
			return impl, true
		}
	}
	return runtime.ImplementationNamespaceValue{}, false
}

// designatedArgumentUpcasts upcasts arguments passed to interface-typed
// parameters by a call written in a designation region. It returns nil when
// no argument changes.
func (i *Interpreter) designatedArgumentUpcasts(fn *runtime.FunctionValue, decl *ast.FunctionDefinition, call *ast.FunctionCall, args []runtime.Value, env *runtime.Environment) ([]runtime.Value, error) {
	if call == nil || !i.hasDesignations.Load() || i.designationScopeFor(call) == nil {
		return nil, nil
	}
	var updated []runtime.Value
	for index, param := range decl.Params {
		if param == nil || param.ParamType == nil || index >= len(args) {
			continue
		}
		paramType := i.canonicalizeTypeExpressionCached(param.ParamType, fn.Closure, i.typeExpressionReferencesAliasCached(param.ParamType))
		view, handled, err := i.designatedUpcast(call, paramType, args[index], env)
		if err != nil {
			return nil, err
		}
		if !handled {
			continue
		}
		if updated == nil {
			updated = append([]runtime.Value(nil), args...)
		}
		updated[index] = view
	}
	return updated, nil
}
