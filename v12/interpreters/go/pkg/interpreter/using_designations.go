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

// resolveDesignationScope resolves a scope's names to implementations. A
// later designation hides the earlier ones of the same interface whose
// targets overlap its own.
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
	var combined []runtime.ImplementationNamespaceValue
	if err == nil {
		for _, previous := range outer {
			hidden := false
			for _, impl := range own {
				if i.implementationsOverlap(previous, impl) {
					hidden = true
					break
				}
			}
			if !hidden {
				combined = append(combined, previous)
			}
		}
		combined = append(combined, own...)
	}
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

func (i *Interpreter) implementationsOverlap(a, b runtime.ImplementationNamespaceValue) bool {
	if a.InterfaceName == nil || b.InterfaceName == nil ||
		i.canonicalInterfaceName(a.InterfaceName.Name) != i.canonicalInterfaceName(b.InterfaceName.Name) {
		return false
	}
	if a.MethodSet == b.MethodSet {
		return true
	}
	aGenerics := i.methodSetConstraintPlan(a.MethodSet).genericNames
	bGenerics := i.methodSetConstraintPlan(b.MethodSet).genericNames
	return matchTypeExpressionTemplate(a.TargetType, b.TargetType, aGenerics, map[string]ast.TypeExpression{}) ||
		matchTypeExpressionTemplate(b.TargetType, a.TargetType, bGenerics, map[string]ast.TypeExpression{})
}

// designatedImplementations returns the designations in effect at node whose
// targets cover the runtime type of value. An operand whose checked type is
// a type parameter uses the implementations bound to that parameter instead,
// and an interface value keeps the dictionary captured at its upcast.
func (i *Interpreter) designatedImplementations(node ast.Node, operand ast.Expression, value runtime.Value, env *runtime.Environment) ([]runtime.ImplementationNamespaceValue, error) {
	scope := i.designationScopeFor(node)
	if scope == nil {
		return nil, nil
	}
	if operand != nil {
		if _, generic := i.checkedTypeParameter(operand); generic {
			return nil, nil
		}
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
	for _, impl := range impls {
		if i.designationCoversType(impl, subject) {
			covering = append(covering, impl)
		}
	}
	return covering, nil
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
	return valuesEqual(literal, subject), nil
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
