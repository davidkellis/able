package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// Values keep the implementations chosen at construction (§10.3.6). A struct
// literal of a struct with bounds stores, per type parameter, the
// implementations selected for those bounds where it is written; a method
// called on such a value satisfies those bounds with the stored ones.

// structCaptureBound is one bound of a struct declaration: its type parameter
// (by name and position) and interface.
type structCaptureBound struct {
	param string
	index int
	iface ast.TypeExpression
	name  string
}

func (i *Interpreter) structCaptureBounds(def *ast.StructDefinition) []structCaptureBound {
	if def == nil || len(def.GenericParams) == 0 {
		return nil
	}
	if cached, ok := i.structCaptureBoundCache.Load(def); ok {
		return cached.([]structCaptureBound)
	}
	positions := make(map[string]int, len(def.GenericParams))
	for index, param := range def.GenericParams {
		if param != nil && param.Name != nil {
			positions[param.Name.Name] = index
		}
	}
	var bounds []structCaptureBound
	for _, spec := range collectConstraintSpecs(def.GenericParams, def.WhereClause) {
		subject, ok := spec.subject.(*ast.SimpleTypeExpression)
		if !ok || subject == nil || subject.Name == nil {
			continue
		}
		index, ok := positions[subject.Name.Name]
		info, parsed := parseTypeExpression(spec.ifaceType)
		if !ok || !parsed || info.name == "" {
			continue
		}
		bounds = append(bounds, structCaptureBound{param: subject.Name.Name, index: index, iface: spec.ifaceType, name: info.name})
	}
	actual, _ := i.structCaptureBoundCache.LoadOrStore(def, bounds)
	return actual.([]structCaptureBound)
}

// implementationProvides reports whether impl implements iface or an
// interface that extends it.
func (i *Interpreter) implementationProvides(impl runtime.ImplementationNamespaceValue, iface string) bool {
	if impl.InterfaceName == nil {
		return false
	}
	return i.interfaceExtendsInterface(impl.InterfaceName.Name, iface, make(map[string]struct{}))
}

// captureLiteralImplementations selects the implementations for bounds at a
// literal written at node, whose type arguments the checker inferred. It
// returns nil when every bound uses the implicit implementation.
func (i *Interpreter) captureLiteralImplementations(bounds []structCaptureBound, typeParams int, node ast.Node, env *runtime.Environment) (map[string][]runtime.ImplementationNamespaceValue, error) {
	if len(bounds) == 0 || node == nil || (!i.hasCallImplementationSelections.Load() && !i.hasDesignations.Load()) {
		return nil, nil
	}
	params, args, ok := i.staticLiteralTypeArguments(node, typeParams)
	if !ok {
		return nil, nil
	}
	designations, err := i.resolveDesignationScope(i.designationScopeFor(node), env)
	if err != nil {
		return nil, err
	}
	var captured map[string][]runtime.ImplementationNamespaceValue
	for _, bound := range bounds {
		impl, found, err := i.selectLiteralImplementation(bound, params[bound.index], args[bound.index], designations, env)
		if err != nil {
			return nil, err
		}
		if !found {
			continue
		}
		if captured == nil {
			captured = make(map[string][]runtime.ImplementationNamespaceValue)
		}
		captured[bound.param] = append(captured[bound.param], impl)
	}
	if captured != nil {
		i.hasCallImplementationSelections.Store(true)
		i.hasCapturedImplementations.Store(true)
	}
	return captured, nil
}

func (i *Interpreter) selectLiteralImplementation(bound structCaptureBound, param string, arg ast.TypeExpression, designations []runtime.ImplementationNamespaceValue, env *runtime.Environment) (runtime.ImplementationNamespaceValue, bool, error) {
	if param != "" {
		// A blanket designation in the body hides the parameter's bound; a
		// designation for a concrete type never applies to it (§10.3.5).
		for index := len(designations) - 1; index >= 0; index-- {
			if impl := designations[index]; i.designationIsBlanket(impl) && i.implementationProvides(impl, bound.name) {
				return impl, true, nil
			}
		}
		for _, impl := range env.TypeParameterImplementations(param) {
			if i.implementationProvides(impl, bound.name) {
				return impl, true, nil
			}
		}
		return runtime.ImplementationNamespaceValue{}, false, nil
	}
	if len(designations) == 0 || arg == nil {
		return runtime.ImplementationNamespaceValue{}, false, nil
	}
	subject := resolveRuntimeTypeBindings(arg, env, make(map[string]struct{}))
	subject = canonicalizeTypeExpression(subject, env, i.typeAliases)
	names := make([]*ast.Identifier, len(designations))
	for index, impl := range designations {
		names[index] = impl.Name
	}
	proofs := &usingProofs{
		selected:    designations,
		names:       names,
		used:        make([]bool, len(designations)),
		packageName: i.packageNameForEnvironment(env),
		implicit:    len(designations),
	}
	return i.proveUsingObligation(proofs, subject, bound.iface, 0)
}

// captureStructLiteral records the implementations for a new struct value's
// bounds and, for a kernel hash map, hands its key Hash and Eq to the map.
func (i *Interpreter) captureStructLiteral(inst *runtime.StructInstanceValue, lit *ast.StructLiteral, env *runtime.Environment) error {
	if inst == nil || inst.Definition == nil || inst.Definition.Node == nil {
		return nil
	}
	def := inst.Definition.Node
	captured, err := i.captureLiteralImplementations(i.structCaptureBounds(def), len(def.GenericParams), lit, env)
	if err != nil || captured == nil {
		return err
	}
	inst.Implementations = captured
	return i.captureHashMapKeyImplementations(inst)
}

// captureHashMapKeyImplementations gives the host map behind each kernel
// hash-map handle field the key Hash and Eq the value captured.
func (i *Interpreter) captureHashMapKeyImplementations(inst *runtime.StructInstanceValue) error {
	def := inst.Definition.Node
	for index, field := range def.Fields {
		if field == nil || !isHashMapHandleType(field.FieldType) {
			continue
		}
		var value runtime.Value
		if field.Name != nil && inst.Fields != nil {
			value = inst.Fields[field.Name.Name]
		} else if index < len(inst.Positional) {
			value = inst.Positional[index]
		}
		if value == nil {
			continue
		}
		handle, err := hashMapHandleValue(value)
		if err != nil {
			return err
		}
		state, err := i.hashMapStateForHandle(handle)
		if err != nil {
			return err
		}
		i.setHashMapKeyImplementations(state, inst.Implementations)
	}
	return nil
}

func isHashMapHandleType(expr ast.TypeExpression) bool {
	simple, ok := expr.(*ast.SimpleTypeExpression)
	return ok && simple != nil && simple.Name != nil && simple.Name.Name == "HashMapHandle"
}

func (i *Interpreter) setHashMapKeyImplementations(state *runtime.HashMapValue, captured map[string][]runtime.ImplementationNamespaceValue) {
	for _, impls := range captured {
		for _, impl := range impls {
			if method := impl.Methods["hash"]; method != nil && i.implementationProvides(impl, i.canonicalInterfaceName("able.kernel.Hash")) {
				state.KeyHash = method
			}
			if method := impl.Methods["eq"]; method != nil && i.implementationProvides(impl, i.canonicalInterfaceName("able.kernel.Eq")) {
				state.KeyEq = method
			}
		}
	}
}

// receiverImplementations returns selections for a method called on a value
// with bounds: the method set's type parameters that name the struct's
// parameters take the value's stored implementations for the struct's bounds
// instead of any the call supplied (§10.3.6).
func (i *Interpreter) receiverImplementations(fn *runtime.FunctionValue, decl *ast.FunctionDefinition, args []runtime.Value, selections typeParameterImplementations) typeParameterImplementations {
	if !i.hasCapturedImplementations.Load() || fn == nil || fn.MethodSet == nil {
		return selections
	}
	receiver, ok := resolveMethodSetReceiver(decl, args)
	if !ok {
		return selections
	}
	inst, ok := unwrapInterfaceValue(receiver).(*runtime.StructInstanceValue)
	if !ok || inst == nil || inst.Definition == nil || inst.Definition.Node == nil {
		return selections
	}
	params := receiverTargetParameters(fn.MethodSet, inst.Definition.Node)
	if params == nil {
		return selections
	}
	bounds := i.structCaptureBounds(inst.Definition.Node)
	var updated typeParameterImplementations
	for index, name := range params {
		if name == "" {
			continue
		}
		var structParam string
		var ifaces []string
		for _, bound := range bounds {
			if bound.index == index {
				structParam = bound.param
				ifaces = append(ifaces, bound.name)
			}
		}
		if len(ifaces) == 0 {
			continue
		}
		stored := inst.Implementations[structParam]
		var kept []runtime.ImplementationNamespaceValue
		for _, impl := range selections[name] {
			covered := false
			for _, iface := range ifaces {
				covered = covered || i.implementationProvides(impl, iface)
			}
			if !covered {
				kept = append(kept, impl)
			}
		}
		if len(stored) == 0 && len(kept) == len(selections[name]) {
			continue
		}
		if updated == nil {
			updated = make(typeParameterImplementations, len(selections)+len(params))
			for key, value := range selections {
				updated[key] = value
			}
		}
		updated[name] = append(append([]runtime.ImplementationNamespaceValue(nil), stored...), kept...)
	}
	if updated == nil {
		return selections
	}
	return updated
}

// receiverTargetParameters maps each type parameter of the struct to the
// method set's own type parameter written in that position of its target
// (`methods HashSet T`), or nil when the target is not that struct.
func receiverTargetParameters(methodSet *runtime.MethodSet, def *ast.StructDefinition) []string {
	generic, ok := methodSet.TargetType.(*ast.GenericTypeExpression)
	if !ok || generic == nil || def.ID == nil || len(generic.Arguments) != len(def.GenericParams) {
		return nil
	}
	base, ok := generic.Base.(*ast.SimpleTypeExpression)
	if !ok || base == nil || base.Name == nil || base.Name.Name != def.ID.Name {
		return nil
	}
	names := genericNameSet(methodSet.GenericParams)
	params := make([]string, len(generic.Arguments))
	for index, arg := range generic.Arguments {
		if simple, ok := arg.(*ast.SimpleTypeExpression); ok && simple != nil && simple.Name != nil {
			if _, generic := names[simple.Name.Name]; generic {
				params[index] = simple.Name.Name
			}
		}
	}
	return params
}

// receiverCapturesImplementations reports a call whose receiver stores
// implementations, which inline call paths leave to the full invocation.
func (i *Interpreter) receiverCapturesImplementations(fn *runtime.FunctionValue, receiver runtime.Value) bool {
	if !i.hasCapturedImplementations.Load() || fn == nil || fn.MethodSet == nil {
		return false
	}
	inst, ok := unwrapInterfaceValue(receiver).(*runtime.StructInstanceValue)
	return ok && inst != nil && inst.Implementations != nil
}

func hashMapHandleValue(value runtime.Value) (int64, error) {
	integer, ok := value.(runtime.IntegerValue)
	if !ok {
		return 0, fmt.Errorf("hash map handle must be an integer")
	}
	handle, ok := integer.ToInt64()
	if !ok {
		return 0, fmt.Errorf("hash map handle is out of range")
	}
	return handle, nil
}

// hashMapKeyHash hashes a key with the map's captured Hash, if any.
func (i *Interpreter) hashMapKeyHash(state *runtime.HashMapValue, key runtime.Value) (uint64, error) {
	if state == nil || state.KeyHash == nil {
		return i.HashMapHashValue(key)
	}
	hasher, err := i.newKernelHasher()
	if err != nil {
		return 0, err
	}
	result, err := i.callCallableValue(state.KeyHash, []runtime.Value{unwrapInterfaceValue(key), hasher}, nil, nil)
	if err != nil {
		return 0, err
	}
	if !isVoidOrNil(result) {
		return 0, raiseSignal{value: runtime.ErrorValue{Message: "Hash.hash must return void"}}
	}
	return i.finishKernelHasher(hasher)
}

// hashMapKeysEqualIn compares keys with the map's captured Eq, if any.
func (i *Interpreter) hashMapKeysEqualIn(state *runtime.HashMapValue, a, b runtime.Value) (bool, error) {
	if state == nil || state.KeyEq == nil {
		return i.HashMapKeysEqual(a, b)
	}
	result, err := i.callCallableValue(state.KeyEq, []runtime.Value{unwrapInterfaceValue(a), unwrapInterfaceValue(b)}, nil, nil)
	if err != nil {
		return false, err
	}
	switch value := result.(type) {
	case runtime.BoolValue:
		return value.Val, nil
	case *runtime.BoolValue:
		if value != nil {
			return value.Val, nil
		}
	}
	return false, raiseSignal{value: runtime.ErrorValue{Message: fmt.Sprintf("Eq.eq must return bool (got %s)", result.Kind())}}
}
