package typechecker

import (
	"fmt"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// How near a callable is to a call (spec 9.4 step 3). Nearness only decides
// between callables that are equally specific.
const (
	nearOwn        = iota + 1 // the package defines the name, or imports it by name
	nearMethod                // another inherent method of the receiver's type
	nearInterface             // a method of an interface
	nearBackground            // a function that a wildcard import or the kernel brings
)

// pooledCallable is what the choice between a value's methods and the
// functions in scope needs to know of one of them besides its signature.
type pooledCallable struct {
	near int
	// receiver is the declared type of the first parameter, instance the same
	// for this call; both nil in a call without a receiver.
	receiver, instance Type
	generic            bool // in the owner's type parameters as well
	exact              bool // the receiver is of this type and is not converted
	bounds             []string
	parameter          string // the receiver's type parameter, if that is its type
	interfaces         []string
	supplied           bool // by a bound of F, for a receiver `F X`
}

func (p *pooledCallable) open() bool { return isTypeParameter(p.receiver) }

// checkNamedMember checks the member called memberName of a value. Where a
// method and a function in scope of that name both fit the value, the more
// specific one is meant, and between equals the nearer one (spec 9.4).
func (c *Checker) checkNamedMember(env *Environment, expr *ast.MemberAccessExpression, member memberKey, objectType, wrapType Type, preferMethods bool, diags []Diagnostic) ([]Diagnostic, Type) {
	if method, ok := c.usingMember(env, expr, member.name, objectType); ok {
		return diags, c.finalizeMemberAccessType(expr, wrapType, method)
	}
	functions := c.competingFunctions(env, expr, member.name, objectType, preferMethods)
	if len(c.memberCallUsing) != 0 && c.activeMemberCall == expr {
		if c.usingFunctions == nil {
			c.usingFunctions = map[*ast.MemberAccessExpression][]FunctionType{}
		}
		c.usingFunctions[expr] = functions
	}
	if len(functions) == 0 {
		return c.checkMemberOf(env, expr, member, objectType, wrapType, preferMethods, diags)
	}
	delete(c.methodSelections, expr)
	c.memberFunctionUsed = false
	reported := len(diags)
	diags, typ := c.checkMemberOf(env, expr, member, objectType, wrapType, preferMethods, diags)
	if c.memberFunctionUsed || preferMethods && c.activeMemberCall != expr {
		return diags, typ
	}
	useFunctions := func() Type {
		delete(c.methodSelections, expr)
		if parameter := receiverParameter(objectType); parameter != "" {
			c.noteBoundReceiver(expr, parameter, []string{})
		}
		if len(functions) == 1 {
			return c.finalizeMemberAccessType(expr, wrapType, functions[0])
		}
		return c.finalizeMemberAccessType(expr, wrapType, FunctionOverloadType{Overloads: functions})
	}
	if len(diags) > reported {
		// Several methods are equally specific, or none can be called.
		if functions[0].pooled.near == nearOwn {
			return diags[:reported], useFunctions()
		}
		return diags, typ
	}
	methods := c.pooledMethods(env, expr, member.name, objectType, typ)
	if len(methods) == 0 {
		return diags, typ
	}
	if c.activeMemberCall == expr && c.memberCallArguments >= 0 {
		fits := func(fn FunctionType) bool {
			return isUnknownFunctionSignature(fn) || arityMatches(fn.Params, c.memberCallArguments, hasOptionalLastParam(fn.Params))
		}
		fitting := func(all []FunctionType) []FunctionType {
			return slices.DeleteFunc(slices.Clone(all), func(fn FunctionType) bool { return !fits(fn) })
		}
		fittingMethods, fittingFunctions := fitting(methods), fitting(functions)
		if len(fittingFunctions) == 0 {
			return diags, typ
		}
		if len(fittingMethods) == 0 {
			return diags, useFunctions()
		}
		methods, functions = fittingMethods, fittingFunctions
		if len(methods) == 1 && c.typeUndetermined(objectType) && !slices.ContainsFunc(functions, asksForType) {
			// A later use decides what the value holds, and the method says it.
			// Functions that take every value are less specific than that.
			return diags, typ
		}
	}
	if len(methods) == 1 && len(functions) == 1 && slices.EqualFunc(methods[0].Params, functions[0].Params, sameType) {
		pair := []overloadCandidate{poolCandidate(methods[0]), poolCandidate(functions[0])}
		best, ambiguous := c.selectBestOverload(pair)
		if ambiguous || best.fn.pooled == methods[0].pooled {
			return diags, typ
		}
		return diags, useFunctions()
	}
	if c.activeMemberCall != expr {
		return diags, typ
	}
	delete(c.methodSelections, expr)
	return diags, c.finalizeMemberAccessType(expr, wrapType, FunctionOverloadType{Overloads: append(slices.Clone(methods), functions...)})
}

// asksForType reports a function that does not take values of every type.
func asksForType(fn FunctionType) bool {
	return fn.pooled == nil || !fn.pooled.open() || len(fn.pooled.bounds) != 0 || slices.ContainsFunc(fn.Params, func(param Type) bool { return !isTypeParameter(param) })
}

// receiverParameter names the type parameter that a value's type is, or whose
// containers it is one of (`F X`, spec 7.1.6).
func receiverParameter(object Type) string {
	if applied, ok := object.(AppliedType); ok {
		object = applied.Base
	}
	parameter, _ := object.(TypeParameterType)
	return parameter.ParameterName
}

func poolCandidate(fn FunctionType) overloadCandidate {
	return overloadCandidate{fn: fn, inst: fn, params: fn.Params, isGeneric: len(fn.TypeParams) != 0, specificity: signatureSpecificityScore(fn.Params)}
}

// competingFunctions are the functions in scope called name that take the
// value as their first argument, bound to it. A usable field, a type's name and
// a package leave no choice.
func (c *Checker) competingFunctions(env *Environment, expr *ast.MemberAccessExpression, name string, object Type, preferMethods bool) []FunctionType {
	if name == "" || env == nil || object == nil || isUnknownType(object) || c.isTypeNamespaceReceiver(env, expr) || c.interfaceMemberObjectIsTypeNamespace(env, expr.Object) {
		return nil
	}
	switch object.(type) {
	case PackageType, ImplementationNamespaceType:
		return nil
	}
	free := expr.FreeFunctionName(name)
	declared, ok := env.Lookup(free)
	if !ok {
		return nil
	}
	var all []FunctionType
	switch fn := declared.(type) {
	case FunctionType:
		all = []FunctionType{fn}
	case FunctionOverloadType:
		all = fn.Overloads
	default:
		return nil
	}
	if field, ok := structField(object, name); ok && (!preferMethods || isCallableType(field)) {
		return nil
	}
	parameter, _ := object.(TypeParameterType)
	var functions []FunctionType
	for _, fn := range all {
		if len(fn.Params) == 0 || fn.Definition != nil && c.isInherentMethodDefinition(fn.Definition) {
			continue // methods are found by the receiver
		}
		fn = withUntypedAsGeneric(fn)
		if parameter.ParameterName != "" && !c.parameterReceiverFits(parameter, fn) {
			continue
		}
		bound, ok := c.bindUfcsReceiver(fn, object)
		if !ok || slices.ContainsFunc(functions, func(known FunctionType) bool {
			return known.Definition != nil && known.Definition == fn.Definition
		}) {
			continue
		}
		instance := fn.Params[0]
		if len(fn.TypeParams) != 0 {
			subst := map[string]Type{}
			c.inferTypeArguments(instance, object, subst, nil, -1)
			instance = substituteType(instance, subst)
		}
		bound.pooled = &pooledCallable{near: c.functionNearness(env, free), receiver: fn.Params[0], instance: instance,
			generic: len(fn.TypeParams) != 0, exact: sameReceiver(object, instance), parameter: receiverParameter(object)}
		if bound.pooled.open() {
			bound.pooled.bounds = parameterBounds(fn.Params[0].(TypeParameterType).ParameterName, fn.TypeParams, fn.Where)
		}
		functions = append(functions, bound)
	}
	return functions
}

// withUntypedAsGeneric gives each parameter without a type a type parameter of
// its own: such a function takes values of every type (spec 7.1.1), and is as
// specific as the generic one that says so.
func withUntypedAsGeneric(fn FunctionType) FunctionType {
	if fn.Definition == nil || !slices.ContainsFunc(fn.Definition.Params, untypedFunctionParameter) || len(fn.Definition.Params) != len(fn.Params) {
		return fn
	}
	fn.Params, fn.TypeParams = slices.Clone(fn.Params), slices.Clone(fn.TypeParams)
	for i, param := range fn.Definition.Params {
		if untypedFunctionParameter(param) && (fn.Params[i] == nil || isUnknownType(fn.Params[i])) {
			name := fmt.Sprintf("$argument_%d", i)
			fn.Params[i] = TypeParameterType{ParameterName: name}
			fn.TypeParams = append(fn.TypeParams, GenericParamSpec{Name: name})
		}
	}
	return fn
}

// pooledMethods are the methods that the member access found.
func (c *Checker) pooledMethods(env *Environment, expr *ast.MemberAccessExpression, name string, object, found Type) []FunctionType {
	selection, selected := c.methodSelections[expr]
	c.noteHiddenMethod(expr, object, selection, selected)
	methods := selection.Overloads
	if len(methods) < 2 {
		fn, ok := found.(FunctionType)
		if !ok {
			return nil
		}
		methods = []FunctionType{fn}
	}
	pooled := make([]FunctionType, len(methods))
	for i, method := range methods {
		about := &pooledCallable{near: nearInterface, receiver: object, instance: object, exact: true, generic: len(method.TypeParams) != 0}
		if parameter, ok := object.(TypeParameterType); ok {
			// The bounds supply it: no function is as specific.
			about.receiver, about.parameter = StructType{StructName: parameter.ParameterName}, parameter.ParameterName
			about.interfaces, about.generic = c.boundReceivers[expr.Member].Interfaces, false
		} else if parameter := receiverParameter(object); parameter != "" {
			about.parameter, about.supplied, about.generic = parameter, true, false
			about.interfaces = c.boundReceivers[expr.Member].Interfaces
		} else if selected {
			var parameters []GenericParamSpec
			var where []WhereConstraintSpec
			about.receiver = selection.Target
			if selection.Kind == MethodSelectionMethodSet {
				about.near = c.methodNearness(env, expr.FreeFunctionName(name), method.Definition)
				if spec := c.methodSetOf(method.Definition); spec != nil {
					parameters, where, about.receiver = spec.TypeParams, spec.Where, spec.Target
				}
			} else if selection.spec != nil {
				parameters, where = selection.spec.TypeParams, selection.spec.Where
			}
			about.generic = about.generic || len(parameters) != 0
			if parameter, ok := about.receiver.(TypeParameterType); ok {
				about.bounds = parameterBounds(parameter.ParameterName, parameters, where)
			} else if len(parameters) == 0 {
				about.instance, about.exact = about.receiver, sameReceiver(object, about.receiver)
			}
		}
		method.pooled = about
		pooled[i] = method
	}
	return pooled
}

func (c *Checker) methodSetOf(def *ast.FunctionDefinition) *MethodSetSpec {
	for i := range c.methodSets {
		if spec := &c.methodSets[i]; def != nil && spec.Definition != nil && slices.Contains(spec.Definition.Definitions, def) {
			return spec
		}
	}
	return nil
}

func structField(object Type, name string) (Type, bool) {
	var fields map[string]Type
	switch t := object.(type) {
	case StructType:
		fields = t.Fields
	case StructInstanceType:
		fields = t.Fields
	case AppliedType:
		if base, ok := t.Base.(StructType); ok {
			fields = base.Fields
		}
	}
	field, ok := fields[name]
	return field, ok
}

func sameReceiver(object, parameter Type) bool {
	return typesEquivalentForSignature(object, parameter) || typeAssignable(object, parameter) && typeAssignable(parameter, object)
}

// parameterBounds names the interfaces a type parameter must implement.
func parameterBounds(name string, params []GenericParamSpec, where []WhereConstraintSpec) []string {
	var bounds []string
	add := func(constraints []Type) {
		for _, constraint := range constraints {
			bounds = append(bounds, formatType(constraint))
		}
	}
	for _, param := range params {
		if param.Name == name {
			add(param.Constraints)
		}
	}
	for _, clause := range where {
		if clause.TypeParam == name {
			add(clause.Constraints)
		}
	}
	return bounds
}

// functionNearness places a function called name.
func (c *Checker) functionNearness(env *Environment, name string) int {
	if c.nearNames[name] || c.localName(env, name) {
		return nearOwn
	}
	return nearBackground
}

// methodNearness places a method of a `methods` block. A local function of its
// name hides it as a name, and it is then found by its receiver only.
func (c *Checker) methodNearness(env *Environment, name string, def *ast.FunctionDefinition) int {
	local := c.localName(env, name)
	if def == nil {
		return nearMethod
	}
	if local || c.nearNames[name] {
		bound, _ := env.Lookup(name)
		if fn, ok := bound.(FunctionType); ok && fn.Definition == def {
			return nearOwn
		}
		if group, ok := bound.(FunctionOverloadType); ok && slices.ContainsFunc(group.Overloads, func(fn FunctionType) bool { return fn.Definition == def }) {
			return nearOwn
		}
	}
	if spec := c.methodSetOf(def); !local && spec != nil && spec.Package == "" {
		return nearOwn
	}
	return nearMethod
}

// localName reports a name that a block or function binds, a block's import
// included.
func (c *Checker) localName(env *Environment, name string) bool {
	for scope := env; scope != nil && scope != c.moduleEnv && scope != c.global; scope = scope.parent {
		if _, ok := scope.symbols[name]; ok {
			return true
		}
	}
	return false
}

// namesNearby lists the names that a module declares or imports by name.
func namesNearby(module *ast.Module) map[string]bool {
	names := ast.OwnNames(module)
	for _, imp := range module.Imports {
		if imp == nil {
			continue
		}
		for _, selector := range imp.Selectors {
			switch {
			case selector == nil || selector.Name == nil || selector.Member != nil:
			case selector.Alias != nil && selector.Alias.Name != "":
				names[selector.Alias.Name] = true
			default:
				names[selector.Name.Name] = true
			}
		}
	}
	return names
}

// exactOverConverting reports a candidate for the type of the first argument,
// or of the receiver, beside one that it must be converted for (spec 9.4). A
// bare type parameter is for no type.
func exactOverConverting(exact, other overloadCandidate) bool {
	if !parametersNarrower(exact, other) {
		return false
	}
	a, b := exact.fn.pooled, other.fn.pooled
	if a != nil && b != nil && a.receiver != nil && b.receiver != nil {
		return a.exact && !b.exact && !a.open()
	}
	if len(exact.fn.Params) == 0 || len(other.fn.Params) == 0 || len(exact.inst.Params) == 0 || isTypeParameter(exact.fn.Params[0]) {
		return false
	}
	first, second := exact.inst.Params[0], other.inst.Params[0]
	return !containsUnknownType(first) && !containsUnknownType(second) && !typeAssignable(second, first)
}

// compareReceivers orders two callables of one receiver by the type they
// declare for it: 1 when a's is the more specific.
func compareReceivers(a, b *pooledCallable) int {
	switch {
	case a == nil || b == nil || a.receiver == nil || b.receiver == nil:
		return 0
	case a.supplied != b.supplied:
		return order(a.supplied, b.supplied)
	case a.open() && b.open():
		covers := func(x, y []string) bool {
			return !slices.ContainsFunc(y, func(bound string) bool { return !slices.Contains(x, bound) })
		}
		return order(covers(a.bounds, b.bounds), covers(b.bounds, a.bounds))
	case a.open() != b.open():
		return order(b.open(), a.open())
	case a.generic && b.generic:
		if x, y := overloadTypeSpecificity(a.receiver), overloadTypeSpecificity(b.receiver); x != y {
			return order(x > y, y > x)
		}
	}
	return order(typeAssignable(a.instance, b.instance), typeAssignable(b.instance, a.instance))
}

func order(a, b bool) int {
	switch {
	case a && !b:
		return 1
	case b && !a:
		return -1
	}
	return 0
}

// nearestOverload decides between candidates that are equally specific.
func nearestOverload(candidates []overloadCandidate) (overloadCandidate, bool) {
	best, tied := candidates[0], false
	for _, candidate := range candidates {
		if candidate.fn.pooled == nil {
			return best, true
		}
	}
	for _, candidate := range candidates[1:] {
		switch near := candidate.fn.pooled.near; {
		case near < best.fn.pooled.near:
			best, tied = candidate, false
		case near == best.fn.pooled.near:
			tied = true
		}
	}
	return best, tied
}

// notePooledReceiver tells the compiler which kind of callable the arguments
// chose for a receiver whose type is a type parameter.
func (c *Checker) notePooledReceiver(call *ast.FunctionCall, chosen *pooledCallable) {
	if chosen == nil || chosen.parameter == "" {
		return
	}
	if member, ok := call.Callee.(*ast.MemberAccessExpression); ok {
		interfaces := chosen.interfaces
		if interfaces == nil {
			interfaces = []string{} // a function in scope
		}
		c.noteBoundReceiver(member, chosen.parameter, interfaces)
	}
}
