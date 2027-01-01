package typechecker

// Result success and Error alternatives are value-level choices. Every source
// alternative must fit one of them; an Error must not hide a wrong success type.
func (c *Checker) resultMemberAssignable(actual, success Type) bool {
	actual = normalizeSpecialType(expandAliasForUnion(actual))
	if inner, wrapped := resultSuccessType(actual); wrapped {
		if isVoidType(success) && inner != nil && !isUnknownType(inner) {
			return c.resultMemberAssignable(inner, success) // `!i64` drops nothing either
		}
		return c.convertsInExpectedContext(inner, success)
	}
	if c.unionIsError(actual) {
		return true
	}
	switch source := actual.(type) {
	case UnionLiteralType:
		if len(source.Members) == 0 {
			return false
		}
		for _, member := range source.Members {
			if !c.resultMemberAssignable(member, success) {
				return false
			}
		}
		return true
	case UnionType:
		if len(source.Variants) == 0 {
			return false
		}
		for _, variant := range source.Variants {
			if !c.resultMemberAssignable(variant, success) {
				return false
			}
		}
		return true
	case NullableType:
		return c.resultMemberAssignable(source.Inner, success) &&
			c.resultMemberAssignable(PrimitiveType{Kind: PrimitiveNil}, success)
	}
	if isVoidType(success) {
		// `!void` holds an Error or the actual void; no value is discarded.
		if typeFits(actual, success) || isResultErrorVariant(actual) {
			return true
		}
	} else if c.convertsInExpectedContext(actual, success) || isResultErrorVariant(actual) {
		return true
	}
	implemented, _ := c.typeImplementsInterface(actual, InterfaceType{InterfaceName: "Error"}, nil)
	return implemented
}
