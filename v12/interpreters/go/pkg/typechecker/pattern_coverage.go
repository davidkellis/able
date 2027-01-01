package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"slices"
)

// PatternCoverageFact records positive control-flow facts proven by the
// checker. Absence from the map means lowering must preserve its dynamic
// fallback.
type PatternCoverageFact struct {
	Exhaustive bool
}

// PatternCoverageMap keeps semantic facts outside the canonical AST.
type PatternCoverageMap map[ast.Node]PatternCoverageFact

// Clone returns an independent fact map.
func (m PatternCoverageMap) Clone() PatternCoverageMap {
	if m == nil {
		return nil
	}
	out := make(PatternCoverageMap, len(m))
	for node, fact := range m {
		out[node] = fact
	}
	return out
}

func (c *Checker) recordPatternCoverage(env *Environment, node ast.Node, subject Type, clauses []*ast.MatchClause) {
	if c == nil || node == nil {
		return
	}
	for _, clause := range clauses {
		if clause != nil && clause.Guard == nil && c.patternUniversallyIrrefutable(env, clause.Pattern) {
			c.patternCoverage[node] = PatternCoverageFact{Exhaustive: true}
			return
		}
	}

	components, known := c.patternCoverageComponents(subject)
	if !known || len(components) == 0 {
		return
	}
	covered := make([]bool, len(components))
	var joint jointCoverage
	for _, clause := range clauses {
		if clause == nil || clause.Guard != nil || clause.Pattern == nil {
			continue
		}
		for idx, component := range components {
			if covered[idx] {
				continue
			}
			if c.clauseCovers(env, &joint, clause.Pattern, component) {
				covered[idx] = true
			}
		}
	}
	for _, componentCovered := range covered {
		if !componentCovered {
			return
		}
	}
	c.patternCoverage[node] = PatternCoverageFact{Exhaustive: true}
}

func (c *Checker) patternUniversallyIrrefutable(env *Environment, pattern ast.Pattern) bool {
	switch pat := pattern.(type) {
	case *ast.WildcardPattern:
		return pat != nil
	case *ast.Identifier:
		return pat != nil && pat.Name != "void" && !c.identifierPatternIsSingleton(env, pat.Name)
	default:
		return false
	}
}

func (c *Checker) patternIrrefutableForType(env *Environment, pattern ast.Pattern, subject Type) bool {
	if pattern == nil || subject == nil {
		return false
	}
	if isUnknownType(subject) {
		return c.patternUniversallyIrrefutable(env, pattern) // a name takes any value
	}
	switch pat := pattern.(type) {
	case *ast.WildcardPattern:
		return pat != nil
	case *ast.Identifier:
		if pat == nil {
			return false
		}
		if pat.Name == "void" {
			return isVoidType(unwrapPatternCoverageAlias(subject))
		}
		if !c.identifierPatternIsSingleton(env, pat.Name) {
			return true
		}
		name, ok := structName(unwrapPatternCoverageAlias(subject))
		return ok && name == c.singletonPatternStructName(env, pat.Name)
	case *ast.TypedPattern:
		if pat == nil || pat.Pattern == nil || pat.TypeAnnotation == nil {
			return false
		}
		annotation := c.resolveTypeReference(pat.TypeAnnotation)
		if annotation == nil || isUnknownType(annotation) || !c.patternAnnotationAccepts(subject, annotation) {
			return false
		}
		if !annotationCoversComponent(annotation, subject) || pat.Tests && !c.numberHeld(subject, annotation) {
			return false
		}
		return c.patternIrrefutableForType(env, pat.Pattern, subject)
	case *ast.StructPattern:
		return c.structPatternIrrefutableForType(env, pat, subject)
	case *ast.ArrayPattern:
		// `[...]` and `[...rest]` match every array (spec 5.2.5).
		_, isArray := arrayElementType(normalizeSpecialType(unwrapPatternCoverageAlias(subject)))
		return pat != nil && isArray && len(pat.Elements) == 0 && pat.RestPattern != nil
	case *ast.LiteralPattern:
		if pat == nil {
			return false
		}
		_, nilPattern := pat.Literal.(*ast.NilLiteral)
		primitive, nilSubject := normalizeSpecialType(unwrapPatternCoverageAlias(subject)).(PrimitiveType)
		return nilPattern && nilSubject && primitive.Kind == PrimitiveNil
	default:
		return false
	}
}

func (c *Checker) identifierPatternIsSingleton(env *Environment, name string) bool {
	if c == nil || name == "" || name == "_" {
		return false
	}
	for scope := env; scope != nil && scope != c.global; scope = scope.parent {
		if typ, ok := scope.symbols[name]; ok {
			// An import binds the struct itself; a local binding shadows it.
			nominal, isStruct := structName(unwrapPatternCoverageAlias(typ))
			_, isDefinition := typ.(StructType)
			return isStruct && isDefinition && (nominal == name || scope.typeNamespaces[name])
		}
	}
	if c.global == nil {
		return false
	}
	typ, ok := c.global.Lookup(name)
	if !ok || typ == nil {
		return false
	}
	nominal, ok := structName(unwrapPatternCoverageAlias(typ))
	if ok && nominal == name {
		return true
	}
	// A package-level or imported name for a singleton value (`First := Red`,
	// `type First = Red`) is a value pattern too.
	info, isStruct := patternCoverageStruct(typ)
	return isStruct && len(info.Fields) == 0 && len(info.Positional) == 0 && info.StructName != ""
}

func (c *Checker) structPatternIrrefutableForType(env *Environment, pattern *ast.StructPattern, subject Type) bool {
	if pattern == nil {
		return false
	}
	info, ok := patternCoverageStruct(subject)
	if !ok {
		return false
	}
	if pattern.StructType != nil && pattern.StructType.Name != "" && !c.structPatternNames(pattern, subject, info) {
		return false
	}

	positional := pattern.IsPositional || len(info.Positional) > 0
	if positional {
		if len(pattern.Fields) != len(info.Positional) {
			return false
		}
		for idx, field := range pattern.Fields {
			if !c.structFieldPatternIrrefutable(env, field, info.Positional[idx]) {
				return false
			}
		}
		return true
	}

	for _, field := range pattern.Fields {
		if field == nil || field.FieldName == nil || field.FieldName.Name == "" {
			return false
		}
		fieldType, ok := info.Fields[field.FieldName.Name]
		if !ok || !c.structFieldPatternIrrefutable(env, field, fieldType) {
			return false
		}
	}
	return true
}

func (c *Checker) structFieldPatternIrrefutable(env *Environment, field *ast.StructPatternField, fieldType Type) bool {
	if field == nil || fieldType == nil {
		return false
	}
	if isUnknownType(fieldType) {
		return field.Pattern == nil || c.patternUniversallyIrrefutable(env, field.Pattern)
	}
	if field.TypeAnnotation != nil && !inferredTypeAnnotation(field.TypeAnnotation) {
		annotation := c.resolveTypeReference(field.TypeAnnotation)
		if annotation == nil || isUnknownType(annotation) || !c.patternAnnotationAccepts(fieldType, annotation) {
			return false
		}
	}
	if field.Pattern != nil && !c.patternIrrefutableForType(env, field.Pattern, fieldType) {
		return false
	}
	return true
}

// appliedStructDeclaration is an applied struct, or a literal's instance, whose
// fields are known. A kernel type such as `HashMap K V` has them where its declaration is
// in scope; normalizeSpecialType would drop them.
func appliedStructDeclaration(typ Type) (StructType, bool) {
	if instance, ok := typ.(StructInstanceType); ok && len(instance.Fields) > 0 {
		return StructType{StructName: instance.StructName, Package: instance.Package, Fields: instance.Fields}, true
	}
	applied, ok := typ.(AppliedType)
	if !ok {
		return StructType{}, false
	}
	base, ok := unwrapPatternCoverageAlias(applied.Base).(StructType)
	if !ok || len(base.Fields) == 0 {
		return StructType{}, false
	}
	return instantiateStructFields(base, applied.Arguments), true
}

func patternCoverageStruct(typ Type) (StructType, bool) {
	if info, ok := appliedStructDeclaration(unwrapPatternCoverageAlias(typ)); ok {
		return info, true
	}
	switch value := normalizeSpecialType(unwrapPatternCoverageAlias(typ)).(type) {
	case StructType:
		return value, true
	case StructInstanceType:
		return StructType{
			StructName: value.StructName, Package: value.Package,
			Fields:     value.Fields,
			Positional: value.Positional,
		}, true
	case AppliedType:
		if base, ok := unwrapPatternCoverageAlias(value.Base).(StructType); ok {
			return instantiateStructFields(base, value.Arguments), true
		}
	}
	return StructType{}, false
}

func (c *Checker) patternCoverageComponents(typ Type) ([]Type, bool) {
	if typ == nil || isUnknownType(typ) {
		return nil, false
	}
	typ = unwrapPatternCoverageAlias(typ)
	if _, declared := appliedStructDeclaration(typ); !declared {
		typ = normalizeSpecialType(typ)
	}
	var components []Type
	switch value := typ.(type) {
	case UnionLiteralType:
		for _, member := range value.Members {
			nested, ok := c.patternCoverageComponents(member)
			if !ok {
				return nil, false
			}
			components = appendPatternCoverageComponents(components, nested...)
		}
	case UnionType:
		for _, member := range value.complete().Variants {
			nested, ok := c.patternCoverageComponents(member)
			if !ok {
				return nil, false
			}
			components = appendPatternCoverageComponents(components, nested...)
		}
	case NullableType:
		components = append(components, PrimitiveType{Kind: PrimitiveNil})
		nested, ok := c.patternCoverageComponents(value.Inner)
		if !ok {
			return nil, false
		}
		components = appendPatternCoverageComponents(components, nested...)
	case AppliedType:
		// `!T` is a language-level Result boundary even when a loader has not
		// imported the canonical Result union declaration into this module.
		// Preserve that syntax contract without general named-nominal rules.
		if name, ok := structName(value.Base); ok && name == "Result" && len(value.Arguments) == 1 {
			success, successKnown := c.patternCoverageComponents(value.Arguments[0])
			if !successKnown {
				return nil, false
			}
			failure, failureKnown := c.patternCoverageComponents(c.lookupErrorType())
			if !failureKnown {
				return nil, false
			}
			components = appendPatternCoverageComponents(components, success...)
			components = appendPatternCoverageComponents(components, failure...)
		} else {
			components = append(components, typ)
		}
	default:
		components = append(components, typ)
	}
	return components, len(components) > 0
}

// remainingMember finds the member of a union subject that is itself a union
// with exactly the remaining alternatives: after `case b: Bad`, a catch-all of
// `Bad | Lev` binds a Lev.
func (c *Checker) remainingMember(subject Type, remaining []Type) (Type, bool) {
	var members []Type
	switch value := unwrapPatternCoverageAlias(subject).(type) {
	case UnionLiteralType:
		members = value.Members
	case UnionType:
		members = value.complete().Variants
	case NullableType:
		members = []Type{value.Inner}
	case AppliedType:
		if success, ok := resultSuccessType(value); ok {
			members = []Type{success}
		}
	}
	for _, member := range members {
		parts, known := c.patternCoverageComponents(member)
		if !known || len(parts) < 2 {
			continue
		}
		if len(parts) == len(remaining) && len(appendPatternCoverageComponents(remaining[:len(remaining):len(remaining)], parts...)) == len(remaining) {
			return member, true
		}
		if nested, found := c.remainingMember(member, remaining); found {
			return nested, true
		}
	}
	return nil, false
}

func appendPatternCoverageComponents(existing []Type, additions ...Type) []Type {
	for _, addition := range additions {
		if addition == nil || isUnknownType(addition) {
			continue
		}
		duplicate := false
		for _, current := range existing {
			if sameType(current, addition) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			existing = append(existing, addition)
		}
	}
	return existing
}

func unwrapPatternCoverageAlias(typ Type) Type {
	for depth := 0; depth < 32; depth++ {
		alias, ok := typ.(AliasType)
		if !ok || alias.Target == nil {
			return typ
		}
		typ = alias.Target
	}
	return UnknownType{}
}

// singletonPatternStructName is the struct a singleton value pattern names:
// itself, or the target of an alias or package-level value (`First := Red`).
func (c *Checker) singletonPatternStructName(env *Environment, name string) string {
	if c == nil || c.global == nil {
		return name
	}
	if !env.isTypeNamespace(name) {
		env = c.global
	}
	if typ, ok := env.Lookup(name); ok {
		if nominal, ok := structName(unwrapPatternCoverageAlias(typ)); ok {
			return nominal
		}
	}
	return name
}

// patternAnnotationAccepts reports a component every value of which has the
// annotation's type, including a struct that implements an interface
// annotation (`case err: Error` covers DecodeError).
func (c *Checker) patternAnnotationAccepts(component, annotation Type) bool {
	return typeAssignable(component, annotation) || c.typeAssignableToExpectedInterfaceMember(component, annotation)
}

// inferredTypeAnnotation reports `_` written as a type (`{ bucket: _ }`),
// which constrains nothing.
func inferredTypeAnnotation(annotation ast.TypeExpression) bool {
	switch value := annotation.(type) {
	case *ast.WildcardTypeExpression:
		return true
	case *ast.SimpleTypeExpression:
		return value != nil && value.Name != nil && value.Name.Name == "_"
	}
	return false
}

// numberHeld reports whether a typed pattern that tests for annotation can
// take the numbers among the members of subject as they are: a test converts
// nothing (spec 5.2.7), so an i32 is no i64. Members of other types pass here;
// the ordinary rules decide about them.
func (c *Checker) numberHeld(subject, annotation Type) bool {
	components, known := c.patternCoverageComponents(subject)
	if !known {
		return true
	}
	members, known := c.patternCoverageComponents(annotation)
	if !known {
		return true
	}
	for _, component := range components {
		from, number := primitiveNumericTarget(normalizeSpecialType(unwrapPatternCoverageAlias(component)))
		if number && !slices.ContainsFunc(members, func(member Type) bool {
			to, number := primitiveNumericTarget(normalizeSpecialType(unwrapPatternCoverageAlias(member)))
			return number && sameType(from, to) || openPatternComponent(member)
		}) {
			return false
		}
	}
	return true
}

// numberTestHint says how to convert where a typed pattern tests for a number
// type that the subject does not hold.
func (c *Checker) numberTestHint(pattern ast.Pattern, subject Type) string {
	typed, ok := pattern.(*ast.TypedPattern)
	if !ok || !typed.Tests || typed.TypeAnnotation == nil {
		return ""
	}
	to, number := primitiveNumericTarget(normalizeSpecialType(unwrapPatternCoverageAlias(c.resolveTypeReference(typed.TypeAnnotation))))
	components, known := c.patternCoverageComponents(subject)
	if !number || !known {
		return ""
	}
	for _, component := range components {
		from, number := primitiveNumericTarget(normalizeSpecialType(unwrapPatternCoverageAlias(component)))
		if number && typeAssignable(from, to) {
			name := "n"
			if id, ok := typed.Pattern.(*ast.Identifier); ok {
				name = id.Name
			}
			return fmt.Sprintf("; the test converts nothing: write `%s: %s`, and convert with `%s as %s`", name, typeName(from), name, typeName(to))
		}
	}
	return ""
}
