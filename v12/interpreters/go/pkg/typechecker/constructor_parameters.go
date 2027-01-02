package typechecker

import (
	"fmt"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// A constructor parameter (spec 7.1.6) is declared as `F _` and stands for a
// type with open places, such as Array or HashMap String. It is a type
// parameter with a number of places: ast.GenericParameter.Places, kept in
// GenericParamSpec. In a signature or body it only occurs applied to that
// many types, as an AppliedType whose base is the parameter; once a call has
// found the constructor, that is the base instead.

// DivideArguments divides the arguments of a type into those that belong to
// its constructor and the last ones, which fill the constructor's open places.
// Implementations for a constructor, calls of functions with constructor
// parameters and the compiler all divide a type by this rule.
func DivideArguments[T any](args []T, places int) (fixed, open []T, ok bool) {
	if places <= 0 || len(args) < places {
		return nil, nil, false
	}
	at := len(args) - places
	return args[:at:at], args[at:], true
}

// showConstructorPlaces completes declared parameters by what the signature
// shows (ast.ShowConstructorPlaces).
func (c *declarationCollector) showConstructorPlaces(params []*ast.GenericParameter, signature []ast.TypeExpression, where []*ast.WhereClauseConstraint) {
	ast.ShowConstructorPlaces(params, signature, where, c.constructorBoundPlaces)
}

// constructorBoundPlaces is the number of open places that an interface is for
// when its bound leaves out the parameters standing for them (`F: Functor`).
func (c *declarationCollector) constructorBoundPlaces(bound ast.TypeExpression) int {
	written := 0
	if applied, ok := bound.(*ast.GenericTypeExpression); ok {
		bound, written = applied.Base, len(applied.Arguments)
	}
	simple, ok := bound.(*ast.SimpleTypeExpression)
	if !ok || c.env == nil {
		return 0
	}
	decl, _ := lookupTypeNameIn(c.env, identifierName(simple.Name))
	iface, _, ok := resolveInterfaceDecl(decl, nil)
	if places := interfaceConstructorArity(iface); ok && places != 0 && written == len(iface.TypeParams)-places {
		return places
	}
	return 0
}

// outerParameters is scope without params, a function's own type parameters.
func outerParameters(scope map[string]Type, params []GenericParamSpec) map[string]Type {
	outer := copyTypeScope(scope)
	for _, param := range params {
		delete(outer, param.Name)
	}
	return outer
}

// completeConstructorBounds adds the parameters that bounds of constructor
// parameters leave out, as types not known: `F: Keyed String` becomes `Keyed
// String ?`. An application of F puts its own types there.
func completeConstructorBounds(params []GenericParamSpec, where []WhereConstraintSpec) {
	places := map[string]int{}
	for i := range params {
		if params[i].Places != 0 {
			places[params[i].Name] = params[i].Places
			params[i].Constraints = completeBounds(params[i].Constraints)
		}
	}
	for i := range where {
		if parameter, ok := where[i].Subject.(TypeParameterType); ok && places[parameter.ParameterName] != 0 {
			where[i].Constraints = completeBounds(where[i].Constraints)
			where[i].places = places[parameter.ParameterName]
		}
	}
}

func completeBounds(bounds []Type) []Type {
	complete := slices.Clone(bounds)
	for i, bound := range complete {
		iface, args, ok := resolveInterfaceDecl(bound, nil)
		places := interfaceConstructorArity(iface)
		if !ok || places == 0 || len(args)+places != len(iface.TypeParams) {
			continue
		}
		args = slices.Clone(args)
		for range places {
			args = append(args, UnknownType{})
		}
		complete[i] = AppliedType{Base: iface, Arguments: args}
	}
	return complete
}

// divideConstructor finds the constructor and the open places of a type that
// stands where a function has `F X`: a type made of a name and its arguments
// (spec 7.1.6, "Finding F").
func (c *Checker) divideConstructor(actual Type, places int) (Type, []Type, bool) {
	actual = wholeUnion(expandAliasForUnion(actual))
	if applied, ok := actual.(AppliedType); ok {
		base, args, _ := flattenAppliedType(applied)
		switch base.(type) {
		case TypeParameterType, InterfaceType, StructType:
			return dividedConstructor(base, args, places)
		}
	}
	if _, nullable := actual.(NullableType); nullable {
		return nil, nil, false
	}
	if _, result := resultSuccessType(actual); result {
		return nil, nil, false
	}
	if union, ok := actual.(UnionType); ok && union.declared != nil && len(union.arguments) != 0 {
		return dividedConstructor(*union.declared, union.arguments, places)
	}
	return c.interfaceSelfConstructor(actual, places)
}

// wholeUnion is the named union among the members of an unnamed one that holds
// the others: branches giving a `Maybe i32` and a `Nothing` give a Maybe i32.
func wholeUnion(typ Type) Type {
	union, ok := typ.(UnionLiteralType)
	if !ok {
		return typ
	}
	for _, whole := range union.Members {
		if _, named := expandAliasForUnion(whole).(UnionType); named && !slices.ContainsFunc(union.Members, func(member Type) bool { return !typeAssignable(member, whole) }) {
			return whole
		}
	}
	return typ
}

func dividedConstructor(base Type, args []Type, places int) (Type, []Type, bool) {
	fixed, open, ok := DivideArguments(args, places)
	if ok && len(fixed) != 0 {
		base = AppliedType{Base: base, Arguments: fixed}
	}
	return base, open, ok
}

// noOpenPlaceNote says why `F i32` does not match a type (spec 7.1.6).
func (c *Checker) noOpenPlaceNote(actual, expected Type) string {
	applied, ok := expected.(AppliedType)
	if !ok || actual == nil || isUnknownType(actual) {
		return ""
	}
	parameter, ok := applied.Base.(TypeParameterType)
	if _, open := actual.(TypeParameterType); !ok || open || parameter.ParameterName == "Self" {
		return ""
	}
	if _, _, divides := c.divideConstructor(actual, len(applied.Arguments)); divides {
		return ""
	}
	shorthand := false
	switch expandAliasForUnion(actual).(type) {
	case NullableType, UnionLiteralType, FunctionType:
		shorthand = true
	}
	if _, result := resultSuccessType(actual); shorthand || result {
		return fmt.Sprintf(": %s stands for a type with a name, such as Array (spec 7.1.6)", parameter.ParameterName)
	}
	return fmt.Sprintf(": %s has no open place for `%s` (spec 7.1.6)", typeName(actual), formatType(expected))
}

// openApplication applies a constructor to types not known, which is what an
// implementation for it is found with.
func openApplication(constructor Type, places int) Type {
	if _, parameter := constructor.(TypeParameterType); parameter || places == 0 {
		return constructor // a parameter's own bounds are kept by its name
	}
	args := make([]Type, places)
	for i := range args {
		args[i] = UnknownType{}
	}
	return applyConstructor(constructor, args)
}

// writtenBoundArguments leaves out what completeBounds added.
func writtenBoundArguments(args []Type, places int) []Type {
	return args[:max(0, len(args)-places)]
}

// constructorArgument resolves a written type argument for a constructor
// parameter: `add_one<HashMap String>(ages)`. `HashMap String _` is the same.
func (c *Checker) constructorArgument(expr ast.TypeExpression, places int) Type {
	base, written := expr, []ast.TypeExpression(nil)
	if applied, ok := expr.(*ast.GenericTypeExpression); ok {
		base, written = applied.Base, applied.Arguments
	}
	for len(written) != 0 && wildcardType(written[len(written)-1]) {
		written = written[:len(written)-1]
	}
	simple, ok := base.(*ast.SimpleTypeExpression)
	if !ok || slices.ContainsFunc(written, wildcardType) {
		c.addDiagnostic(Diagnostic{Message: fmt.Sprintf("typechecker: %s is no constructor with its last %s open (spec 7.1.6)", formatTypeExpressionNode(expr), countedPlaces(places)), Node: expr})
		return UnknownType{}
	}
	args := make([]Type, len(written))
	for i, arg := range written {
		args[i] = c.resolveTypeReference(arg)
	}
	name := identifierName(simple.Name)
	if c.typeParamInScope(name) {
		return partialConstructor(TypeParameterType{ParameterName: name}, args)
	}
	decl, known := c.lookupTypeName(name)
	declared := 0
	if known {
		declared, _ = expectedTypeArgumentCount(name, decl)
	} else if declared, known = builtinTypeArgumentArity[name]; !known {
		return c.resolveTypeReference(expr) // reports the name
	}
	if alias, ok := decl.(AliasType); ok {
		target, _ := instantiateAlias(alias, args)
		target = c.constructorOfAlias(target, declared-len(args))
		if target != nil {
			return target
		}
	}
	if declared-len(args) != places {
		c.addDiagnostic(Diagnostic{Message: fmt.Sprintf("typechecker: %s has %s, and the type parameter stands for a type with %s (spec 7.1.6)", formatTypeExpressionNode(expr), countedPlaces(max(0, declared-len(args))), countedPlaces(places)), Node: expr})
		return UnknownType{}
	}
	return partialConstructor(c.resolveTypeReferenceWithOptions(simple, true), args)
}

// constructorOfAlias is the constructor that an alias names: `type Ages =
// HashMap String _` or, without its last argument, `type Row T = HashMap String T`.
func (c *Checker) constructorOfAlias(target Type, open int) Type {
	constructor, args, ok := c.divideConstructor(target, max(open, trailingUnknown(target)))
	if !ok || slices.ContainsFunc(args, func(arg Type) bool { return !isUnknownType(arg) }) {
		return nil
	}
	return constructor
}

func trailingUnknown(typ Type) int {
	_, args, _ := flattenAppliedType(typ)
	open := 0
	for open < len(args) && isUnknownType(args[len(args)-1-open]) {
		open++
	}
	return open
}

func partialConstructor(base Type, args []Type) Type {
	if len(args) == 0 {
		return base
	}
	return AppliedType{Base: base, Arguments: args}
}

func wildcardType(expr ast.TypeExpression) bool {
	_, wildcard := expr.(*ast.WildcardTypeExpression)
	simple, ok := expr.(*ast.SimpleTypeExpression)
	return wildcard || ok && identifierName(simple.Name) == "_"
}

func countedPlaces(places int) string {
	return plural(places, "open place")
}

func plural(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", count, noun)
}
