package typechecker

// Explicit and receiver bindings precede argument inference. A value fitting
// their parameter contributes that complete type, rather than rebinding T.
func (c *Checker) fixedCallArgument(formal, actual Type, fixed map[string]Type, params []GenericParamSpec) Type {
	if len(fixed) == 0 {
		return actual
	}
	expected := substituteType(formal, fixed)
	unbound := map[string]bool{}
	for _, param := range params {
		_, bound := fixed[param.Name]
		unbound[param.Name] = !bound
	}
	if !fixedCallParameterClosed(expected, unbound, map[string]bool{}) {
		return actual
	}
	if c.callArgumentInjectionFits(actual, expected, map[string]bool{}) {
		return expected
	}
	return actual
}

func fixedCallParameterClosed(typ Type, unbound, active map[string]bool) bool {
	typ = normalizeSpecialType(expandAliasForUnion(typ))
	if typ == nil || isUnknownType(typ) {
		return false
	}
	if param, ok := typ.(TypeParameterType); ok {
		return !unbound[param.ParameterName]
	}
	if active[typ.Name()] {
		return false
	}
	active[typ.Name()] = true
	defer delete(active, typ.Name())
	var children []Type
	switch value := typ.(type) {
	case ArrayType:
		children = []Type{value.Element}
	case MapType:
		children = []Type{value.Key, value.Value}
	case NullableType:
		children = []Type{value.Inner}
	case FutureType:
		children = []Type{value.Result}
	case RangeType:
		children = []Type{value.Element}
	case AppliedType:
		children = append([]Type{value.Base}, value.Arguments...)
	case StructInstanceType:
		children = value.TypeArgs
	case UnionLiteralType:
		children = value.Members
	case UnionType:
		children = value.Variants
	case FunctionType:
		children = append([]Type{value.Return}, value.Params...)
	}
	for _, child := range children {
		if !fixedCallParameterClosed(child, unbound, active) {
			return false
		}
	}
	return true
}

// Only genuine membership/ordinary non-void conversion is admitted. In
// particular, a void union member cannot discard a different argument value.
func (c *Checker) callArgumentInjectionFits(actual, expected Type, active map[string]bool) bool {
	actual = normalizeSpecialType(expandAliasForUnion(actual))
	expected = normalizeSpecialType(expandAliasForUnion(expected))
	if actual == nil || expected == nil || isUnknownType(actual) || isUnknownType(expected) {
		return false
	}
	if invariantTypeEquivalent(actual, expected) {
		return true
	}
	if isVoidType(expected) {
		return false
	}
	key := actual.Name() + ":" + expected.Name()
	if active[key] {
		return false
	}
	active[key] = true
	defer delete(active, key)
	fits := func(source, target Type) bool { return c.callArgumentInjectionFits(source, target, active) }
	if members, union := callArgumentMembers(c, actual); union {
		if len(members) == 0 {
			return false
		}
		for _, member := range members {
			if !fits(member, expected) {
				return false
			}
		}
		return true
	}
	if members, union := callArgumentMembers(c, expected); union {
		for _, member := range members {
			if fits(actual, member) {
				return true
			}
		}
		return false
	}
	// Whether these singleton types may implement Error is a separate question.
	if isNilType(actual) || isVoidType(actual) {
		return false
	}
	return c.typeAssignableInExpectedContext(actual, expected)
}

func callArgumentMembers(c *Checker, typ Type) ([]Type, bool) {
	if success, ok := resultSuccessType(typ); ok {
		return []Type{c.lookupErrorType(), success}, true
	}
	switch value := typ.(type) {
	case NullableType:
		return []Type{PrimitiveType{Kind: PrimitiveNil}, value.Inner}, true
	case UnionType:
		return value.Variants, true
	case UnionLiteralType:
		return value.Members, true
	}
	return nil, false
}
