package typechecker

import (
	"fmt"
	"math/big"
)

// typeAssignable performs a shallow compatibility check between two types.
// It intentionally permits Unknown/TypeParam targets so later passes can refine them.
// Any value may be discarded where exactly `void` is expected (§4.1); every
// nested position, including a `void` union member, uses typeFits instead.
func typeAssignable(from, to Type) bool {
	if to != nil {
		if name, ok := structName(to); ok && name == "void" {
			return true
		}
	}
	return typeFits(from, to)
}

// typeFits is typeAssignable without discard coercion: a value is injected
// into a union only when it fits a member as is, so `42` does not fit
// `String | void` or `!void`.
func typeFits(from, to Type) bool {
	from = normalizeSpecialType(from)
	to = normalizeSpecialType(to)
	if to == nil || isUnknownType(to) {
		return true
	}
	if isTypeParameter(to) {
		// Type parameters accept any argument for now; constraint solving happens later.
		return true
	}
	if from == nil {
		return false
	}
	if isUnknownType(from) {
		return true
	}
	if isTypeParameter(from) {
		// A value of a type parameter's type may be anything its caller picks,
		// so it fits no concrete type; its bounds decide about interfaces.
		switch target := to.(type) {
		case InterfaceType, IteratorType:
			return true
		case AppliedType:
			if _, isInterface := target.Base.(InterfaceType); isInterface {
				return true
			}
			return false
		case NullableType, UnionLiteralType, UnionType:
		default:
			success, isResult := resultSuccessType(to)
			return isResult && typeFits(from, success)
		}
	}
	// A Result is the union of its success type and Error in every value
	// context, including arguments and bindings as well as function returns.
	if success, ok := resultSuccessType(to); ok {
		if _, wrapped := resultSuccessType(from); !wrapped && typeFits(from, success) {
			return true
		}
	}
	if literalAssignableTo(from, to) {
		return true
	}
	if isPendingIntegerLiteral(from) {
		if _, misfit := integerLiteralFit(nil, from.(IntegerType).Literal, to); misfit != "" {
			return false // 2^63 is no i64, although its default type i32 widens to one
		}
	}
	if interfaceBaseAssignable(from, to, map[string]bool{}) {
		return true
	}
	if sourceInt, ok := from.(IntegerType); ok {
		if targetInt, ok := to.(IntegerType); ok {
			if integerRangeWithin(sourceInt.Suffix, targetInt.Suffix) {
				return true
			}
		}
	}
	if sourceFloat, ok := from.(FloatType); ok {
		if targetFloat, ok := to.(FloatType); ok && sourceFloat.Suffix == "f32" && targetFloat.Suffix == "f64" {
			return true
		}
	}
	if future, ok := from.(FutureType); ok {
		if targetFuture, ok := to.(FutureType); ok {
			return invariantTypeEquivalent(future.Result, targetFuture.Result)
		}
	}
	switch target := to.(type) {
	case FunctionType:
		source, ok := from.(FunctionType)
		return ok && invariantTypeEquivalent(source, target)
	case StructType:
		if name, ok := structName(from); ok {
			return name == target.StructName
		}
		return false
	case StructInstanceType:
		if source, ok := from.(StructInstanceType); ok {
			return invariantTypeEquivalent(source, target)
		}
		if source, ok := from.(AppliedType); ok {
			if _, isStruct := source.Base.(StructType); isStruct {
				return invariantTypeEquivalent(source, target)
			}
		}
		if source, ok := from.(StructType); ok {
			return source.StructName == target.StructName && len(target.TypeArgs) == 0
		}
		return false
	case ArrayType:
		if elem, ok := arrayElementType(from); ok {
			return invariantTypeEquivalent(elem, target.Element)
		}
		return false
	case RangeType:
		if rng, ok := from.(RangeType); ok {
			return invariantTypeEquivalent(rng.Element, target.Element)
		}
		if elem, ok := integerRangeElement(from); ok {
			return invariantTypeEquivalent(elem, target.Element)
		}
		return false
	case IteratorType:
		if iter, ok := from.(IteratorType); ok {
			return invariantTypeEquivalent(iter.Element, target.Element)
		}
		return false
	case MapType:
		if sourceMap, ok := from.(MapType); ok {
			return invariantTypeEquivalent(sourceMap.Key, target.Key) &&
				invariantTypeEquivalent(sourceMap.Value, target.Value)
		}
		return false
	case NullableType:
		if prim, ok := from.(PrimitiveType); ok && prim.Kind == PrimitiveNil {
			return true
		}
		if nullable, ok := from.(NullableType); ok {
			return invariantTypeEquivalent(nullable.Inner, target.Inner)
		}
		return typeFits(from, target.Inner)
	case UnionLiteralType:
		return unionAssignable(from, target)
	case UnionType:
		target = target.complete()
		if union, ok := from.(UnionType); ok {
			union = union.complete()
			if union.UnionName != "" && target.UnionName != "" && union.UnionName == target.UnionName {
				return invariantTypeEquivalent(union, target)
			}
			return unionLiteralAssignableToNamed(UnionLiteralType{Members: union.Variants}, target)
		}
		if literal, ok := from.(UnionLiteralType); ok {
			return unionLiteralAssignableToNamed(literal, target)
		}
		return memberAssignableToAny(from, target.Variants)
	case AppliedType:
		if applied, ok := from.(AppliedType); ok {
			return appliedTypesAssignable(applied, target)
		}
		if inst, ok := from.(StructInstanceType); ok {
			if name, ok := structName(target.Base); ok && inst.StructName == name {
				return invariantTypeArgumentsEquivalent(inst.TypeArgs, target.Arguments)
			}
		}
		if name, ok := structName(from); ok {
			if base, ok := target.Base.(StructType); ok && base.StructName == name {
				return true
			}
		}
		return false
	}

	switch source := from.(type) {
	case StructType:
		if name, ok := structName(to); ok {
			return source.StructName == name
		}
	case StructInstanceType:
		if target, ok := to.(StructInstanceType); ok {
			return invariantTypeEquivalent(source, target)
		}
		if target, ok := to.(AppliedType); ok {
			if _, isStruct := target.Base.(StructType); isStruct {
				return invariantTypeEquivalent(source, target)
			}
		}
	case AppliedType:
		if targetApplied, ok := to.(AppliedType); ok {
			return appliedTypesAssignable(source, targetApplied)
		}
		if name, ok := structName(to); ok {
			if base, ok := source.Base.(StructType); ok {
				return base.StructName == name
			}
		}
	case MapType:
		if targetMap, ok := to.(MapType); ok {
			return invariantTypeEquivalent(source.Key, targetMap.Key) &&
				invariantTypeEquivalent(source.Value, targetMap.Value)
		}
	case ArrayType:
		if elem, ok := arrayElementType(to); ok {
			return invariantTypeEquivalent(source.Element, elem)
		}
	case RangeType:
		if rng, ok := to.(RangeType); ok {
			return invariantTypeEquivalent(source.Element, rng.Element)
		}
	case IteratorType:
		if iter, ok := to.(IteratorType); ok {
			return invariantTypeEquivalent(source.Element, iter.Element)
		}
	case NullableType:
		// `?T` is `nil | T`: it fits only where both members fit. Able has no
		// flow narrowing, so `?T` never passes as `T`.
		return nullableMembersAssignable(source, func(member Type) bool {
			return typeFits(member, to)
		})
	case UnionLiteralType:
		if targetUnion, ok := to.(UnionLiteralType); ok {
			return unionAssignable(source, targetUnion)
		}
		if targetNamed, ok := to.(UnionType); ok {
			return unionLiteralAssignableToNamed(source, targetNamed)
		}
		for _, member := range source.Members {
			if !typeFits(member, to) {
				return false
			}
		}
		return true
	case UnionType:
		source = source.complete()
		if targetNamed, ok := to.(UnionType); ok {
			if source.UnionName != "" && targetNamed.UnionName != "" {
				return source.UnionName == targetNamed.UnionName &&
					invariantTypeEquivalent(source, targetNamed)
			}
			return unionLiteralAssignableToNamed(UnionLiteralType{Members: source.Variants}, targetNamed)
		}
		for _, variant := range source.Variants {
			if !typeFits(variant, to) {
				return false
			}
		}
		return len(source.Variants) != 0
	}

	return from.Name() == to.Name()
}

func literalAssignableTo(from, to Type) bool {
	if from == nil || to == nil {
		return false
	}
	from = normalizeSpecialType(from)
	to = normalizeSpecialType(to)
	if source, ok := from.(FloatType); ok && source.open != nil {
		if _, ok := to.(FloatType); ok {
			source.open.need(source, to)
			return true
		}
	}
	source, ok := from.(IntegerType)
	if !ok || source.Literal == nil {
		return false
	}
	if target, ok := to.(FloatType); ok {
		if source.Explicit || target.Suffix != "f32" && target.Suffix != "f64" {
			return false
		}
		source.open.need(source, to)
		return true
	}
	target, ok := to.(IntegerType)
	if !ok {
		return false
	}
	if source.Explicit {
		return source.Suffix == target.Suffix
	}
	bounds, ok := integerBounds[target.Suffix]
	if !ok {
		return source.Suffix == target.Suffix
	}
	if source.Literal.Cmp(bounds.min) < 0 || source.Literal.Cmp(bounds.max) > 0 {
		return false
	}
	source.open.need(source, to)
	return true
}

// ambiguousLiteralUnion reports a union of several number types of which none
// takes an i32: `1` may be either number of `u8 | u16`.
func ambiguousLiteralUnion(from, to Type) bool {
	if !isPendingIntegerLiteral(from) {
		return false
	}
	members, union := unionInferenceMembers(to)
	if !union {
		return false
	}
	integers, floats := 0, 0
	for _, member := range members {
		switch member := normalizeSpecialType(member).(type) {
		case IntegerType:
			if integerRangeWithin("i32", member.Suffix) {
				return false
			}
			integers++
		case FloatType:
			floats++
		case PrimitiveType, StructType, StructInstanceType, ArrayType:
		default:
			return false // a nested union, an interface or a type parameter
		}
	}
	return integers > 1 || integers == 0 && floats > 1
}

func integerRangeWithin(sourceSuffix, targetSuffix string) bool {
	sourceBounds, ok := integerBounds[sourceSuffix]
	if !ok {
		return false
	}
	targetBounds, ok := integerBounds[targetSuffix]
	if !ok {
		return false
	}
	return sourceBounds.min.Cmp(targetBounds.min) >= 0 && sourceBounds.max.Cmp(targetBounds.max) <= 0
}

func literalMismatchMessage(from, to Type) (string, bool) {
	if from == nil || to == nil {
		return "", false
	}
	from = normalizeSpecialType(from)
	to = normalizeSpecialType(to)
	switch actual := from.(type) {
	case ArrayType:
		if expected, ok := to.(ArrayType); ok {
			return literalMismatchMessage(actual.Element, expected.Element)
		}
	case MapType:
		if expected, ok := to.(MapType); ok {
			if msg, ok := literalMismatchMessage(actual.Key, expected.Key); ok {
				return msg, true
			}
			return literalMismatchMessage(actual.Value, expected.Value)
		}
	case RangeType:
		if expected, ok := to.(RangeType); ok {
			if msg, ok := literalMismatchMessage(actual.Element, expected.Element); ok {
				return msg, true
			}
			for _, bound := range actual.Bounds {
				if msg, ok := literalMismatchMessage(bound, expected.Element); ok {
					return msg, true
				}
			}
			return "", false
		}
	case IteratorType:
		if expected, ok := to.(IteratorType); ok {
			return literalMismatchMessage(actual.Element, expected.Element)
		}
	case FutureType:
		if expected, ok := to.(FutureType); ok {
			return literalMismatchMessage(actual.Result, expected.Result)
		}
	case NullableType:
		if expected, ok := to.(NullableType); ok {
			return literalMismatchMessage(actual.Inner, expected.Inner)
		}
	case UnionLiteralType:
		if expected, ok := to.(UnionLiteralType); ok {
			limit := len(actual.Members)
			if len(expected.Members) < limit {
				limit = len(expected.Members)
			}
			for i := 0; i < limit; i++ {
				if msg, ok := literalMismatchMessage(actual.Members[i], expected.Members[i]); ok {
					return msg, true
				}
			}
			return "", false
		}
		for _, member := range actual.Members {
			if msg, ok := literalMismatchMessage(member, to); ok {
				return msg, true
			}
		}
		return "", false
	}
	if expectedUnion, ok := to.(UnionLiteralType); ok {
		for _, member := range expectedUnion.Members {
			if msg, ok := literalMismatchMessage(from, member); ok {
				return msg, true
			}
		}
		return "", false
	}
	source, ok := from.(IntegerType)
	if !ok || source.Literal == nil {
		return "", false
	}
	if source.Explicit {
		if _, integerTarget := to.(IntegerType); integerTarget && !typeAssignable(source, to) {
			return fmt.Sprintf(
				"literal %s_%s has type %s, expected %s",
				source.Literal.String(),
				source.Suffix,
				source.Suffix,
				typeName(to),
			), true
		}
		if _, floatTarget := to.(FloatType); floatTarget && !typeAssignable(source, to) {
			return fmt.Sprintf(
				"literal %s_%s has type %s, expected %s",
				source.Literal.String(),
				source.Suffix,
				source.Suffix,
				typeName(to),
			), true
		}
		return "", false
	}
	target, ok := to.(IntegerType)
	if !ok {
		return "", false
	}
	bounds, ok := integerBounds[target.Suffix]
	if !ok {
		return "", false
	}
	value := new(big.Int).Set(source.Literal)
	if value.Cmp(bounds.min) < 0 || value.Cmp(bounds.max) > 0 {
		return fmt.Sprintf("literal %s does not fit in %s", value.String(), target.Suffix), true
	}
	return "", false
}

func normalizeResultReturn(actual, expected Type) (Type, bool) {
	if actual == nil {
		actual = PrimitiveType{Kind: PrimitiveNil}
	}
	if success, ok := resultSuccessType(expected); ok {
		if typeAssignable(actual, expected) {
			return actual, true
		}
		if typeFits(actual, success) {
			return expected, true
		}
		return actual, false
	}
	if typeAssignable(actual, expected) {
		return actual, true
	}
	return actual, false
}

func resultAppliedType(t Type) (AppliedType, bool) {
	applied, ok := t.(AppliedType)
	if !ok {
		return AppliedType{}, false
	}
	name, ok := structName(applied.Base)
	if !ok || name != "Result" {
		return AppliedType{}, false
	}
	if len(applied.Arguments) == 0 || applied.Arguments[0] == nil {
		return AppliedType{}, false
	}
	return applied, true
}

func resultSuccessType(t Type) (Type, bool) {
	if applied, ok := resultAppliedType(t); ok {
		return applied.Arguments[0], true
	}
	if union, ok := t.(UnionType); ok && union.UnionName == "Result" {
		if len(union.Variants) == 0 {
			return UnknownType{}, true
		}
		var successes []Type
		for _, variant := range union.Variants {
			if !isResultErrorVariant(variant) {
				successes = append(successes, variant)
			}
		}
		if len(successes) == len(union.Variants) {
			return nil, false // a program's own union that happens to be named Result
		}
		return buildUnionType(successes...), true
	}
	return nil, false
}

// resultArgument returns T of `!T`, however the type is represented.
func resultArgument(t Type) (Type, bool) {
	if name, ok := unionName(t); ok && name == "Result" {
		if arguments, known := namedUnionArguments(t); known && len(arguments) == 1 {
			return arguments[0], true
		}
	}
	return resultSuccessType(t)
}

func isResultErrorVariant(t Type) bool {
	if iface, _, ok := interfaceFromType(t); ok {
		return iface.InterfaceName == "Error"
	}
	if name, ok := structName(t); ok && name == "Error" {
		return true
	}
	return false
}

func mergeBranchTypes(types []Type) Type {
	var result Type = UnknownType{}
	for _, t := range types {
		if t == nil || isUnknownType(t) {
			continue
		}
		if isUnknownType(result) {
			result = t
			continue
		}
		if result.Name() != t.Name() {
			return UnknownType{}
		}
	}
	return result
}

func mergeCompatibleTypes(a, b Type) Type {
	if a == nil || isUnknownType(a) {
		if b == nil {
			return UnknownType{}
		}
		return b
	}
	if b == nil || isUnknownType(b) {
		return a
	}
	if typeFits(b, a) {
		return a
	}
	if typeFits(a, b) {
		return b
	}
	return UnknownType{}
}

func mergeCompatibleTypesSlice(types ...Type) Type {
	var result Type = UnknownType{}
	for _, t := range types {
		if t == nil {
			continue
		}
		result = mergeCompatibleTypes(result, t)
		if isUnknownType(result) && t != nil && !isUnknownType(t) {
			result = t
		}
	}
	if result == nil {
		return UnknownType{}
	}
	return result
}

func mergeTypesAllowUnion(a, b Type) Type {
	if a == nil || isUnknownType(a) {
		return b
	}
	if b == nil || isUnknownType(b) {
		return a
	}
	// Where values meet, numbers keep their types (spec 6.8, 8.1.1 E1); literals
	// have adopted their siblings' type by now.
	left, numeric := primitiveNumericTarget(a)
	right, both := primitiveNumericTarget(b)
	if numeric && both && !sameType(left, right) {
		return buildUnionType(left, right)
	}
	if typeFits(b, a) {
		return a
	}
	if typeFits(a, b) {
		return b
	}
	return buildUnionType(a, b)
}

func buildUnionType(types ...Type) Type {
	return normalizeUnionTypes(types)
}

func sameType(a, b Type) bool {
	return exactTypeEquivalent(a, b)
}

func normalizeSpecialType(t Type) Type {
	if t == nil {
		return nil
	}
	switch v := t.(type) {
	case AppliedType:
		if unionBase, ok := v.Base.(UnionType); ok {
			return instantiateUnionTypeArgs(unionBase, v.Arguments)
		}
		if iface, ok := v.Base.(InterfaceType); ok {
			if converted, ok := convertSpecialAppliedType(iface.InterfaceName, v.Arguments); ok {
				return converted
			}
		}
		if element, ok := integerRangeElement(v); ok {
			return RangeType{Element: element}
		}
		if name, ok := structName(v); ok {
			if converted, ok := convertSpecialAppliedType(name, v.Arguments); ok {
				return converted
			}
		}
	case StructType:
		if converted, ok := convertSpecialAppliedType(v.StructName, v.Positional); ok {
			return converted
		}
	case StructInstanceType:
		args := v.TypeArgs
		if len(args) == 0 {
			args = v.Positional
		}
		if converted, ok := convertSpecialAppliedType(v.StructName, args); ok {
			return converted
		}
	}
	return t
}

func convertSpecialAppliedType(name string, args []Type) (Type, bool) {
	switch name {
	case "Array":
		return ArrayType{Element: argumentOrUnknown(args, 0)}, true
	case "Iterator":
		return IteratorType{Element: argumentOrUnknown(args, 0)}, true
	case "Range":
		if len(args) == 0 {
			// The kernel's `Range` struct has i32 bounds.
			return RangeType{Element: IntegerType{Suffix: "i32"}}, true
		}
		return RangeType{Element: argumentOrUnknown(args, 0)}, true
	case "Map":
		return MapType{Key: argumentOrUnknown(args, 0), Value: argumentOrUnknown(args, 1)}, true
	case "HashMap":
		return MapType{Key: argumentOrUnknown(args, 0), Value: argumentOrUnknown(args, 1)}, true
	case "Future":
		return FutureType{Result: argumentOrUnknown(args, 0)}, true
	default:
		return nil, false
	}
}

func argumentOrUnknown(args []Type, idx int) Type {
	if idx >= 0 && idx < len(args) {
		if args[idx] != nil {
			return args[idx]
		}
	}
	return UnknownType{}
}

func appliedTypesAssignable(from, to AppliedType) bool {
	return invariantTypeEquivalent(from, to)
}

// nullableMembersAssignable reports whether both members of `?T` (`nil` and
// `T`) satisfy fits.
func nullableMembersAssignable(source NullableType, fits func(Type) bool) bool {
	return fits(PrimitiveType{Kind: PrimitiveNil}) && fits(source.Inner)
}

// memberAssignableToAny checks one source union member against a target
// union's members; a `?T` member must have both `nil` and `T` covered, possibly
// by different target members (`?i64` fits `i32 | i64 | nil`).
func memberAssignableToAny(from Type, targets []Type) bool {
	if nullable, ok := from.(NullableType); ok {
		return nullableMembersAssignable(nullable, func(member Type) bool {
			return memberAssignableToAny(member, targets)
		})
	}
	return typeAssignableToAny(from, targets)
}

func unionAssignable(from Type, to UnionLiteralType) bool {
	if union, ok := from.(UnionType); ok && len(union.complete().Variants) != 0 && !typeAssignableToAny(from, to.Members) {
		from = UnionLiteralType{Members: union.complete().Variants}
	}
	if union, ok := from.(UnionLiteralType); ok {
		for _, member := range union.Members {
			if !memberAssignableToAny(member, to.Members) {
				return false
			}
		}
		return true
	}
	return memberAssignableToAny(from, to.Members)
}

func unionLiteralAssignableToNamed(source UnionLiteralType, target UnionType) bool {
	target = target.complete()
	if len(target.Variants) == 0 {
		return true
	}
	for _, member := range source.Members {
		if !memberAssignableToAny(member, target.Variants) {
			return false
		}
	}
	return true
}

func typeAssignableToAny(from Type, targets []Type) bool {
	for _, target := range targets {
		if typeFits(from, target) {
			return true
		}
	}
	return false
}
