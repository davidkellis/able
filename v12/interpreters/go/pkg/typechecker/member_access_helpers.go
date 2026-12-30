package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (c *Checker) finalizeMemberAccessType(expr *ast.MemberAccessExpression, objectType Type, memberType Type) Type {
	final := memberType
	if expr != nil && expr.Safe && typeCanBeNil(objectType) {
		final = safeAccessValueType(memberType)
	}
	if expr != nil {
		c.infer.set(expr, final)
	}
	if expr != nil && c.activeMemberCall == expr {
		return memberType
	}
	return final
}

func safeAccessValueType(typ Type) Type {
	if typ == nil {
		return NullableType{Inner: UnknownType{}}
	}
	if typeCanBeNil(typ) {
		return typ
	}
	return nullableOf(typ)
}

func (c *Checker) checkMemberCallTarget(env *Environment, member *ast.MemberAccessExpression) ([]Diagnostic, Type) {
	previous := c.activeMemberCall
	c.activeMemberCall = member
	defer func() { c.activeMemberCall = previous }()
	// Check the present receiver's ordinary callable. The caller adds nil to
	// the completed call/partial value, while member inference retains ?T.
	return c.checkMemberAccessWithOptions(env, member, true)
}

func (c *Checker) appendUfcsCandidate(
	candidates []FunctionType,
	ufcs Type,
	expr *ast.MemberAccessExpression,
	wrapType Type,
) ([]FunctionType, Type, bool) {
	switch fn := ufcs.(type) {
	case FunctionType:
		return append(candidates, fn), nil, false
	case FunctionOverloadType:
		if len(candidates) == 0 {
			final := c.finalizeMemberAccessType(expr, wrapType, fn)
			return candidates, final, true
		}
	}
	return candidates, nil, false
}

// futureOutcome is the `!T` that Future T.value() returns (§12.2.3). A task
// that returns `!T` has that same outcome.
func futureOutcome(result Type) Type {
	if isResultType(normalizeSpecialType(expandAliasForUnion(result))) {
		return result
	}
	return AppliedType{Base: StructType{StructName: "Result"}, Arguments: []Type{result}}
}

func stripNilFromUnion(u UnionLiteralType) Type {
	nonNil := make([]Type, 0, len(u.Members))
	for _, member := range u.Members {
		if prim, ok := member.(PrimitiveType); ok && prim.Kind == PrimitiveNil {
			continue
		}
		nonNil = append(nonNil, member)
	}
	switch len(nonNil) {
	case 0:
		return nil
	case 1:
		return nonNil[0]
	default:
		return UnionLiteralType{Members: nonNil}
	}
}

func isErrorStructType(ty StructType) bool {
	return ty.StructName == "Error"
}

func isErrorStructInstanceType(ty StructInstanceType) bool {
	return ty.StructName == "Error"
}

func isCallableType(t Type) bool {
	if t == nil {
		return false
	}
	switch t.(type) {
	case FunctionType:
		return true
	default:
		return false
	}
}

func (c *Checker) errorMemberType(memberName string) (Type, bool) {
	switch memberName {
	case "value":
		return UnknownType{}, true
	case "message":
		return FunctionType{
			Params: nil,
			Return: PrimitiveType{Kind: PrimitiveString},
		}, true
	case "cause":
		var inner Type = StructType{StructName: "Error"}
		if c != nil {
			inner = c.lookupErrorType()
		}
		return FunctionType{
			Params: nil,
			Return: NullableType{Inner: inner},
		}, true
	default:
		return nil, false
	}
}

// namedFunctionWinsTie applies the §9.4 step 3 tie-break: a free function
// whose name is bound at the call site and that is as specific as the selected
// inherent method wins over it. Inherent methods reachable by name are already
// candidates through their method sets, so they get no name priority (this
// also covers the method itself imported by name). The free function ties
// only when its receiver parameter has the method target's nominal type; a
// bare type parameter or another nominal type (union, interface) is less
// specific. Of interface methods it beats only those of a blanket
// implementation; an equally specific one leaves the call ambiguous, which the
// lowering reports. Type-qualified access (Type.f) never takes a free function.
func (c *Checker) namedFunctionWinsTie(env *Environment, expr *ast.MemberAccessExpression, name string, methods []FunctionType, ufcs Type) bool {
	if c.isTypeNamespaceReceiver(env, expr) {
		return false
	}
	selection, ok := c.methodSelections[expr]
	if !ok || len(methods) != 1 {
		return false
	}
	// A blanket `impl I for T` fits every receiver: a function that says more
	// about its first parameter is more specific.
	blanket := selection.Kind == MethodSelectionImplementation && isTypeParameter(selection.Target)
	if !blanket && (selection.Kind != MethodSelectionMethodSet || selection.Function == nil) {
		return false
	}
	bound, ok := ufcs.(FunctionType)
	if !ok || bound.Definition == nil || len(bound.Params) != len(methods[0].Params) {
		return false
	}
	if c.isInherentMethodDefinition(bound.Definition) {
		return false
	}
	original, ok := env.Lookup(expr.FreeFunctionName(name))
	if !ok {
		return false
	}
	fn, ok := original.(FunctionType)
	if !ok || len(fn.Params) == 0 {
		return false
	}
	if blanket {
		return !isTypeParameter(fn.Params[0])
	}
	receiver := nominalBaseName(fn.Params[0])
	return receiver != "" && receiver == nominalBaseName(selection.Target)
}

func (c *Checker) isInherentMethodDefinition(def *ast.FunctionDefinition) bool {
	for _, spec := range c.methodSets {
		if spec.Definition == nil {
			continue
		}
		for _, method := range spec.Definition.Definitions {
			if method == def {
				return true
			}
		}
	}
	return false
}

// nominalBaseName returns the nominal type name a method set or receiver
// parameter refers to, after alias expansion. Type parameters, unions
// literals and functions have none.
func nominalBaseName(t Type) string {
	switch tv := t.(type) {
	case StructType:
		return tv.StructName
	case StructInstanceType:
		return tv.StructName
	case UnionType:
		return tv.UnionName
	case InterfaceType:
		return tv.InterfaceName
	case ArrayType:
		return "Array"
	case RangeType:
		return "Range"
	case IteratorType:
		return "Iterator"
	case FutureType:
		return "Future"
	case AppliedType:
		return nominalBaseName(tv.Base)
	case AliasType:
		return nominalBaseName(tv.Target)
	case PrimitiveType, IntegerType, FloatType:
		return typeName(t)
	default:
		return ""
	}
}

// isTypeNamespaceReceiver reports member access of the form Type.m.
func (c *Checker) isTypeNamespaceReceiver(env *Environment, expr *ast.MemberAccessExpression) bool {
	if env == nil || expr == nil {
		return false
	}
	if qualified, ok := expr.Object.(*ast.MemberAccessExpression); ok && qualified != nil {
		// pkg.Type.m: the package's export records which names are types.
		pkgIdent, pkgOK := qualified.Object.(*ast.Identifier)
		member, memberOK := qualified.Member.(*ast.Identifier)
		if !pkgOK || !memberOK || pkgIdent == nil || member == nil {
			return false
		}
		typ, found := env.Lookup(pkgIdent.Name)
		pkg, isPackage := typ.(PackageType)
		return found && isPackage && pkg.TypeNamespaces[member.Name]
	}
	ident, ok := expr.Object.(*ast.Identifier)
	return ok && ident != nil && (ident.TypeReceiver != nil || env.isTypeNamespace(ident.Name))
}

// lookupTypeQualifiedSelfMethod resolves Type.m(receiver, ...) for a method
// whose first parameter is Self. Only Type's visible method sets participate
// (§7.4.3); the receiver stays an explicit first parameter.
// As a value, a method of a generic type is a generic function, and the
// context selects one of several overloads.
func (c *Checker) lookupTypeQualifiedSelfMethod(object Type, name string, value bool) (FunctionType, bool) {
	previous, previousValue := c.typeQualifiedSelfLookup, c.typeQualifiedSelfValue
	c.typeQualifiedSelfLookup, c.typeQualifiedSelfValue = true, value
	defer func() { c.typeQualifiedSelfLookup, c.typeQualifiedSelfValue = previous, previousValue }()
	c.lastMethodSelection = MethodSelection{}
	fn, _, found, _ := c.lookupMethodInMethodSets(object, name, true, true)
	if !found || len(fn.Params) == 0 && !(value && len(c.lastMethodSelection.Overloads) > 1) {
		c.lastMethodSelection = MethodSelection{}
		return FunctionType{}, false
	}
	c.recordActiveMethodSelection(c.lastMethodSelection)
	c.lastMethodSelection = MethodSelection{}
	return fn, true
}

// quantifyMethodOwner makes the owner's type parameters that the qualifier does
// not fix parameters of the function: `Box.get` is `fn<T>(Box T) -> T`.
func quantifyMethodOwner(fn FunctionType, spec MethodSetSpec, known map[string]Type) FunctionType {
	var open []GenericParamSpec
	for _, param := range spec.TypeParams {
		if param.Name == "" {
			continue
		}
		if typ := known[param.Name]; typ != nil && !isUnknownType(typ) {
			continue
		}
		for _, own := range fn.TypeParams {
			if own.Name == param.Name {
				return fn
			}
		}
		open = append(open, param)
	}
	if len(open) == 0 {
		return fn
	}
	for _, param := range open {
		delete(known, param.Name)
	}
	known["Self"] = spec.Target
	fn.TypeParams = append(open, fn.TypeParams...)
	return fn
}

// missingMemberMessage names a type-qualified function (spec 9.3) that
// receiver syntax cannot reach.
func (c *Checker) missingMemberMessage(object Type, owner, name string) string {
	saved := c.lastMethodSelection
	_, _, found, _ := c.lookupMethodInMethodSets(object, name, true, true)
	c.lastMethodSelection = saved
	if found {
		return fmt.Sprintf("typechecker: %s is a type-qualified function; call %s.%s(...)", name, owner, name)
	}
	if owner == "void" {
		return fmt.Sprintf("typechecker: cannot access member '%s': the expression before it has no value (void)", name)
	}
	return fmt.Sprintf("typechecker: struct '%s' has no member '%s'%s", owner, name, c.hiddenMemberNote(object, name))
}

func (c *Checker) arrayMissingMemberMessage(object Type, name string) string {
	return fmt.Sprintf("typechecker: Array has no member '%s'%s", name, c.hiddenMemberNote(object, name))
}

// isBareArrayApplication reports an `Array T` whose base is the builtin array
// name rather than a declared struct (no kernel import in scope).
func isBareArrayApplication(ty AppliedType) bool {
	base, ok := ty.Base.(StructType)
	return ok && base.StructName == "Array" && base.Fields == nil &&
		base.Positional == nil && len(base.TypeParams) == 0
}

// arrayMembersKnown reports whether the program declares Array's inherent
// methods (the kernel's `methods Array T`); without them an annotated array
// stays unresolved and its members unchecked.
func (c *Checker) arrayMembersKnown() bool {
	for _, spec := range c.methodSets {
		if name, ok := structName(spec.Target); ok && name == "Array" {
			return true
		}
	}
	return false
}
