package typechecker

import "able/interpreter-go/pkg/ast"

// patternSubjectStruct finds the struct a pattern destructures in subject. A
// pattern without a type name matches every member that has its fields (spec
// 5.2.3), so a field it binds has the union of those members' field types.
// When no member has them all, the first struct member is returned for the
// caller to report the missing field.
func (c *Checker) patternSubjectStruct(subject Type, pat *ast.StructPattern) (StructType, bool) {
	components, known := c.patternCoverageComponents(subject)
	if !known {
		return StructType{}, false
	}
	named := pat.StructType != nil && pat.StructType.Name != ""
	if !named && c.mayHoldAnyStruct(subject) {
		return StructType{}, false
	}
	var first, result StructType
	matched, structs := 0, 0
	for _, component := range components {
		info, ok := patternCoverageStruct(component)
		if !ok || named && !c.structPatternNames(pat, info) {
			continue
		}
		if structs++; structs == 1 {
			first = info
		}
		if !named && !structPatternShapeMatches(pat, info) {
			continue
		}
		if matched++; matched == 1 {
			result = info
			continue
		}
		result = mergeStructFields(result, info)
	}
	if matched == 0 {
		return first, structs > 0
	}
	return result, true
}

// mayHoldAnyStruct reports a type with an open member (an interface or type
// parameter): no struct pattern is impossible against it (spec 5.2.8).
func (c *Checker) mayHoldAnyStruct(typ Type) bool {
	components, known := c.patternCoverageComponents(typ)
	if !known {
		return false
	}
	for _, component := range components {
		if openPatternComponent(component) {
			return true
		}
	}
	return false
}

// structPatternNames reports whether the pattern's type name, possibly an
// alias, denotes info.
func (c *Checker) structPatternNames(pat *ast.StructPattern, info StructType) bool {
	name := pat.StructType.Name
	if named, ok := c.lookupStructType(name); ok && named.StructName != "" {
		name = named.StructName // through an alias such as `type Present T = Some T`
	}
	return unqualifiedName(name) == unqualifiedName(info.StructName)
}

// structPatternShapeMatches reports whether info has every field a pattern
// without a type name mentions.
func structPatternShapeMatches(pat *ast.StructPattern, info StructType) bool {
	if pat.IsPositional || len(info.Positional) > 0 {
		return len(pat.Fields) == len(info.Positional)
	}
	for _, field := range pat.Fields {
		if field == nil || field.FieldName == nil {
			continue
		}
		if _, ok := info.Fields[field.FieldName.Name]; !ok {
			return false
		}
	}
	return true
}

func mergeStructFields(left, right StructType) StructType {
	merged := StructType{StructName: left.StructName, Fields: map[string]Type{}}
	for name, typ := range left.Fields {
		if other, ok := right.Fields[name]; ok {
			merged.Fields[name] = buildUnionType(typ, other)
		}
	}
	for i := 0; i < len(left.Positional) && i < len(right.Positional); i++ {
		merged.Positional = append(merged.Positional, buildUnionType(left.Positional[i], right.Positional[i]))
	}
	return merged
}

// instantiateStructFields substitutes a generic struct's type arguments into
// its field types.
func instantiateStructFields(info StructType, arguments []Type) StructType {
	subst := make(map[string]Type, len(info.TypeParams))
	for i, param := range info.TypeParams {
		if param.Name != "" && i < len(arguments) && arguments[i] != nil {
			subst[param.Name] = arguments[i]
		}
	}
	if len(subst) == 0 {
		return info
	}
	fields := make(map[string]Type, len(info.Fields))
	for name, typ := range info.Fields {
		fields[name] = substituteType(typ, subst)
	}
	positional := make([]Type, len(info.Positional))
	for i, typ := range info.Positional {
		positional[i] = substituteType(typ, subst)
	}
	info.Fields, info.Positional = fields, positional
	return info
}
