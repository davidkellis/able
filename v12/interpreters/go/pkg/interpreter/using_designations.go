package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

type resolvedDesignations struct {
	implementations []runtime.ImplementationNamespaceValue
}

// installDesignationRegions registers a module's `using` regions before it
// is lowered or evaluated. Programs without designations pay nothing later.
func (i *Interpreter) installDesignationRegions(module *ast.Module) {
	if module == nil {
		return
	}
	i.designationMu.Lock()
	defer i.designationMu.Unlock()
	if _, installed := i.designationModules[module]; installed {
		return
	}
	if i.designationModules == nil {
		i.designationModules = make(map[*ast.Module]struct{})
	}
	i.designationModules[module] = struct{}{}
	regions := moduleDesignationRegions(module, i.nodeOrigins)
	if len(regions) == 0 {
		return
	}
	var sets []designationRegions
	if current := i.designationRegionSets.Load(); current != nil {
		sets = append(sets, *current...)
	}
	sets = append(sets, regions)
	i.designationRegionSets.Store(&sets)
	i.hasDesignations.Store(true)
}

// designationScopeFor returns the designations in effect where node is
// written, or nil.
func (i *Interpreter) designationScopeFor(node ast.Node) *designationScope {
	if i == nil || node == nil || !i.hasDesignations.Load() {
		return nil
	}
	sets := i.designationRegionSets.Load()
	if sets == nil {
		return nil
	}
	for _, regions := range *sets {
		if scope := regions[node]; scope != nil {
			return scope
		}
	}
	return nil
}

// resolveDesignationScope resolves a scope's names to implementations,
// innermost first.
func (i *Interpreter) resolveDesignationScope(scope *designationScope, env *runtime.Environment) ([]runtime.ImplementationNamespaceValue, error) {
	if scope == nil {
		return nil, nil
	}
	if cached, ok := i.designationResolved.Load(scope); ok {
		return cached.(*resolvedDesignations).implementations, nil
	}
	outer, err := i.resolveDesignationScope(scope.parent, env)
	var own []runtime.ImplementationNamespaceValue
	if err == nil {
		for _, name := range scope.names {
			if name == nil {
				continue
			}
			impl, ok := designationImplementationValue(env, name.Name)
			if !ok {
				err = fmt.Errorf("using requires a visible named implementation: %s", name.Name)
				break
			}
			own = append(own, impl)
		}
	}
	// Innermost first: for a type several designations of one interface
	// cover, the latest takes effect (§10.3.5, sequence and nesting).
	combined := append(own, outer...)
	if err != nil {
		// A lookup from an environment that cannot see the names (for
		// example while lowering) must not poison later resolutions.
		return nil, err
	}
	actual, _ := i.designationResolved.LoadOrStore(scope, &resolvedDesignations{implementations: combined})
	return actual.(*resolvedDesignations).implementations, nil
}

func designationImplementationValue(env *runtime.Environment, name string) (runtime.ImplementationNamespaceValue, bool) {
	value, _ := lookupQualifiedValue(env, name)
	switch impl := value.(type) {
	case runtime.ImplementationNamespaceValue:
		return impl, impl.MethodSet != nil && impl.InterfaceName != nil
	case *runtime.ImplementationNamespaceValue:
		if impl != nil {
			return *impl, impl.MethodSet != nil && impl.InterfaceName != nil
		}
	}
	return runtime.ImplementationNamespaceValue{}, false
}

// designatedImplementations returns the designations in effect at node whose
// targets cover the runtime type of value. An operand whose checked type is
// a type parameter takes only blanket designations, and an interface value
// keeps the dictionary captured at its upcast.
func (i *Interpreter) designatedImplementations(node ast.Node, operand ast.Expression, value runtime.Value, env *runtime.Environment) ([]runtime.ImplementationNamespaceValue, error) {
	scope := i.designationScopeFor(node)
	if scope == nil {
		return nil, nil
	}
	generic := false
	if operand != nil {
		_, generic = i.checkedTypeParameter(operand)
	}
	switch value.(type) {
	case *runtime.InterfaceValue, runtime.InterfaceValue:
		return nil, nil
	}
	impls, err := i.resolveDesignationScope(scope, env)
	if err != nil || len(impls) == 0 {
		return nil, err
	}
	subject := i.typeExpressionFromValue(bytecodeMaterializeRawValue(value))
	if subject == nil {
		return nil, nil
	}
	var covering []runtime.ImplementationNamespaceValue
	covered := make(map[string]bool)
	for _, impl := range impls {
		// Parametricity (§10.2.5): only a blanket target, which unifies
		// with the type parameter itself, applies to a parameter-typed
		// operand; a concrete target never does, whatever the argument.
		if generic && !i.designationIsBlanket(impl) {
			continue
		}
		if !i.designationCoversType(impl, subject) {
			continue
		}
		// A designation acts for the types it covers, hiding the earlier
		// ones of its interface only for those types.
		name := ""
		if impl.InterfaceName != nil {
			name = i.canonicalInterfaceName(impl.InterfaceName.Name)
		}
		if covered[name] {
			continue
		}
		covered[name] = true
		covering = append(covering, impl)
	}
	if len(covering) == 0 && !generic {
		return i.designatedCompositeImplementations(scope, impls, subject, env)
	}
	return covering, nil
}

// designationIsBlanket reports an implementation whose target is one of its
// own type parameters (`impl<T> Ord for T`).
func (i *Interpreter) designationIsBlanket(impl runtime.ImplementationNamespaceValue) bool {
	target, ok := impl.TargetType.(*ast.SimpleTypeExpression)
	if !ok || target == nil || target.Name == nil {
		return false
	}
	_, generic := i.methodSetConstraintPlan(impl.MethodSet).genericNames[target.Name.Name]
	return generic
}

func (i *Interpreter) designationCoversType(impl runtime.ImplementationNamespaceValue, subject ast.TypeExpression) bool {
	generics := i.methodSetConstraintPlan(impl.MethodSet).genericNames
	return matchTypeExpressionTemplate(impl.TargetType, subject, generics, map[string]ast.TypeExpression{})
}

// designatedMemberMethod returns the method a designation supplies for
// receiver.name(...) written at member, or nil.
func (i *Interpreter) designatedMemberMethod(member *ast.MemberAccessExpression, name string, receiver runtime.Value, env *runtime.Environment) (runtime.Value, error) {
	if member == nil || name == "" || !i.hasDesignations.Load() {
		return nil, nil
	}
	impls, err := i.designatedImplementations(member, member.Object, receiver, env)
	if err != nil || len(impls) == 0 {
		return nil, err
	}
	for _, impl := range impls {
		if method := impl.Methods[name]; method != nil {
			return method, nil
		}
	}
	return nil, nil
}

// applyDesignatedBinaryOperator evaluates a binary operator through the
// implementation designated for its left operand, if any.
func (i *Interpreter) applyDesignatedBinaryOperator(expr *ast.BinaryExpression, left, right runtime.Value, env *runtime.Environment) (runtime.Value, bool, error) {
	if expr == nil || !i.hasDesignations.Load() {
		return nil, false, nil
	}
	impls, err := i.designatedImplementations(expr, expr.Left, left, env)
	if err != nil {
		return nil, true, err
	}
	if len(impls) == 0 {
		return nil, false, nil
	}
	return i.applySelectedBinaryOperator(expr.Operator, impls, left, right, env)
}

// applyDesignatedUnaryOperator evaluates a unary operator through the
// implementation designated for its operand, if any.
func (i *Interpreter) applyDesignatedUnaryOperator(expr *ast.UnaryExpression, operand runtime.Value, env *runtime.Environment) (runtime.Value, bool, error) {
	if expr == nil || !i.hasDesignations.Load() {
		return nil, false, nil
	}
	dispatch, ok := unaryInterfaces[string(expr.Operator)]
	if !ok {
		return nil, false, nil
	}
	impls, err := i.designatedImplementations(expr, expr.Operand, operand, env)
	if err != nil {
		return nil, true, err
	}
	method := i.selectedOperatorMethod(impls, dispatch)
	if method == nil {
		return nil, false, nil
	}
	actual := bytecodeMaterializeRawValue(unwrapInterfaceValue(operand))
	result, err := i.callCallableValue(method, []runtime.Value{actual}, env, nil)
	return result, true, err
}

// literalPatternMatches compares a literal pattern like `subject == literal`
// written at the pattern: through a designated equality, or exactly.
func (i *Interpreter) literalPatternMatches(pattern *ast.LiteralPattern, literal, subject runtime.Value, env *runtime.Environment) (bool, error) {
	if i.hasDesignations.Load() && pattern != nil {
		impls, err := i.designatedImplementations(pattern, nil, subject, env)
		if err != nil {
			return false, err
		}
		for _, dispatch := range equalityInterfaces {
			if method := i.selectedOperatorMethod(impls, dispatch); method != nil {
				result, err := i.callCallableValue2Mutable(method, unwrapInterfaceValue(subject), literal, env, nil)
				if err != nil {
					return false, err
				}
				equal, ok := result.(runtime.BoolValue)
				if !ok {
					return false, fmt.Errorf("%s.eq must return bool", dispatch.interfaceName)
				}
				return equal.Val, nil
			}
		}
	}
	return valuesEqual(adoptFloatPatternLiteral(pattern, literal, subject), subject), nil
}

// adoptFloatPatternLiteral gives an unsuffixed float literal the subject's
// f32 type, as the literal would adopt it in `subject == literal` (§6.1.1).
func adoptFloatPatternLiteral(pattern *ast.LiteralPattern, literal, subject runtime.Value) runtime.Value {
	if pattern == nil {
		return literal
	}
	source, ok := pattern.Literal.(*ast.FloatLiteral)
	if !ok || source.FloatType != nil {
		return literal
	}
	value, ok := literal.(runtime.FloatValue)
	target, isFloat := unwrapInterfaceValue(subject).(runtime.FloatValue)
	if !ok || !isFloat || target.TypeSuffix != runtime.FloatF32 {
		return literal
	}
	return runtime.FloatValue{Val: float64(float32(value.Val)), TypeSuffix: runtime.FloatF32}
}

// resolveDesignatedCallMemberCallable resolves receiver.name(...) written at
// member: a per-call selection first, then a designation, then ordinary
// dispatch.
func (i *Interpreter) resolveDesignatedCallMemberCallable(member *ast.MemberAccessExpression, env *runtime.Environment, receiver runtime.Value, name string, hint ast.TypeExpression) (runtime.Value, runtime.Value, bool, bool, error) {
	if i.hasDesignations.Load() {
		if method, err := i.selectedMemberMethod(member, name, env); method != nil || err != nil {
			return method, receiver, true, method != nil, err
		}
		if method, err := i.designatedMemberMethod(member, name, receiver, env); method != nil || err != nil {
			return method, receiver, true, method != nil, err
		}
	}
	return i.resolveSelectedCallMemberCallable(member, env, receiver, name, hint)
}

// designatedUpcast converts value to an interface value written at node
// using a designated implementation of that interface, if one covers the
// value's type. The dictionary is fixed at this upcast (§10.3.4).
func (i *Interpreter) designatedUpcast(node ast.Node, target ast.TypeExpression, value runtime.Value, env *runtime.Environment) (runtime.Value, bool, error) {
	if node == nil || target == nil || !i.hasDesignations.Load() || i.designationScopeFor(node) == nil {
		return nil, false, nil
	}
	info, ok := parseTypeExpression(target)
	if !ok || info.name == "" {
		return nil, false, nil
	}
	interfaceName := i.canonicalInterfaceName(normalizeKernelAliasName(info.name))
	ifaceDef, ok := i.interfaces[interfaceName]
	if !ok {
		return nil, false, nil
	}
	impls, err := i.designatedImplementations(node, nil, value, env)
	if err != nil {
		return nil, true, err
	}
	for _, impl := range impls {
		if i.canonicalInterfaceName(impl.InterfaceName.Name) != interfaceName {
			continue
		}
		return &runtime.InterfaceValue{
			Interface:     ifaceDef,
			Underlying:    bytecodeMaterializeRawValue(value),
			Methods:       impl.Methods,
			InterfaceArgs: info.typeArgs,
		}, true, nil
	}
	return nil, false, nil
}
