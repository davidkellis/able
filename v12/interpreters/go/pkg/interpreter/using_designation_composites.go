package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

type compositeDesignationKey struct {
	scope   *designationScope
	subject string
}

// designatedCompositeImplementations proves subject's interfaces among the
// designated ones through implicit implementations whose own obligations use
// the designations (§10.3.5), e.g. Pair Point: Ord through Pair's derived
// implementation with Point: Ord designated. Only proofs that use a
// designation are returned; the others are the ordinary implicit ones.
func (i *Interpreter) designatedCompositeImplementations(scope *designationScope, impls []runtime.ImplementationNamespaceValue, subject ast.TypeExpression, env *runtime.Environment) ([]runtime.ImplementationNamespaceValue, error) {
	info, ok := parseTypeExpression(subject)
	if !ok || len(info.typeArgs) == 0 {
		return nil, nil
	}
	key := compositeDesignationKey{scope: scope, subject: ast.TypeLabel(subject)}
	if cached, ok := i.designationComposites.Load(key); ok {
		return cached.([]runtime.ImplementationNamespaceValue), nil
	}
	proofs := &usingProofs{
		selected:    impls,
		names:       make([]*ast.Identifier, len(impls)),
		used:        make([]bool, len(impls)),
		packageName: i.packageNameForEnvironment(env),
		implicit:    len(impls),
	}
	for index, impl := range impls {
		proofs.names[index] = impl.Name
	}
	seen := make(map[string]bool)
	var composed []runtime.ImplementationNamespaceValue
	for _, impl := range impls {
		if impl.InterfaceName == nil || len(impl.InterfaceArgs) != 0 {
			continue
		}
		name := i.canonicalInterfaceName(impl.InterfaceName.Name)
		if seen[name] {
			continue
		}
		seen[name] = true
		proof, found, err := i.composeUsingImplementation(proofs, subject, ast.Ty(name), 0)
		if err != nil {
			return nil, err
		}
		if found {
			composed = append(composed, proof)
		}
	}
	i.designationComposites.Store(key, composed)
	return composed, nil
}

// designatedInterfaceCall reports `Interface.method(value, ...)` written in
// a designation region.
func (i *Interpreter) designatedInterfaceCall(call *ast.FunctionCall, receiver runtime.Value) bool {
	if call == nil || len(call.Arguments) == 0 || !i.hasDesignations.Load() || i.designationScopeFor(call) == nil {
		return false
	}
	switch receiver.(type) {
	case *runtime.InterfaceDefinitionValue, runtime.InterfaceDefinitionValue:
		return true
	}
	return false
}

// designatedInterfaceCallMethod resolves `Interface.method(value, ...)`
// through the designation in effect for the first argument, or nil.
func (i *Interpreter) designatedInterfaceCallMethod(call *ast.FunctionCall, receiver runtime.Value, name string, args []runtime.Value, env *runtime.Environment) (runtime.Value, error) {
	if len(args) == 0 {
		return nil, nil
	}
	var def *runtime.InterfaceDefinitionValue
	switch value := receiver.(type) {
	case *runtime.InterfaceDefinitionValue:
		def = value
	case runtime.InterfaceDefinitionValue:
		def = &value
	}
	if def == nil {
		return nil, nil
	}
	impls, err := i.designatedImplementations(call, call.Arguments[0], args[0], env)
	if err != nil || len(impls) == 0 {
		return nil, err
	}
	iface := interfaceDefinitionIdentity(def)
	for _, impl := range impls {
		if method := impl.Methods[name]; method != nil && impl.InterfaceName != nil &&
			i.interfaceExtendsInterface(impl.InterfaceName.Name, iface, make(map[string]struct{})) {
			return method, nil
		}
	}
	return nil, nil
}
