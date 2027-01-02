package typechecker

import "slices"

// A parameter of type `F X` is less specific than one that names the
// constructor (`Array X`) and more specific than a bare type parameter (spec
// 7.1.6, "Overloads"). Signatures with one are compared position by position.

func appliesConstructorParameter(fn FunctionType) bool {
	found := false
	for _, param := range fn.Params {
		eachConstructorApplication(param, func(string, AppliedType) { found = true })
	}
	return found
}

// patternsWithin reports that each of params accepts only what the one of
// others in its place accepts.
func patternsWithin(params, others []Type) bool {
	if len(params) != len(others) {
		return false
	}
	for i := range params {
		if !patternWithin(params[i], others[i]) {
			return false
		}
	}
	return true
}

func patternWithin(typ, other Type) bool {
	typ, other = expandAliasForUnion(typ), expandAliasForUnion(other)
	if _, open := other.(TypeParameterType); open {
		return true
	}
	if _, open := typ.(TypeParameterType); open {
		return false
	}
	name, args := appliedPattern(typ)
	otherName, otherArgs := appliedPattern(other)
	_, parameter := name.(TypeParameterType)
	if _, open := otherName.(TypeParameterType); open {
		_, last, ok := DivideArguments(args, len(otherArgs))
		return ok && patternsWithin(last, otherArgs)
	}
	if parameter {
		return false
	}
	if name != nil && otherName != nil && formatType(name) == formatType(otherName) {
		return patternsWithin(args, otherArgs)
	}
	return typesEquivalentForSignature(typ, other) || !slices.ContainsFunc([]Type{typ, other}, typeUsesParameters) && typeAssignable(typ, other)
}

func typeUsesParameters(typ Type) bool {
	return typeMentionsParameters(typ, map[string]bool{anyParameter: true})
}

// appliedPattern is the name that a type applies, and its arguments.
func appliedPattern(typ Type) (Type, []Type) {
	switch t := typ.(type) {
	case ArrayType:
		return StructType{StructName: "Array"}, []Type{t.Element}
	case FutureType:
		return StructType{StructName: "Future"}, []Type{t.Result}
	case UnionType:
		if t.declared != nil {
			return *t.declared, t.arguments
		}
	case AppliedType:
		base, args, _ := flattenAppliedType(t)
		return base, args
	}
	return nil, nil
}
