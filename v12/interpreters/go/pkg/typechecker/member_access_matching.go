package typechecker

import "slices"

func extendImplementationSubstitution(subst map[string]Type, iface InterfaceType, args []Type) {
	if subst == nil {
		return
	}
	if len(iface.TypeParams) == 0 {
		return
	}
	for idx, param := range iface.TypeParams {
		if param.Name == "" {
			continue
		}
		var arg Type = UnknownType{}
		if idx < len(args) && args[idx] != nil {
			arg = substituteType(args[idx], subst)
		}
		if existing, ok := subst[param.Name]; ok && !isUnknownType(existing) {
			continue
		}
		subst[param.Name] = arg
	}
}

func matchMethodTarget(object Type, target Type, params []GenericParamSpec) (map[string]Type, int, bool) {
	if isStringStructType(object) && isPrimitiveStringType(target) {
		return nil, 0, true
	}
	if isStringStructType(target) && isPrimitiveStringType(object) {
		return nil, 0, true
	}
	if objPrim, ok := object.(PrimitiveType); ok {
		if targetPrim, ok := target.(PrimitiveType); ok && targetPrim.Kind == objPrim.Kind {
			return nil, 0, true
		}
	}
	if objInt, ok := object.(IntegerType); ok {
		if targetInt, ok := target.(IntegerType); ok && targetInt.Suffix == objInt.Suffix {
			return nil, 0, true
		}
	}
	if objFloat, ok := object.(FloatType); ok {
		if targetFloat, ok := target.(FloatType); ok && targetFloat.Suffix == objFloat.Suffix {
			return nil, 0, true
		}
	}
	if ranges, ok := target.(RangeType); ok { // of a named `impl I for Range T`
		ranged, ok := normalizeSpecialType(object).(RangeType)
		if !ok {
			return nil, 0, false
		}
		subst := make(map[string]Type)
		ok, score := matchTypeArgument(ranged.Element, ranges.Element, subst)
		if !ok {
			return nil, 0, false
		}
		return finalizeMatchResult(subst, params, score)
	}
	if _, ok := target.(TypeParameterType); ok {
		subst := make(map[string]Type)
		ok, score := matchTypeArgument(object, target, subst)
		if !ok {
			return nil, 0, false
		}
		return finalizeMatchResult(subst, params, score)
	}
	if targetFunction, ok := target.(FunctionType); ok {
		if _, function := object.(FunctionType); !function {
			return nil, 0, false
		}
		subst := make(map[string]Type)
		ok, score := matchTypeArgument(object, targetFunction, subst)
		if !ok {
			return nil, 0, false
		}
		return finalizeMatchResult(subst, params, score)
	}
	if nullable, ok := target.(NullableType); ok {
		// A union declared with a name is a type of its own (spec 10.2.5).
		if info, ok := structInfoFromType(object); ok && info.isUnion {
			return nil, 0, false
		}
		inner, hasNil := withoutNilMember(object)
		if !hasNil {
			return nil, 0, false
		}
		subst := make(map[string]Type)
		ok, score := matchTypeArgument(inner, nullable.Inner, subst)
		if !ok {
			return nil, 0, false
		}
		return finalizeMatchResult(subst, params, score)
	}
	if targetUnion, ok := target.(UnionLiteralType); ok {
		return matchUnionLiteralTarget(object, targetUnion, params)
	}
	if targetFn, ok := target.(FunctionType); ok {
		subst := make(map[string]Type)
		ok, score := matchFunctionArgument(object, targetFn, subst)
		if !ok {
			return nil, 0, false
		}
		return finalizeMatchResult(subst, params, score)
	}
	objInfo, ok := structInfoFromType(object)
	if !ok {
		return nil, 0, false
	}
	targetInfo, ok := structInfoFromType(target)
	if !ok {
		return nil, 0, false
	}
	if targetInfo.name == "" || objInfo.name == "" || targetInfo.name != objInfo.name || targetInfo.isUnion != objInfo.isUnion || targetInfo.isNullable != objInfo.isNullable {
		return nil, 0, false
	}
	subst := make(map[string]Type)
	score := 0
	if targetInfo.isUnion {
		ok, score := matchNamedUnion(object, target, subst)
		if !ok {
			return nil, 0, false
		}
		return finalizeMatchResult(subst, params, score)
	}
	for idx, targetArg := range targetInfo.args {
		var objArg Type
		if idx < len(objInfo.args) {
			objArg = objInfo.args[idx]
		}
		ok, argScore := matchTypeArgument(objArg, targetArg, subst)
		if !ok {
			return nil, 0, false
		}
		score += argScore
	}
	return finalizeMatchResult(subst, params, score)
}

func isPrimitiveStringType(t Type) bool {
	prim, ok := t.(PrimitiveType)
	return ok && prim.Kind == PrimitiveString
}

func isStringStructType(t Type) bool {
	name, ok := structName(t)
	return ok && name == "String"
}

// withoutNilMember is the A | B of `nil | A | B`, which is `?(A | B)`; false
// for a type without nil.
func withoutNilMember(t Type) (Type, bool) {
	if nullable, ok := t.(NullableType); ok {
		return nullable.Inner, true
	}
	members := equalityUnionMembers(t)
	rest := slices.DeleteFunc(slices.Clone(members), isNilType)
	if len(rest) == 0 || len(rest) == len(members) {
		return nil, false
	}
	return normalizeUnionTypes(rest), true
}

func matchTypeArgument(actual Type, pattern Type, subst map[string]Type) (bool, int) {
	if pattern == nil || isUnknownType(pattern) {
		return true, 0
	}
	if actual == nil || isUnknownType(actual) {
		return true, 0
	}
	if want, got, built := builtinArguments(pattern, actual); built {
		if len(want) != len(got) {
			return false, 0
		}
		score := 0
		for i := range want {
			ok, s := matchTypeArgument(got[i], want[i], subst)
			if !ok {
				return false, 0
			}
			score += s
		}
		return true, score
	}
	switch p := pattern.(type) {
	case TypeParameterType:
		if p.ParameterName == "" {
			return true, 0
		}
		if existing, ok := subst[p.ParameterName]; ok {
			if !typesEquivalentForSignature(existing, actual) {
				return false, 0
			}
			return true, 0
		}
		subst[p.ParameterName] = actual
		if actual == nil || isUnknownType(actual) {
			return true, 0
		}
		return true, 1
	case NullableType:
		inner, ok := withoutNilMember(actual)
		if !ok {
			return false, 0
		}
		return matchTypeArgument(inner, p.Inner, subst)
	case AppliedType:
		av, ok := actual.(AppliedType)
		if instance, literal := actual.(StructInstanceType); literal {
			// `Box i32 { ... }`, whose type arguments may still be open.
			av, ok = AppliedType{Base: StructType{StructName: instance.StructName}, Arguments: instance.TypeArgs}, true
			if len(av.Arguments) == 0 {
				av.Arguments = make([]Type, len(p.Arguments))
			}
		}
		if !ok {
			return matchBuiltinTypeArgument(actual, p, subst)
		}
		if !nominalBasesCompatible(av.Base, p.Base) {
			return false, 0
		}
		if len(p.Arguments) != len(av.Arguments) {
			return false, 0
		}
		score := 0
		for i := range p.Arguments {
			ok, s := matchTypeArgument(av.Arguments[i], p.Arguments[i], subst)
			if !ok {
				return false, 0
			}
			score += s
		}
		return true, score
	case UnionType:
		name, ok := unionName(actual)
		if !ok || name != p.UnionName {
			return false, 0
		}
		return matchNamedUnion(actual, p, subst)
	case StructType:
		name, ok := structName(actual)
		if !ok || name != p.StructName {
			return false, 0
		}
		return true, 0
	case StructInstanceType:
		name, ok := structName(actual)
		if !ok || name != p.StructName {
			return false, 0
		}
		return true, 0
	case FunctionType:
		return matchFunctionArgument(actual, p, subst)
	case UnionLiteralType:
		if actualUnion, ok := actual.(UnionLiteralType); ok {
			return matchUnionMembers(actualUnion.Members, p.Members, subst)
		}
	}
	if typesEquivalentForSignature(actual, pattern) {
		return true, 0
	}
	return matchBuiltinTypeArgument(actual, pattern, subst)
}

// matchNamedUnion matches two uses of one named union. An applied union
// (`Expr i32`) carries its arguments in its members' types only.
func matchNamedUnion(actual, pattern Type, subst map[string]Type) (bool, int) {
	// The arguments decide where they are known: a union that contains itself
	// (`union Tree = i64 | Array Tree`) has no finite list of members to match.
	have, haveKnown := namedUnionArguments(actual)
	want, wantKnown := namedUnionArguments(pattern)
	if !haveKnown || !wantKnown || len(have) != len(want) {
		have, want = namedUnionMembers(actual), namedUnionMembers(pattern)
	}
	if len(have) != len(want) {
		return true, 0
	}
	score := 0
	for i := range want {
		ok, s := matchTypeArgument(have[i], want[i], subst)
		if !ok {
			return false, 0
		}
		score += s
	}
	return true, min(score, 1)
}

// namedUnionArguments lists the type arguments of a named union, and reports
// whether they are known: a generic union may be written without them.
func namedUnionArguments(t Type) ([]Type, bool) {
	switch union := t.(type) {
	case UnionType:
		if len(union.arguments) != 0 {
			return union.arguments, true
		}
		return nil, len(union.TypeParams) == 0 && (union.declared == nil || len(union.declared.TypeParams) == 0)
	case AppliedType:
		_, ok := union.Base.(UnionType)
		return union.Arguments, ok
	}
	return nil, false
}

func namedUnionMembers(t Type) []Type {
	switch union := t.(type) {
	case UnionType:
		return union.complete().Variants
	case AppliedType:
		base, ok := union.Base.(UnionType)
		if !ok {
			return nil
		}
		if len(base.Variants) == 0 {
			return instantiateUnionTypeArgs(base, union.Arguments).complete().Variants
		}
		arguments := make(map[string]Type, len(base.TypeParams))
		for i, param := range base.TypeParams {
			if i < len(union.Arguments) {
				arguments[param.Name] = union.Arguments[i]
			}
		}
		return substituteType(base, arguments).(UnionType).Variants
	}
	return nil
}

// matchBuiltinTypeArgument matches the arguments of a type with a form of its
// own (`Array A`, `Iterator A`): an array value's type and the written name
// can be represented differently.
func matchBuiltinTypeArgument(actual, pattern Type, subst map[string]Type) (bool, int) {
	have, ok := structInfoFromType(normalizeSpecialType(actual))
	want, known := structInfoFromType(normalizeSpecialType(pattern))
	if !ok || !known || have.isUnion || want.isUnion || have.isNullable || want.isNullable ||
		have.name != want.name || len(have.args) != len(want.args) || len(want.args) == 0 {
		return false, 0
	}
	score := 0
	for i := range want.args {
		ok, s := matchTypeArgument(have.args[i], want.args[i], subst)
		if !ok {
			return false, 0
		}
		score += s
	}
	return true, score
}

// builtinArguments pairs the type arguments of a built-in generic pattern
// (`Array T`, `Future T`, ...) with those of the actual type, whichever of
// their encodings either uses. got is empty for another type.
func builtinArguments(pattern, actual Type) (want, got []Type, built bool) {
	if success, ok := resultArgument(pattern); ok {
		if value, ok := resultArgument(actual); ok {
			got = []Type{value}
		}
		return []Type{success}, got, true
	}
	actual = normalizeSpecialType(actual)
	switch p := normalizeSpecialType(pattern).(type) {
	case ArrayType:
		if a, ok := actual.(ArrayType); ok {
			got = []Type{a.Element}
		}
		return []Type{p.Element}, got, true
	case IteratorType:
		if a, ok := actual.(IteratorType); ok {
			got = []Type{a.Element}
		}
		return []Type{p.Element}, got, true
	case RangeType:
		if a, ok := actual.(RangeType); ok {
			got = []Type{a.Element}
		}
		return []Type{p.Element}, got, true
	case FutureType:
		if a, ok := actual.(FutureType); ok {
			got = []Type{a.Result}
		}
		return []Type{p.Result}, got, true
	case MapType:
		if a, ok := actual.(MapType); ok {
			got = []Type{a.Key, a.Value}
		}
		return []Type{p.Key, p.Value}, got, true
	}
	return nil, nil, false
}

// matchFunctionArgument matches a function type against a pattern such as
// `A -> R` (`impl<A, R> Apply A R for (A -> R)`).
func matchFunctionArgument(actual Type, pattern FunctionType, subst map[string]Type) (bool, int) {
	fn, ok := actual.(FunctionType)
	if !ok || len(fn.Params) != len(pattern.Params) || len(fn.TypeParams) != 0 {
		return false, 0
	}
	score := 1
	for i, param := range pattern.Params {
		ok, s := matchTypeArgument(fn.Params[i], param, subst)
		if !ok {
			return false, 0
		}
		score += s
	}
	ok, s := matchTypeArgument(fn.Return, pattern.Return, subst)
	return ok, score + s
}

// matchUnionLiteralTarget matches the union itself: what is defined for a union
// does not serve its members (spec 10.2.5).
func matchUnionLiteralTarget(object Type, target UnionLiteralType, params []GenericParamSpec) (map[string]Type, int, bool) {
	union, ok := resultAsUnion(object).(UnionLiteralType)
	if !ok {
		return nil, 0, false
	}
	subst := make(map[string]Type)
	matched, score := matchUnionMembers(union.Members, target.Members, subst)
	if !matched {
		return nil, 0, false
	}
	return finalizeMatchResult(subst, params, score)
}

func finalizeMatchResult(subst map[string]Type, params []GenericParamSpec, score int) (map[string]Type, int, bool) {
	if len(subst) == 0 {
		subst = nil
	}
	subst = ensureTypeParams(subst, params)
	if subst == nil || len(subst) == 0 {
		return nil, score, true
	}
	return subst, score, true
}

func ensureTypeParams(subst map[string]Type, params []GenericParamSpec) map[string]Type {
	if len(params) == 0 {
		return subst
	}
	if subst == nil {
		subst = make(map[string]Type)
	}
	for _, param := range params {
		if param.Name == "" {
			continue
		}
		if _, ok := subst[param.Name]; !ok {
			subst[param.Name] = UnknownType{}
		}
	}
	if len(subst) == 0 {
		return nil
	}
	return subst
}

func nominalBasesCompatible(actual Type, pattern Type) bool {
	if pattern == nil {
		return true
	}
	if actual == nil {
		return false
	}
	switch pb := pattern.(type) {
	case StructType:
		name, ok := structName(actual)
		return ok && name == pb.StructName
	case StructInstanceType:
		name, ok := structName(actual)
		return ok && name == pb.StructName
	case UnionType:
		name, ok := unionName(actual)
		return ok && name == pb.UnionName
	case InterfaceType:
		if iface, ok := actual.(InterfaceType); ok {
			return iface.InterfaceName == pb.InterfaceName
		}
	default:
		return typesEquivalentForSignature(actual, pattern)
	}
	return false
}

type structInfo struct {
	name       string
	args       []Type
	isUnion    bool
	isNullable bool
}

func structInfoFromType(t Type) (structInfo, bool) {
	switch v := t.(type) {
	case StructType:
		return structInfo{name: v.StructName}, v.StructName != ""
	case StructInstanceType:
		return structInfo{name: v.StructName, args: v.TypeArgs}, v.StructName != ""
	case UnionType:
		return structInfo{name: v.UnionName, isUnion: true}, v.UnionName != ""
	case NullableType:
		return structInfo{name: nullableTypeLabel, args: []Type{v.Inner}, isNullable: true}, true
	case AppliedType:
		if baseName, ok := structName(v.Base); ok {
			if ranged, ok := normalizeSpecialType(v).(RangeType); ok {
				return structInfo{name: rangeStructName(ranged), args: v.Arguments}, true
			}
			return structInfo{name: baseName, args: v.Arguments}, true
		}
		if unionName, ok := unionName(v.Base); ok {
			return structInfo{name: unionName, args: v.Arguments, isUnion: true}, true
		}
	case ArrayType:
		return structInfo{name: "Array", args: []Type{v.Element}}, true
	case IteratorType:
		return structInfo{name: "Iterator", args: []Type{v.Element}}, true
	case RangeType:
		return structInfo{name: rangeStructName(v), args: []Type{v.Element}}, true
	case FutureType:
		return structInfo{name: "Future", args: []Type{v.Result}}, true
	case MapType:
		return structInfo{name: "Map", args: []Type{v.Key, v.Value}}, true
	case AliasType:
		return structInfoFromType(v.Target)
	}
	return structInfo{}, false
}

func cloneTypeMap(src map[string]Type) map[string]Type {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]Type, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}
