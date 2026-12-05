package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// A checked call through a type parameter carries its existing bound
// implementations onwards. A concrete type argument does not use the caller's
// selected implementations, even if its runtime type is the same.
func (i *Interpreter) forwardCallImplementations(decl *ast.FunctionDefinition, call *ast.FunctionCall, env, closure *runtime.Environment) (*ast.FunctionCall, typeParameterImplementations, error) {
	if !i.hasCallImplementationSelections.Load() || call == nil || len(call.TypeArguments) != len(decl.GenericParams) || len(decl.GenericParams) == 0 {
		return call, nil, nil
	}
	var incoming typeParameterImplementations
	plan := i.functionCallGenericPlan(decl)
	for index, argument := range call.TypeArguments {
		name := plan.namesByIndex[index]
		if name == "" {
			continue
		}
		if selected := i.selectedTypeArgumentImplementations(argument, env); len(selected) != 0 {
			if incoming == nil {
				incoming = make(typeParameterImplementations)
			}
			incoming[name] = selected
		}
	}
	if len(incoming) == 0 {
		return call, nil, nil
	}

	invocation := *call
	invocation.TypeArguments = i.resolveSelectedCallTypeArguments(call.TypeArguments, env)
	indexed, err := indexedTypeArgumentsByNames(plan.namesByIndex, plan.expectedCount, invocation.TypeArguments, plan.callingCtx)
	if err != nil {
		return nil, nil, err
	}
	selected := make(typeParameterImplementations)
	var ordinary []constraintSpec
	for _, bound := range plan.constraints {
		subject := substituteTypeParamsWithIndexedArgs(bound.subject, indexed)
		iface := substituteTypeParamsWithIndexedArgs(bound.ifaceType, indexed)
		iface = canonicalizeTypeExpression(iface, closure, i.typeAliases)
		found := false
		if parameter, ok := bound.subject.(*ast.SimpleTypeExpression); ok && parameter.Name != nil {
			for _, impl := range incoming[parameter.Name.Name] {
				if _, matches := i.matchUsingImplementation(impl, subject, iface); matches {
					selected[parameter.Name.Name] = append(selected[parameter.Name.Name], impl)
					found = true
					break
				}
			}
		}
		if !found {
			ordinary = append(ordinary, constraintSpec{subject: subject, ifaceType: iface})
		}
	}
	if len(selected) == 0 {
		return call, nil, nil
	}
	packageName := i.packageNameForEnvironment(env)
	for _, bound := range ordinary {
		if err := i.enforceConstraintSpecSubjectForPackage(bound, bound.subject, packageName); err != nil {
			return nil, nil, err
		}
	}
	for _, name := range plan.namesByIndex {
		if _, found := selected[name]; !found {
			selected[name] = nil
		}
	}
	return &invocation, selected, nil
}

func (i *Interpreter) selectedTypeArgumentImplementations(argument ast.TypeExpression, env *runtime.Environment) []runtime.ImplementationNamespaceValue {
	name, inferred := i.checkedTypeParameter(argument)
	if !inferred {
		if explicit, ok := argument.(*ast.SimpleTypeExpression); ok && explicit.Name != nil {
			name = explicit.Name.Name
		}
	}
	if name == "" {
		return nil
	}
	return env.TypeParameterImplementations(name)
}

func (i *Interpreter) callMayForwardImplementations(call *ast.FunctionCall, env *runtime.Environment) bool {
	if call == nil || len(call.TypeArguments) == 0 || !i.hasCallImplementationSelections.Load() {
		return false
	}
	for _, argument := range call.TypeArguments {
		if len(i.selectedTypeArgumentImplementations(argument, env)) != 0 {
			return true
		}
	}
	return false
}

func (i *Interpreter) resolveSelectedCallTypeArguments(args []ast.TypeExpression, env *runtime.Environment) []ast.TypeExpression {
	resolved := make([]ast.TypeExpression, len(args))
	for index, arg := range args {
		if name, parameter := i.checkedTypeParameter(arg); parameter {
			arg = ast.Ty(name)
		}
		resolved[index] = canonicalizeTypeExpression(resolveRuntimeTypeBindings(arg, env, make(map[string]struct{})), env, i.typeAliases)
	}
	return resolved
}
