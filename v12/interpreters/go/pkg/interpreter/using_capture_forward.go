package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// methodSetUsingConstraints returns a method set's bounds together with the
// bounds its target struct implies for the parameters it names
// (`methods HashMap K V` implies `K: Hash + Eq`), as the checker does.
func (i *Interpreter) methodSetUsingConstraints(methodSet *runtime.MethodSet, env *runtime.Environment) []constraintSpec {
	if methodSet == nil {
		return nil
	}
	if cached, ok := i.methodSetImpliedConstraintCache.Load(methodSet); ok {
		return cached.([]constraintSpec)
	}
	constraints := append([]constraintSpec(nil), i.methodSetConstraintPlan(methodSet).constraints...)
	if def := i.methodSetTargetStruct(methodSet, env); def != nil {
		generic, _ := methodSet.TargetType.(*ast.GenericTypeExpression)
		for _, bound := range i.structCaptureBounds(def) {
			if generic == nil || bound.index >= len(generic.Arguments) {
				continue
			}
			spec := constraintSpec{subject: generic.Arguments[bound.index], ifaceType: bound.iface}
			duplicate := false
			for _, existing := range constraints {
				duplicate = duplicate || (typeExpressionsEqual(existing.subject, spec.subject) && typeExpressionsEqual(existing.ifaceType, spec.ifaceType))
			}
			if !duplicate {
				constraints = append(constraints, spec)
			}
		}
	}
	actual, _ := i.methodSetImpliedConstraintCache.LoadOrStore(methodSet, constraints)
	return actual.([]constraintSpec)
}

func (i *Interpreter) methodSetTargetStruct(methodSet *runtime.MethodSet, env *runtime.Environment) *ast.StructDefinition {
	generic, ok := methodSet.TargetType.(*ast.GenericTypeExpression)
	if !ok || generic == nil || env == nil {
		return nil
	}
	base, ok := generic.Base.(*ast.SimpleTypeExpression)
	if !ok || base == nil || base.Name == nil {
		return nil
	}
	def, ok := env.StructDefinition(base.Name.Name)
	if !ok || def == nil || def.Node == nil || len(def.Node.GenericParams) != len(generic.Arguments) {
		return nil
	}
	return def.Node
}

// forwardOwnerImplementations carries the caller's selections for its type
// parameters into a static method call through the method set's parameters
// (`HashMap.new()` inside `HashSet.new()` built with `using`).
func (i *Interpreter) forwardOwnerImplementations(fn *runtime.FunctionValue, decl *ast.FunctionDefinition, call *ast.FunctionCall, env *runtime.Environment) (*ast.FunctionCall, typeParameterImplementations, error) {
	if !i.hasCallImplementationSelections.Load() || call == nil || len(call.Using) != 0 || fn == nil || !fn.TypeQualified || fn.MethodSet == nil || len(fn.MethodSet.GenericParams) == 0 {
		return call, nil, nil
	}
	ownerArgs, methodArgs := usingStaticOwnerTypeArguments(fn, decl, call)
	if len(ownerArgs) == 0 {
		return call, nil, nil
	}
	plan := i.functionCallGenericPlan(decl)
	ownerNames := buildGenericParamNamesByIndex(fn.MethodSet.GenericParams)
	var incoming typeParameterImplementations
	note := func(name string, arg ast.TypeExpression) {
		if name == "" {
			return
		}
		if selected := i.selectedTypeArgumentImplementations(arg, env); len(selected) != 0 {
			if incoming == nil {
				incoming = make(typeParameterImplementations)
			}
			incoming[name] = selected
		}
	}
	for index, arg := range ownerArgs {
		if index < len(ownerNames) {
			note(ownerNames[index], arg)
		}
	}
	for index, arg := range methodArgs {
		if index < len(plan.namesByIndex) {
			note(plan.namesByIndex[index], arg)
		}
	}
	if len(incoming) == 0 {
		return call, nil, nil
	}
	selected := make(typeParameterImplementations)
	constraints := append(append([]constraintSpec(nil), i.methodSetUsingConstraints(fn.MethodSet, fn.Closure)...), plan.constraints...)
	for _, bound := range constraints {
		subject, ok := bound.subject.(*ast.SimpleTypeExpression)
		info, parsed := parseTypeExpression(bound.ifaceType)
		if !ok || subject == nil || subject.Name == nil || !parsed {
			continue
		}
		name := subject.Name.Name
		for _, impl := range incoming[name] {
			if !i.implementationProvides(impl, info.name) {
				continue
			}
			present := false
			for _, existing := range selected[name] {
				present = present || existing.Name == impl.Name
			}
			if !present {
				selected[name] = append(selected[name], impl)
			}
			break
		}
	}
	if len(selected) == 0 {
		return call, nil, nil
	}
	for _, name := range append(append([]string(nil), ownerNames...), plan.namesByIndex...) {
		if _, found := selected[name]; !found && name != "" {
			selected[name] = nil
		}
	}
	invocation := *call
	invocation.TypeArguments = i.resolveSelectedCallTypeArguments(call.TypeArguments, env)
	return &invocation, selected, nil
}
