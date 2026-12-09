package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// designatedCallImplementations binds the designations in effect at a call
// to the bounds of its callee, the method set's included, directly or through
// composite proofs (§10.3.5). It returns nil selections when no bound uses a
// designation, so the call proceeds as an ordinary one.
func (i *Interpreter) designatedCallImplementations(fn *runtime.FunctionValue, decl *ast.FunctionDefinition, call *ast.FunctionCall, args []runtime.Value, env *runtime.Environment) (*ast.FunctionCall, typeParameterImplementations, error) {
	if call == nil || decl == nil || !i.hasDesignations.Load() || i.designationScopeFor(call) == nil {
		return call, nil, nil
	}
	if len(decl.GenericParams) == 0 && (fn.MethodSet == nil || len(fn.MethodSet.GenericParams) == 0) {
		return call, nil, nil
	}
	invocation, bindings, err := i.prepareUsingCall(fn, decl, call, args, env)
	if err != nil || bindings == nil {
		return call, nil, err
	}
	i.hasCallImplementationSelections.Store(true)
	return invocation, bindings, nil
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

// addDesignatedProofs appends the designations in effect at call to its
// proofs as implicit selections, after the call's own clause.
func (i *Interpreter) addDesignatedProofs(p *usingProofs, callee *runtime.FunctionValue, call *ast.FunctionCall, env *runtime.Environment, parameterSubjects map[ast.TypeExpression]bool) error {
	if call == nil || !i.hasDesignations.Load() {
		return nil
	}
	impls, err := i.resolveDesignationScope(i.designationScopeFor(call), env)
	if err != nil || len(impls) == 0 {
		return err
	}
	p.names = append([]*ast.Identifier(nil), p.names...)
	count := 0
	for _, impl := range impls {
		// No self-use: a designated implementation's own methods do not
		// prove its prerequisites with itself.
		if callee != nil && impl.MethodSet != nil && impl.MethodSet == callee.MethodSet {
			continue
		}
		count++
		p.selected = append(p.selected, impl)
		p.names = append(p.names, impl.Name)
		p.used = append(p.used, false)
	}
	p.implicit = count
	p.parameterSubjects = parameterSubjects
	return nil
}

// typeParameterArguments marks the call's type arguments that are the
// caller's own type parameters, before they resolve to runtime types.
func (i *Interpreter) typeParameterArguments(args []ast.TypeExpression, env *runtime.Environment) []bool {
	if !i.hasDesignations.Load() {
		return nil
	}
	marks := make([]bool, len(args))
	for index, arg := range args {
		if _, parameter := i.checkedTypeParameter(arg); parameter {
			marks[index] = true
			continue
		}
		simple, ok := arg.(*ast.SimpleTypeExpression)
		if !ok || simple == nil || simple.Name == nil {
			continue
		}
		resolved := resolveRuntimeTypeBindings(arg, env, make(map[string]struct{}))
		marks[index] = resolved != nil && ast.TypeLabel(resolved) != ast.TypeLabel(arg)
	}
	return marks
}

func resolvedTypeParameterArguments(marks []bool, args []ast.TypeExpression) map[ast.TypeExpression]bool {
	var subjects map[ast.TypeExpression]bool
	for index, marked := range marks {
		if marked && index < len(args) && args[index] != nil {
			if subjects == nil {
				subjects = make(map[ast.TypeExpression]bool)
			}
			subjects[args[index]] = true
		}
	}
	return subjects
}

func hasImplementationBindings(bindings typeParameterImplementations) bool {
	for _, impls := range bindings {
		if len(impls) != 0 {
			return true
		}
	}
	return false
}
