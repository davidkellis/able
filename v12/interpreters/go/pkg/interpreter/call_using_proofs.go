package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

const maxUsingProofDepth = 32

// usingProofs proves one call's obligations with its listed implementations.
type usingProofs struct {
	selected    []runtime.ImplementationNamespaceValue
	names       []*ast.Identifier
	used        []bool
	packageName string
	// implicit counts the trailing entries of selected that are lexical
	// designations (§10.3.5) rather than the call's own clause. They never
	// conflict with the clause, which takes precedence, and a parameter-typed
	// subject takes only blanket ones.
	implicit          int
	parameterSubjects map[ast.TypeExpression]bool
}

// proveUsingObligation returns the implementation for subject: iface when a
// listed implementation supplies it, directly or through an obligation needed
// to prove it (spec 10.3.5). found is false when the implicit proof applies.
func (i *Interpreter) proveUsingObligation(p *usingProofs, subject, iface ast.TypeExpression, depth int) (runtime.ImplementationNamespaceValue, bool, error) {
	chosen := -1
	var implementationArgs map[string]ast.TypeExpression
	for index, impl := range p.selected {
		if index >= len(p.selected)-p.implicit && (chosen >= 0 || p.parameterSubjects[subject] && !i.designationIsBlanket(impl)) {
			continue
		}
		args, matches := i.matchUsingImplementation(impl, subject, iface)
		if !matches {
			continue
		}
		if chosen >= 0 {
			return runtime.ImplementationNamespaceValue{}, false, fmt.Errorf("using implementations %s and %s both match %s: %s", p.names[chosen].Name, p.names[index].Name, ast.TypeLabel(subject), ast.TypeLabel(iface))
		}
		chosen, implementationArgs = index, args
	}
	if chosen < 0 {
		return i.composeUsingImplementation(p, subject, iface, depth)
	}
	impl := p.selected[chosen]
	// A named implementation cannot satisfy its own prerequisites.
	for _, requirement := range i.methodSetConstraintPlan(impl.MethodSet).constraints {
		subject := substituteTypeParamsWithMap(requirement.subject, implementationArgs)
		requirement.ifaceType = substituteTypeParamsWithMap(requirement.ifaceType, implementationArgs)
		if err := i.enforceConstraintSpecSubjectForPackage(requirement, subject, p.packageName); err != nil {
			return runtime.ImplementationNamespaceValue{}, false, err
		}
	}
	p.used[chosen] = true
	return impl, true, nil
}

// composeUsingImplementation proves subject: iface with the implicit
// implementation whose own obligations use listed implementations. The result
// is that implementation with the selections bound to its type parameters.
func (i *Interpreter) composeUsingImplementation(p *usingProofs, subject, iface ast.TypeExpression, depth int) (runtime.ImplementationNamespaceValue, bool, error) {
	info, ok := parseTypeExpression(subject)
	bound, boundOK := parseTypeExpression(iface)
	if !ok || !boundOK || info.name == "" || len(info.typeArgs) == 0 || depth >= maxUsingProofDepth {
		return runtime.ImplementationNamespaceValue{}, false, nil
	}
	type entryProof struct {
		bindings typeParameterImplementations
		used     []bool
	}
	proofs := make(map[*implEntry]entryProof)
	check := func(entry *implEntry, constraints []constraintSpec, args map[string]ast.TypeExpression) error {
		outer := p.used
		p.used = make([]bool, len(outer))
		defer func() { p.used = outer }()
		var bindings typeParameterImplementations
		for _, spec := range constraints {
			requirement := constraintSpec{
				subject:   substituteTypeParamsWithMap(spec.subject, args),
				ifaceType: substituteTypeParamsWithMap(spec.ifaceType, args),
			}
			if name, ok := spec.subject.(*ast.SimpleTypeExpression); ok && name.Name != nil && args[name.Name.Name] != nil {
				impl, found, err := i.proveUsingObligation(p, requirement.subject, requirement.ifaceType, depth+1)
				if err != nil {
					return err
				}
				if found {
					if bindings == nil {
						bindings = make(typeParameterImplementations)
					}
					bindings[name.Name.Name] = append(bindings[name.Name.Name], impl)
					continue
				}
			}
			if err := i.enforceConstraintSpecSubjectForPackage(requirement, requirement.subject, p.packageName); err != nil {
				return err
			}
		}
		if bindings != nil {
			proofs[entry] = entryProof{bindings: bindings, used: p.used}
		}
		return nil
	}
	candidates, err := i.collectImplCandidatesWith(info, i.canonicalInterfaceName(bound.name), "", bound.typeArgs, p.packageName, check)
	if len(candidates) == 0 {
		return runtime.ImplementationNamespaceValue{}, false, err
	}
	best, _ := i.selectBestCandidate(candidates)
	if best == nil {
		return runtime.ImplementationNamespaceValue{}, false, nil
	}
	proof, ok := proofs[best.entry]
	if !ok {
		return runtime.ImplementationNamespaceValue{}, false, nil
	}
	for index, used := range proof.used {
		p.used[index] = p.used[index] || used
	}
	return implementationWithSelections(best.entry, proof.bindings), true, nil
}

// implementationWithSelections gives an implicit implementation's methods the
// selections for its own type parameters, so dispatch reached through a
// selected bound sees them while ordinary dispatch does not.
func implementationWithSelections(entry *implEntry, bindings typeParameterImplementations) runtime.ImplementationNamespaceValue {
	var methodSet *runtime.MethodSet
	wrap := func(fn *runtime.FunctionValue) *runtime.FunctionValue {
		if fn == nil {
			return nil
		}
		if methodSet == nil {
			methodSet = fn.MethodSet
		}
		closure := runtime.NewEnvironment(fn.Closure)
		closure.SetTypeParameterImplementations(bindings)
		return &runtime.FunctionValue{
			Declaration:      fn.Declaration,
			Closure:          closure,
			MethodPriority:   fn.MethodPriority,
			TypeQualified:    fn.TypeQualified,
			InterfaceDefault: fn.InterfaceDefault,
			MethodSet:        fn.MethodSet,
			Bytecode:         fn.Bytecode,
		}
	}
	methods := make(map[string]runtime.Value, len(entry.methods))
	for name, method := range entry.methods {
		switch fn := method.(type) {
		case *runtime.FunctionValue:
			methods[name] = wrap(fn)
		case *runtime.FunctionOverloadValue:
			overloads := make([]*runtime.FunctionValue, len(fn.Overloads))
			for index, overload := range fn.Overloads {
				overloads[index] = wrap(overload)
			}
			methods[name] = &runtime.FunctionOverloadValue{Overloads: overloads}
		default:
			methods[name] = method
		}
	}
	if methodSet == nil {
		methodSet = &runtime.MethodSet{TargetType: entry.definition.TargetType, GenericParams: entry.genericParams, WhereClause: entry.whereClause}
	}
	name := ast.ID(entry.interfaceName)
	return runtime.ImplementationNamespaceValue{
		Name:          name,
		InterfaceName: name,
		InterfaceArgs: entry.definition.InterfaceArgs,
		TargetType:    entry.definition.TargetType,
		Methods:       methods,
		MethodSet:     methodSet,
	}
}

// selectedInterfaceCallMethod resolves `Interface.method(value, ...)` through
// the selections of the first argument's type parameter.
func (i *Interpreter) selectedInterfaceCallMethod(call *ast.FunctionCall, receiver runtime.Value, name string, env *runtime.Environment) (runtime.Value, error) {
	if call == nil || len(call.Arguments) == 0 || !i.hasCallImplementationSelections.Load() {
		return nil, nil
	}
	var def *runtime.InterfaceDefinitionValue
	switch value := receiver.(type) {
	case *runtime.InterfaceDefinitionValue:
		def = value
	case runtime.InterfaceDefinitionValue:
		def = &value
	default:
		return nil, nil
	}
	implementations := i.selectedImplementations(call.Arguments[0], env)
	if len(implementations) == 0 {
		return nil, nil
	}
	iface := interfaceDefinitionIdentity(def)
	var method runtime.Value
	var previous *ast.Identifier
	for _, impl := range implementations {
		candidate := impl.Methods[name]
		if candidate == nil || previous == impl.Name || !i.interfaceExtendsInterface(impl.InterfaceName.Name, iface, make(map[string]struct{})) {
			continue
		}
		if method != nil {
			return nil, fmt.Errorf("using implementations %s and %s both supply %s", previous.Name, impl.Name.Name, name)
		}
		method, previous = candidate, impl.Name
	}
	return method, nil
}
