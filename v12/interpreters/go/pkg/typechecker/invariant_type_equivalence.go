package typechecker

// invariantTypeEquivalent compares types used beneath a generic or callable
// boundary. Unknowns remain compatible while inference is incomplete, but
// concrete types must have the same representation rather than merely support
// a top-level value conversion.
func invariantTypeEquivalent(a, b Type) bool {
	return typesEquivalent(a, b, true)
}

func exactTypeEquivalent(a, b Type) bool {
	return typesEquivalent(a, b, false)
}

func typesEquivalent(a, b Type, allowUnknown bool) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	a = normalizeSpecialType(expandAliasForUnion(a))
	b = normalizeSpecialType(expandAliasForUnion(b))
	if isUnknownType(a) || isUnknownType(b) {
		return allowUnknown
	}
	if allowUnknown && (isTypeParameter(a) || isTypeParameter(b)) {
		return true
	}

	switch actual := a.(type) {
	case PrimitiveType:
		expected, ok := b.(PrimitiveType)
		return ok && actual.Kind == expected.Kind
	case IntegerType:
		expected, ok := b.(IntegerType)
		return ok && actual.Suffix == expected.Suffix
	case FloatType:
		expected, ok := b.(FloatType)
		return ok && actual.Suffix == expected.Suffix
	case TypeParameterType:
		expected, ok := b.(TypeParameterType)
		return ok && actual.ParameterName == expected.ParameterName
	case StructType:
		switch expected := b.(type) {
		case StructType:
			return sameStruct(actual.StructName, actual.Package, expected.StructName, expected.Package)
		case StructInstanceType:
			return sameStruct(actual.StructName, actual.Package, expected.StructName, expected.Package) && len(expected.TypeArgs) == 0
		default:
			return false
		}
	case StructInstanceType:
		switch expected := b.(type) {
		case StructInstanceType:
			return sameStruct(actual.StructName, actual.Package, expected.StructName, expected.Package) &&
				invariantTypeArgumentsEquivalentWithUnknown(actual.TypeArgs, expected.TypeArgs, allowUnknown)
		case StructType:
			return sameStruct(actual.StructName, actual.Package, expected.StructName, expected.Package) && len(actual.TypeArgs) == 0
		case AppliedType:
			return appliedStructEquivalent(expected, actual, allowUnknown)
		default:
			return false
		}
	case InterfaceType:
		expected, ok := b.(InterfaceType)
		return ok && actual.InterfaceName == expected.InterfaceName
	case UnionType:
		expected, ok := b.(UnionType)
		if !ok || actual.UnionName != expected.UnionName {
			return false
		}
		if actual.declared != nil && actual.declared == expected.declared && len(actual.arguments) == len(actual.declared.TypeParams) &&
			len(actual.arguments) == len(expected.arguments) && len(actual.TypeParams) == 0 && len(expected.TypeParams) == 0 {
			same := true
			for i, argument := range actual.arguments {
				same = same && typesEquivalent(argument, expected.arguments[i], allowUnknown)
			}
			if same || len(actual.Variants) == 0 || len(expected.Variants) == 0 {
				return same
			}
		}
		if allowUnknown && (len(actual.Variants) == 0 || len(expected.Variants) == 0) {
			return true
		}
		return unorderedTypesEquivalent(actual.Variants, expected.Variants, allowUnknown)
	case FunctionType:
		expected, ok := b.(FunctionType)
		return ok && functionTypesEquivalent(actual, expected, allowUnknown)
	case FunctionOverloadType:
		expected, ok := b.(FunctionOverloadType)
		if !ok || len(actual.Overloads) != len(expected.Overloads) {
			return false
		}
		for i := range actual.Overloads {
			if !functionTypesEquivalent(actual.Overloads[i], expected.Overloads[i], allowUnknown) {
				return false
			}
		}
		return true
	case FutureType:
		expected, ok := b.(FutureType)
		return ok && typesEquivalent(actual.Result, expected.Result, allowUnknown)
	case AppliedType:
		if instance, ok := b.(StructInstanceType); ok {
			return appliedStructEquivalent(actual, instance, allowUnknown)
		}
		if expected, ok := b.(AppliedType); ok &&
			typesEquivalent(actual.Base, expected.Base, allowUnknown) &&
			invariantTypeArgumentsEquivalentWithUnknown(actual.Arguments, expected.Arguments, allowUnknown) {
			return true
		}
		return flatUnionsEquivalent(a, b, allowUnknown)
	case NullableType:
		if expected, ok := b.(NullableType); ok && typesEquivalent(actual.Inner, expected.Inner, allowUnknown) {
			return true
		}
		return flatUnionsEquivalent(a, b, allowUnknown)
	case UnionLiteralType:
		if expected, ok := b.(UnionLiteralType); ok && unorderedTypesEquivalent(actual.Members, expected.Members, allowUnknown) {
			return true
		}
		return flatUnionsEquivalent(a, b, allowUnknown)
	case ArrayType:
		expected, ok := b.(ArrayType)
		return ok && typesEquivalent(actual.Element, expected.Element, allowUnknown)
	case MapType:
		expected, ok := b.(MapType)
		return ok &&
			typesEquivalent(actual.Key, expected.Key, allowUnknown) &&
			typesEquivalent(actual.Value, expected.Value, allowUnknown)
	case RangeType:
		expected, ok := b.(RangeType)
		return ok && typesEquivalent(actual.Element, expected.Element, allowUnknown)
	case IteratorType:
		expected, ok := b.(IteratorType)
		return ok && typesEquivalent(actual.Element, expected.Element, allowUnknown)
	case PackageType:
		expected, ok := b.(PackageType)
		return ok && actual.Package == expected.Package
	case ImplementationNamespaceType:
		expected, ok := b.(ImplementationNamespaceType)
		return ok && actual.Name() == expected.Name()
	default:
		return a.Name() == b.Name()
	}
}

func invariantTypeArgumentsEquivalent(actual, expected []Type) bool {
	return invariantTypeArgumentsEquivalentWithUnknown(actual, expected, true)
}

func invariantTypeArgumentsEquivalentWithUnknown(actual, expected []Type, allowUnknown bool) bool {
	if len(actual) != len(expected) {
		return false
	}
	for i := range actual {
		if !typesEquivalent(actual[i], expected[i], allowUnknown) {
			return false
		}
	}
	return true
}

func unorderedTypesEquivalent(actual, expected []Type, allowUnknown bool) bool {
	if len(actual) != len(expected) {
		return false
	}
	used := make([]bool, len(expected))
	for _, actualType := range actual {
		found := false
		for i, expectedType := range expected {
			if !used[i] && typesEquivalent(actualType, expectedType, allowUnknown) {
				used[i] = true
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func functionTypesEquivalent(actual, expected FunctionType, allowUnknown bool) bool {
	if len(actual.TypeParams) != len(expected.TypeParams) {
		return false
	}

	substitution := make(map[string]Type, len(expected.TypeParams))
	for i := range actual.TypeParams {
		actualParam := actual.TypeParams[i]
		expectedParam := expected.TypeParams[i]
		substitution[expectedParam.Name] = TypeParameterType{ParameterName: actualParam.Name}
		if actualParam.IsInferred != expectedParam.IsInferred ||
			!invariantTypeArgumentsEquivalentWithUnknown(
				actualParam.Constraints,
				substituteTypes(expectedParam.Constraints, substitution),
				allowUnknown,
			) {
			return false
		}
	}

	if len(actual.Params) != len(expected.Params) {
		return false
	}
	expectedParams := substituteTypes(expected.Params, substitution)
	for i := range actual.Params {
		if !typesEquivalent(actual.Params[i], expectedParams[i], allowUnknown) {
			return false
		}
	}
	if !typesEquivalent(actual.Return, substituteType(expected.Return, substitution), allowUnknown) {
		return false
	}
	return whereSpecsEquivalent(actual.Where, expected.Where, substitution, allowUnknown) &&
		obligationsEquivalent(actual.Obligations, expected.Obligations, substitution, allowUnknown)
}

func substituteTypes(types []Type, substitution map[string]Type) []Type {
	out := make([]Type, len(types))
	for i, typ := range types {
		out[i] = substituteType(typ, substitution)
	}
	return out
}

func whereSpecsEquivalent(actual, expected []WhereConstraintSpec, substitution map[string]Type, allowUnknown bool) bool {
	if len(actual) != len(expected) {
		return false
	}
	for i := range actual {
		actualSpec := actual[i]
		expectedSpec := expected[i]
		if replacement, ok := substitution[expectedSpec.TypeParam].(TypeParameterType); ok {
			expectedSpec.TypeParam = replacement.ParameterName
		}
		if actualSpec.TypeParam != expectedSpec.TypeParam ||
			!typesEquivalent(actualSpec.Subject, substituteType(expectedSpec.Subject, substitution), allowUnknown) ||
			!invariantTypeArgumentsEquivalentWithUnknown(
				actualSpec.Constraints,
				substituteTypes(expectedSpec.Constraints, substitution),
				allowUnknown,
			) {
			return false
		}
	}
	return true
}

func obligationsEquivalent(actual, expected []ConstraintObligation, substitution map[string]Type, allowUnknown bool) bool {
	if len(actual) != len(expected) {
		return false
	}
	for i := range actual {
		actualObligation := actual[i]
		expectedObligation := expected[i]
		if replacement, ok := substitution[expectedObligation.TypeParam].(TypeParameterType); ok {
			expectedObligation.TypeParam = replacement.ParameterName
		}
		if actualObligation.TypeParam != expectedObligation.TypeParam ||
			!typesEquivalent(actualObligation.Subject, substituteType(expectedObligation.Subject, substitution), allowUnknown) ||
			!typesEquivalent(actualObligation.Constraint, substituteType(expectedObligation.Constraint, substitution), allowUnknown) {
			return false
		}
	}
	return true
}

// A struct written as a type (`Leaf K V`) and one built by a literal are the
// same type when their names and type arguments agree.
func appliedStructEquivalent(applied AppliedType, instance StructInstanceType, allowUnknown bool) bool {
	base, ok := applied.Base.(StructType)
	if !ok || !sameStructType(base, instance) {
		return false
	}
	if len(instance.TypeArgs) == 0 {
		return allowUnknown || len(applied.Arguments) == 0
	}
	return invariantTypeArgumentsEquivalentWithUnknown(applied.Arguments, instance.TypeArgs, allowUnknown)
}

// flatUnionsEquivalent compares unions by their members: `?(A | B)`,
// `nil | A | B` and, for errors, `?(!T)` and `!(?T)` are spellings of one type
// (spec 4.6.2, 11.2.1).
func flatUnionsEquivalent(a, b Type, allowUnknown bool) bool {
	left, leftUnion := flatUnionMembers(a, 0)
	right, rightUnion := flatUnionMembers(b, 0)
	return leftUnion && rightUnion && unorderedTypesEquivalent(left, right, allowUnknown)
}

// flatUnionMembers lists the distinct members of an anonymous union, option
// or result; a named union is one member.
func flatUnionMembers(typ Type, depth int) ([]Type, bool) {
	typ = normalizeSpecialType(expandAliasForUnion(typ))
	var parts []Type
	if success, ok := resultSuccessType(typ); ok {
		parts = []Type{InterfaceType{InterfaceName: "Error"}, success}
	} else if nullable, ok := typ.(NullableType); ok {
		parts = []Type{PrimitiveType{Kind: PrimitiveNil}, nullable.Inner}
	} else if union, ok := typ.(UnionLiteralType); ok {
		parts = union.Members
	}
	if parts == nil || depth > 16 {
		return []Type{typ}, false
	}
	var members []Type
	for _, part := range parts {
		if part == nil {
			continue
		}
		nested, _ := flatUnionMembers(part, depth+1)
		for _, member := range nested {
			duplicate := false
			for _, seen := range members {
				duplicate = duplicate || exactTypeEquivalent(seen, member)
			}
			if !duplicate {
				members = append(members, member)
			}
		}
	}
	return members, true
}
