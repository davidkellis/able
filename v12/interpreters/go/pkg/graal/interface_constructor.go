package graal

import (
	"errors"
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Constructors exist only while substituting an explicit interface self pattern.
// Their applications use the ordinary nominal/kernel translation and proofs.
type selfConstructor struct {
	structure *structTemplate
	union     *unionTemplate
	kernel    kindTag
	prefix    []valType
	arity     int
}

func constructorHole(expr ast.TypeExpression) bool {
	_, wildcard := expr.(*ast.WildcardTypeExpression)
	name, _ := typeNameOf(expr)
	return wildcard || name == "_"
}

func concreteConstructorContext(method ifaceMethod) bool {
	if method.context == nil || method.context.implementation == nil {
		return false
	}
	_, arity := interfaceConstructor(method.owner)
	return arity > 0
}

func validateConstructorFamily(iface *ifaceLayout, self valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	if iface.selfName != "" {
		return nil // A constructor variable is supplied by the implementation.
	}
	pattern := iface.selfPattern.(*ast.GenericTypeExpression)
	var args []valType
	if self.elem != nil {
		args = []valType{*self.elem}
	} else if layout := allStructs[self.class]; layout != nil {
		args = nominalArguments(self, layout)
	} else if layout := allUnions[self.class]; layout != nil {
		args = unionArguments(self, layout)
	}
	if len(args) != len(pattern.Arguments) {
		return fmt.Errorf("interface %s constructor does not match receiver", iface.name)
	}
	structs, ifaces, leave := enterInterfaceTypes(iface, structs, ifaces)
	defer leave()
	bound := interfaceSelfBindings(iface, self, nil)
	applied := *pattern
	applied.Arguments = append([]ast.TypeExpression(nil), pattern.Arguments...)
	for i, arg := range applied.Arguments {
		if constructorHole(arg) {
			name := fmt.Sprintf("$constructor_argument_%d", i)
			bound[name] = args[i]
			applied.Arguments[i] = ast.Ty(name)
		}
	}
	expected, err := resolveTypeEnv(&applied, structs, ifaces, bound)
	if err != nil {
		return err
	}
	if !self.same(expected) {
		return fmt.Errorf("interface %s constructor does not match receiver", iface.name)
	}
	return nil
}

func interfaceConstructor(iface *ifaceLayout) (string, int) {
	if iface == nil {
		return "", 0
	}
	pattern, ok := iface.selfPattern.(*ast.GenericTypeExpression)
	if !ok {
		return "", 0
	}
	name, _ := typeNameOf(pattern.Base)
	count := 0
	for _, arg := range pattern.Arguments {
		if constructorHole(arg) {
			count++
		}
	}
	return name, count
}

func bindSelfConstructor(iface *ifaceLayout, self valType) valType {
	_, arity := interfaceConstructor(iface)
	if arity == 0 || self.kind == kindInterface {
		return self
	}
	constructor := &selfConstructor{arity: arity}
	var args []valType
	switch self.kind {
	case kindArray, kindChannel, kindFuture, kindOption, kindResult:
		constructor.kernel = self.kind
		if self.elem != nil {
			args = []valType{*self.elem}
		}
	case kindStruct:
		if layout := allStructs[self.class]; layout != nil && layout.template != nil {
			constructor.structure = layout.template
			args = nominalArguments(self, layout)
		}
	case kindUnion:
		if layout := allUnions[self.class]; layout != nil && layout.declaration != nil {
			constructor.union = layout.declaration
			args = unionArguments(self, layout)
		}
	}
	if len(args) < arity {
		return self
	}
	constructor.prefix = append([]valType(nil), args[:len(args)-arity]...)
	self.constructor = constructor
	return self
}

func constructorBinding(name string, scopes ...map[string]valType) *selfConstructor {
	for _, scope := range scopes {
		if typ, ok := scope[name]; ok {
			return typ.constructor
		}
	}
	return nil
}

// appliedArguments are the arguments this constructor was applied to when it
// built value, or nil when another constructor did.
func (constructor *selfConstructor) appliedArguments(value valType) []valType {
	var args []valType
	switch {
	case constructor.structure != nil && value.kind == kindStruct:
		if layout := allStructs[value.class]; layout != nil && layout.template == constructor.structure {
			args = nominalArguments(value, layout)
		}
	case constructor.union != nil && value.kind == kindUnion:
		if layout := allUnions[value.class]; layout != nil && layout.declaration == constructor.union {
			args = unionArguments(value, layout)
		}
	case constructor.kernel != kindVoid && value.kind == constructor.kernel && value.elem != nil,
		constructor.structure != nil && constructor.structure.kernelKind == value.kind && value.elem != nil:
		args = []valType{*value.elem}
	}
	if len(args) < constructor.arity {
		return nil
	}
	return args[len(args)-constructor.arity:]
}

func resolveSelfConstructor(expr *ast.GenericTypeExpression, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (result valType, handled bool, err error) {
	name, _ := typeNameOf(expr.Base)
	constructor := subst[name].constructor
	if constructor == nil {
		return valType{}, false, nil
	}
	defer func() {
		if err == nil && result.same(subst[name]) {
			result = mergeTypeEvidence(result, subst[name])
		}
	}()
	if len(expr.Arguments) != constructor.arity {
		return valType{}, true, fmt.Errorf("constructor %s expects %d type arguments", name, constructor.arity)
	}
	args := append([]valType(nil), constructor.prefix...)
	for _, arg := range expr.Arguments {
		typ, err := resolveTypeEnv(arg, structs, ifaces, subst)
		if err != nil {
			return valType{}, true, err
		}
		args = append(args, typ)
	}
	if constructor.structure != nil {
		if typ, ok := templateKernelType(constructor.structure, args); ok {
			return typ, true, nil
		}
		layout, err := instantiateStruct(constructor.structure, args, structs, ifaces)
		if err != nil {
			return valType{}, true, err
		}
		return valType{kind: kindStruct, class: layout.className, arguments: args}, true, nil
	}
	if constructor.union != nil {
		typ, err := instantiateUnion(constructor.union, args, structs, ifaces)
		return typ, true, err
	}
	if len(args) == 1 {
		switch constructor.kernel {
		case kindArray:
			return arrayType(valueType(args[0])), true, nil
		case kindChannel:
			return channelType(valueType(args[0])), true, nil
		case kindFuture:
			return futureType(args[0]), true, nil
		case kindOption, kindResult:
			// `?A` and `!A` carry normalization rules of their own.
			bound := map[string]valType{"$constructor_argument": args[0]}
			argument := ast.TypeExpression(ast.Ty("$constructor_argument"))
			applied := ast.TypeExpression(ast.NewNullableTypeExpression(argument))
			if constructor.kernel == kindResult {
				applied = ast.NewResultTypeExpression(argument)
			}
			typ, err := resolveTypeEnv(applied, structs, ifaces, bound)
			return typ, true, err
		}
	}
	return valType{}, true, fmt.Errorf("constructor %s has no concrete target", name)
}

// The implementation header supplies a constructor, while matching and ordinary
// implementation collection need its fully applied receiver pattern.
func constructorImplementation(impl *ast.ImplementationDefinition, iface *ifaceLayout, structs map[string]*structLayout) (*ast.ImplementationDefinition, error) {
	_, arity := interfaceConstructor(iface)
	if arity == 0 {
		return impl, nil
	}
	if len(impl.InterfaceArgs) < arity {
		return nil, fmt.Errorf("constructor implementation needs %d interface arguments", arity)
	}
	target := impl.TargetType
	if name, ok := typeNameOf(target); ok && structs[name] != nil && structs[name].template == nil && structTemplates[name] == nil {
		return nil, fmt.Errorf("impl %s for %s must match interface self type '%s'", iface.name, name, ast.TypeLabel(iface.selfPattern))
	}
	var args []ast.TypeExpression
	if applied, ok := target.(*ast.GenericTypeExpression); ok {
		target = applied.Base
		args = append(args, applied.Arguments...)
	}
	args = append(args, impl.InterfaceArgs[len(impl.InterfaceArgs)-arity:]...)
	copy := *impl
	copy.TargetType = ast.NewGenericTypeExpression(target, args)
	sourceOrigins[&copy] = sourceFile(impl, "")
	return &copy, nil
}

func constructorWhereTarget(expr ast.TypeExpression, iface *ifaceLayout) bool {
	name, arity := interfaceConstructor(iface)
	if arity == 0 {
		return false
	}
	applied, ok := expr.(*ast.GenericTypeExpression)
	if !ok {
		return false
	}
	base, _ := typeNameOf(applied.Base)
	return (base == name || base == "Self") && len(applied.Arguments) == arity
}

// receiverWhereTarget reports whether a method where-clause constrains the
// receiver's interface bindings: an applied constructor (`C B`) or one of the
// interface's own type parameters or Self (`T: Ord`) not shadowed by a method type
// parameter. Both are known only once the receiver is.
func receiverWhereTarget(expr ast.TypeExpression, iface *ifaceLayout, generics []*ast.GenericParameter) bool {
	if constructorWhereTarget(expr, iface) {
		return true
	}
	name, ok := typeNameOf(expr)
	if !ok || iface == nil {
		return false
	}
	if _, simple := expr.(*ast.SimpleTypeExpression); !simple {
		return false
	}
	for _, parameter := range generics {
		if parameter != nil && parameter.Name != nil && parameter.Name.Name == name {
			return false
		}
	}
	if name == "Self" || name == iface.selfName {
		return true
	}
	parameters := iface.typeParams
	if iface.template != nil {
		parameters = append(append([]string(nil), parameters...), iface.template.typeParams...)
	}
	for _, parameter := range parameters {
		if parameter == name {
			return true
		}
	}
	return false
}

// Applied constructor obligations and constraints on the interface's own type
// parameters depend on the selected receiver and (possibly) the method
// arguments. Defer them until that concrete method is requested.
func ordinaryInterfaceWhere(where []*ast.WhereClauseConstraint, generics []*ast.GenericParameter, iface *ifaceLayout) []*ast.WhereClauseConstraint {
	var ordinary []*ast.WhereClauseConstraint
	for _, clause := range where {
		if clause == nil || !receiverWhereTarget(clause.TypeParam, iface, generics) {
			ordinary = append(ordinary, clause)
		}
	}
	return ordinary
}

// checkConstructorWhere checks the deferred receiver clauses (`C B: Default +
// Extend B`). Names resolve in the interface's scope; the evidence is the
// caller's, where C was chosen (Enumerable lives in able.core.iteration, which
// cannot see `impl Default for Vector T`), falling back to the interface's.
// It returns the implementations only a caller's scope proved, and the type
// parameters they were chosen for: the default body receives the
// implementation chosen at its call (§10.3.4).
func checkConstructorWhere(method ifaceMethod, bound map[string]valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, callers ...typeScope) ([]*ifaceLayout, map[string]valType, error) {
	if method.sig == nil {
		return nil, nil, nil
	}
	var chosen []*ifaceLayout
	var parameters map[string]valType
	for _, clause := range method.sig.WhereClause {
		if clause == nil || !receiverWhereTarget(clause.TypeParam, method.owner, method.sig.GenericParams) {
			continue
		}
		value, err := resolveTypeEnv(clause.TypeParam, structs, ifaces, bound)
		if err != nil {
			return nil, nil, err
		}
		for _, constraint := range clause.Constraints {
			class, err := constraintClass(constraint, structs, ifaces, bound)
			if err != nil {
				return nil, nil, err
			}
			if _, err := bindConstraintDictionaries(value, []string{class}, structs, ifaces); err != nil {
				proven, ok := proveInScopes(value, class, structs, ifaces, callers)
				if !ok {
					if interfaceSelfType(clause.TypeParam, method.owner) {
						return nil, nil, &selfBoundError{err}
					}
					return nil, nil, err
				}
				chosen = append(chosen, proven.dictionaries[len(value.dictionaries):]...)
				value = proven
				if name, ok := typeNameOf(clause.TypeParam); ok {
					if parameters == nil {
						parameters = map[string]valType{}
					}
					parameters[name] = proven
				}
			}
		}
	}
	return chosen, parameters, nil
}

// selfBoundError says a receiver lacks what one method's where clause asks of
// Self (`fn max_of(...) where Self: Ord`). The type still implements the
// interface; it only has no such method.
type selfBoundError struct{ error }

func unmetSelfBound(err error) bool {
	var unmet *selfBoundError
	return errors.As(err, &unmet)
}

func (l *structLayout) noteUnmetMethod(name string, err error) {
	if l.unmetMethods == nil {
		l.unmetMethods = map[string]error{}
	}
	l.unmetMethods[name] = err
}

func proveInScopes(value valType, class string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, scopes []typeScope) (valType, bool) {
	inner := currentTypes()
	defer inner.activate()
	for _, scope := range scopes {
		scope.activate()
		if proven, err := bindConstraintDictionaries(value, []string{class}, structs, ifaces); err == nil {
			return proven, true
		}
	}
	return valType{}, false
}

func constructorObligations(where []*ast.WhereClauseConstraint, parameters []*ast.GenericParameter, owner *ifaceLayout, ambient map[string]valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (map[string]bool, error) {
	variables := map[string]callableShape{}
	for name, value := range ambient {
		copy := value
		variables[name] = callableShape{concrete: &copy}
	}
	for i, parameter := range parameters {
		if parameter != nil && parameter.Name != nil {
			variables[parameter.Name.Name] = callableShape{constructor: fmt.Sprintf("parameter:%d", i)}
		}
	}
	name, arity := interfaceConstructor(owner)
	self := callableShape{constructor: "parameter:constructor", applicationArity: arity, children: make([]callableShape, arity)}
	variables["Self"], variables[name] = self, self
	keys := map[string]bool{}
	for _, clause := range where {
		if clause == nil || !constructorWhereTarget(clause.TypeParam, owner) {
			continue
		}
		for _, constraint := range clause.Constraints {
			if constraint == nil || constraint.InterfaceType == nil {
				return nil, fmt.Errorf("constructor obligation needs an interface")
			}
			var key strings.Builder
			if !appendGenericSchemeShape(&key, typeCallableShape(clause.TypeParam, variables, structs, ifaces, 0)) ||
				!appendGenericSchemeShape(&key, typeCallableShape(constraint.InterfaceType, variables, structs, ifaces, 0)) {
				return nil, fmt.Errorf("constructor obligation is not resolved")
			}
			keys[key.String()] = true
		}
	}
	return keys, nil
}

func constructorImplWhereMatches(fn *ast.FunctionDefinition, method ifaceMethod, ambient map[string]valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	if _, arity := interfaceConstructor(method.owner); arity == 0 || method.sig == nil || fn.Body == method.sig.DefaultImpl {
		return nil
	}
	actual, err := constructorObligations(fn.WhereClause, fn.GenericParams, method.owner, ambient, structs, ifaces)
	if err != nil {
		return err
	}
	declarations, interfaces, leave := enterInterfaceTypes(method.owner, structs, ifaces)
	defer leave()
	expected, err := constructorObligations(method.sig.WhereClause, method.sig.GenericParams, method.owner, method.ifaceSubst, declarations, interfaces)
	if err != nil {
		return err
	}
	for key := range actual {
		if !expected[key] {
			return fmt.Errorf("constructor where clause does not match the interface")
		}
	}
	return nil
}
