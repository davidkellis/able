package graal

import (
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// A constructor parameter (`F` in `fn add_one(x: F i32) -> F i32 where F:
// Functor`, spec 7.1.6) is bound to a selfConstructor, as the self pattern of
// an interface for constructors is: Array, or HashMap with its first argument.
// A function is compiled once for each constructor, and `F i32` is then the
// ordinary type Array i32. Its binding has the kind kindConstructor, which no
// value has.

// constructorScope is where a call chose the constructor. The body has the
// implementations of the bounds from there (§10.3.4, §13.5).
type constructorScope struct {
	bounds   []string // declarations of the interfaces, with their bases
	globals  *globalScope
	evidence receivedEvidence // of the calling body
	choice   string           // part of the specialization's key
}

func constructorBinder(constructor *selfConstructor) valType {
	return valType{kind: kindConstructor, class: constructor.label(), constructor: constructor}
}

func (constructor *selfConstructor) label() string {
	var name string
	switch {
	case constructor.structure != nil:
		name = constructor.structure.prefix + constructor.structure.name
	case constructor.union != nil:
		name = constructor.union.prefix + constructor.union.name
	case constructor.iface != nil:
		name = constructor.iface.idPrefix + constructor.iface.name
	default:
		name = kernelConstructorNames[constructor.kernel]
	}
	for _, argument := range constructor.prefix {
		name += "_" + typeKey(argument)
	}
	return name + "_of" + strings.Repeat("_", constructor.arity) + constructor.namedKey()
}

var kernelConstructorNames = map[kindTag]string{kindArray: "Array", kindChannel: "Channel", kindFuture: "Future", kindOption: "Option", kindResult: "Result"}

// divideConstructor splits a type into the constructor and the types that fill
// its open places (typechecker.DivideArguments).
func divideConstructor(value valType, places int) (*selfConstructor, []valType, bool) {
	constructor := &selfConstructor{arity: places}
	var args []valType
	switch value.kind {
	case kindArray, kindChannel, kindFuture, kindOption, kindResult:
		constructor.kernel = value.kind
		if value.elem != nil {
			args = []valType{*value.elem}
		}
	case kindStruct:
		if layout := allStructs[value.class]; layout != nil && layout.template != nil {
			constructor.structure = layout.template
			args = nominalArguments(value, layout)
		}
	case kindUnion:
		if layout := allUnions[value.class]; layout != nil && layout.declaration != nil {
			constructor.union = layout.declaration
			args = unionArguments(value, layout)
		}
	case kindInterface:
		if layout := allIfaces[value.class]; layout != nil && layout.template != nil {
			constructor.iface = layout.template
			args = interfaceArguments(value, layout)
		}
	}
	fixed, open, ok := typechecker.DivideArguments(args, places)
	constructor.prefix = slices.Clone(fixed)
	return constructor, open, ok
}

// bindConstructorParameter binds an unbound constructor parameter by the type
// that stands where the signature has an application of it.
func bindConstructorParameter(name string, got valType, places int, bound map[string]valType) []valType {
	if got.kind == kindOption || got.kind == kindResult {
		return nil // `?T` and `!T` match no constructor parameter
	}
	got = wholeUnionMember(got)
	constructor, open, ok := divideConstructor(got, places)
	if !ok {
		return nil
	}
	constructor.named = namedConstructorTemplates(got)
	bound[name] = constructorBinder(constructor)
	return open
}

// noOpenPlace is an argument that does not say what a constructor parameter is.
// The type expected of the call may: `m: Maybe i32 := add_one(Nothing {})`.
type noOpenPlace struct {
	value   valType
	pattern ast.TypeExpression
}

func (e *noOpenPlace) Error() string {
	return fmt.Sprintf("%s has no open place for `%s`", e.value, ast.TypeLabel(e.pattern))
}

// wholeUnionMember is the named union among the members of an unnamed one that
// holds the others, as the checker's wholeUnion.
func wholeUnionMember(value valType) valType {
	if layout := allUnions[value.class]; value.kind != kindUnion || layout == nil || layout.declaration != nil {
		return value
	}
	members := append(slices.Clone(value.groups), value.variants...)
	for _, whole := range value.groups {
		if whole.kind == kindUnion && !slices.ContainsFunc(members, func(member valType) bool { return !assignableType(member, whole, allStructs) }) {
			return whole
		}
	}
	return value
}

// settleConstructorParameters completes the places of a declaration's
// parameters and takes the bounds of constructor parameters out of its bounds,
// which are for types. The rest of the compiler meets only the latter.
func settleConstructorParameters(params []*ast.GenericParameter, signature []ast.TypeExpression, where []*ast.WhereClauseConstraint, ifaces map[string]*ifaceLayout) []*ast.WhereClauseConstraint {
	if len(params) == 0 {
		return where
	}
	ast.ShowConstructorPlaces(params, signature, where, func(bound ast.TypeExpression) int {
		iface, written := boundInterface(bound, ifaces)
		if _, places := interfaceConstructor(iface); places != 0 && len(written) == len(iface.typeParams)-places {
			return places
		}
		return 0
	})
	settled := map[string]*ast.GenericParameter{}
	for _, param := range params {
		if param != nil && param.Places != 0 {
			settled[param.Name.Name] = param
			param.ConstructorBounds = append(param.ConstructorBounds, param.Constraints...)
			param.Constraints = nil
		}
	}
	if len(settled) == 0 {
		return where
	}
	var rest []*ast.WhereClauseConstraint
	for _, clause := range where {
		if clause != nil {
			if name, simple := typeNameOf(clause.TypeParam); simple && settled[name] != nil {
				settled[name].ConstructorBounds = append(settled[name].ConstructorBounds, clause.Constraints...)
				continue
			}
		}
		rest = append(rest, clause)
	}
	return rest
}

func settleFunctionConstructors(fn *ast.FunctionDefinition, ifaces map[string]*ifaceLayout) {
	fn.WhereClause = settleConstructorParameters(fn.GenericParams, ast.SignatureTypes(fn.Params, fn.ReturnType), fn.WhereClause, ifaces)
}

func boundInterface(bound ast.TypeExpression, ifaces map[string]*ifaceLayout) (*ifaceLayout, []ast.TypeExpression) {
	var written []ast.TypeExpression
	if applied, ok := bound.(*ast.GenericTypeExpression); ok {
		bound, written = applied.Base, applied.Arguments
	}
	name, _ := typeNameOf(bound)
	return ifaces[name], written
}

// resolveTypeArgument resolves a type argument written at a call. One with open
// places is for a constructor parameter: `Array`, `HashMap String`, `HashMap
// String _`, an alias of one, or a constructor parameter of the caller.
func resolveTypeArgument(expr ast.TypeExpression, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (valType, error) {
	base, written := expr, []ast.TypeExpression(nil)
	if applied, ok := expr.(*ast.GenericTypeExpression); ok {
		base, written = applied.Base, slices.Clone(applied.Arguments)
	}
	for len(written) != 0 && constructorHole(written[len(written)-1]) {
		written = written[:len(written)-1]
	}
	name, ok := typeNameOf(base)
	if !ok {
		return resolveTypeEnv(expr, structs, ifaces, subst)
	}
	if target, ok := typeAliases[name].(*ast.GenericTypeExpression); ok && subst[name].kind == kindVoid && len(written) == 0 && slices.ContainsFunc(target.Arguments, constructorHole) {
		return resolveTypeArgument(target, structs, ifaces, subst)
	}
	open := declaredPlaces(name, ifaces, subst) - len(written)
	if open <= 0 {
		return resolveTypeEnv(expr, structs, ifaces, subst)
	}
	// The places are filled with a type for the time of the division.
	for range open {
		written = append(written, ast.Ty("i32"))
	}
	structBoundCheck++
	value, err := resolveTypeEnv(ast.NewGenericTypeExpression(base, written), structs, ifaces, subst)
	structBoundCheck--
	if err != nil {
		return valType{}, err
	}
	constructor, _, ok := divideConstructor(value, open)
	if !ok {
		return valType{}, fmt.Errorf("%s is no constructor", ast.TypeLabel(expr))
	}
	return constructorBinder(constructor), nil
}

func (g *gen) typeArgument(expr ast.TypeExpression) (valType, error) {
	return resolveTypeArgument(expr, g.structs, g.ifaces, g.subst)
}

// declaredPlaces is the number of arguments that a name takes in types.
func declaredPlaces(name string, ifaces map[string]*ifaceLayout, subst map[string]valType) int {
	if typ, bound := subst[name]; bound {
		if typ.kind == kindConstructor {
			return typ.constructor.arity
		}
		return 0
	}
	if template := structTemplates[name]; template != nil {
		return len(template.typeParams)
	}
	if template := unionTemplates[name]; template != nil {
		return len(template.params)
	}
	if template := aliasTemplates[name]; template != nil {
		return len(template.params)
	}
	if iface := ifaces[name]; iface != nil && iface.template == nil {
		return len(iface.typeParams)
	}
	switch name {
	case "Array", "Channel", "Future", "Iterator":
		return 1
	}
	return 0
}

// scopeConstructors notes in the bindings of params where the call chose each
// constructor, and with which implementations.
func (call *constructorCall) scopeConstructors(bound map[string]valType) error {
	structs, ifaces := call.structs, call.ifaces
	for _, param := range call.params {
		if param == nil || param.Name == nil || param.Places == 0 {
			continue
		}
		value := bound[param.Name.Name]
		if value.kind != kindConstructor {
			continue
		}
		constructor := *value.constructor
		scope := &constructorScope{globals: call.caller, evidence: call.evidence}
		constructor.bounds, constructor.scope = nil, nil
		for _, clause := range param.ConstructorBounds {
			iface, written := boundInterface(clause.InterfaceType, ifaces)
			if iface == nil {
				continue
			}
			args := make([]valType, len(written))
			for i, arg := range written {
				typ, err := resolveTypeEnv(arg, structs, ifaces, bound)
				if err != nil {
					return err
				}
				args[i] = typ
			}
			if err := constructor.addBound(iface, args); err != nil {
				return err
			}
		}
		for _, bound := range constructor.bounds {
			scope.bounds = append(scope.bounds, bound.iface.declaration)
		}
		own := constructor.visibleImplementations(scope.bounds, call.site, receivedEvidence{})
		chosen := constructor.visibleImplementations(scope.bounds, call.caller, call.evidence)
		if own != chosen {
			digest := sha256.Sum256([]byte(chosen))
			scope.choice = fmt.Sprintf("_%x", digest[:8])
			constructor.scope = scope
		}
		if err := call.proveLoadedBounds(param.Name.Name, &constructor, bound); err != nil {
			return err
		}
		if err := call.selectNamed(param.Name.Name, &constructor, bound); err != nil {
			return err
		}
		bound[param.Name.Name] = constructorBinder(&constructor)
	}
	return nil
}

// addBound adds an interface for constructors, with the arguments before its
// open places, and its bases.
func (constructor *selfConstructor) addBound(iface *ifaceLayout, args []valType) error {
	if iface.template != nil {
		iface = iface.template
	}
	if slices.ContainsFunc(constructor.bounds, func(bound constructorBound) bool { return bound.iface == iface }) {
		return nil
	}
	constructor.bounds = append(constructor.bounds, constructorBound{iface, args})
	env := map[string]valType{}
	for i, arg := range args {
		if i < len(iface.typeParams) {
			env[iface.typeParams[i]] = arg
		}
	}
	structs, ifaces, leave := enterInterfaceTypes(iface, nil, allIfaces)
	defer leave()
	for _, expr := range slices.Concat(iface.baseExprs, iface.selfBases) {
		base, written := boundInterface(expr, ifaces)
		if base == nil {
			continue
		}
		var fixed []valType
		for _, arg := range written {
			typ, err := resolveTypeEnv(arg, structs, ifaces, env)
			if err != nil {
				break // the types in the open places
			}
			fixed = append(fixed, typ)
		}
		if err := constructor.addBound(base, fixed); err != nil {
			return err
		}
	}
	return nil
}

// visibleImplementations names the implementations of the bounds for the
// constructor that code of a scope sees.
func (constructor *selfConstructor) visibleImplementations(bounds []string, globals *globalScope, evidence receivedEvidence) string {
	previous, received := activeGlobals, bodyEvidence
	activeGlobals, bodyEvidence = globals, evidence
	defer func() { activeGlobals, bodyEvidence = previous, received }()
	var names []string
	for _, template := range interfaceImplTemplates {
		if template.iface == nil || template.concrete || !slices.Contains(bounds, template.iface.declaration) || !template.forConstructor(constructor) {
			continue
		}
		probe := &ifaceLayout{name: template.iface.name, declaration: template.iface.declaration, home: template.iface.home, template: template.iface.template,
			implementation: &interfaceImplementation{site: template.types.globals, private: template.definition.IsPrivate, definition: template.definition, family: template}}
		if template.definition.ImplName == nil && implementationVisible(probe) {
			names = append(names, template.identity())
		}
	}
	slices.Sort(names)
	return strings.Join(names, "\n")
}

// forConstructor reports an implementation whose target has the constructor's
// name; its first arguments are left to the matching of the implementation.
func (template *interfaceImplTemplate) forConstructor(constructor *selfConstructor) bool {
	structure, union := (*structTemplate)(nil), (*unionTemplate)(nil)
	previous := currentTypes()
	template.types.activate()
	structure, union = factoryNominalOwner(typeExpressionBase(template.definition.TargetType), map[ast.TypeExpression]bool{})
	previous.activate()
	switch {
	case constructor.structure != nil:
		return structure == constructor.structure
	case constructor.union != nil:
		return union == constructor.union
	default:
		return structure == nil && union == nil || structure != nil && structure.kernelKind == constructor.kernel && constructor.kernel != kindVoid
	}
}

func typeExpressionBase(expr ast.TypeExpression) ast.TypeExpression {
	if applied, ok := expr.(*ast.GenericTypeExpression); ok {
		return applied.Base
	}
	return expr
}

// receivedConstructors are the constructors that a function received with
// implementations of their own.
func receivedConstructors(bound map[string]valType) []*selfConstructor {
	var received []*selfConstructor
	for _, value := range bound {
		if value.kind == kindConstructor && value.constructor.scope != nil {
			received = append(received, value.constructor)
		}
	}
	return received
}

// constructorChoice decides an implementation for a type made with a received
// constructor, of an interface that bounds it: its caller's view counts.
func constructorChoice(iface *ifaceLayout) (visible, decided bool) {
	for _, constructor := range bodyEvidence.constructors {
		if !slices.Contains(constructor.scope.bounds, iface.declaration) || !constructor.made(iface.implementation) {
			continue
		}
		scope := constructor.scope
		previous, evidence := activeGlobals, bodyEvidence
		activeGlobals, bodyEvidence = scope.globals, scope.evidence
		visible = implementationVisible(iface)
		activeGlobals, bodyEvidence = previous, evidence
		return visible, true
	}
	return false, false
}

func (constructor *selfConstructor) made(implementation *interfaceImplementation) bool {
	if implementation.target.kind == kindVoid && implementation.family != nil {
		return implementation.family.forConstructor(constructor) // asked for the declaration
	}
	return constructor.appliedArguments(implementation.target) != nil
}
