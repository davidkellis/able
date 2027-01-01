package typechecker

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"able/interpreter-go/pkg/ast"
)

// Impossible patterns (spec 5.2.8) and unreachable clauses (8.1.2 item 6).
//
// patternMayMatch is conservative: it reports false only when no value of
// the component type can match. Interface components, type parameters and
// unknown types may hold anything, since dynamic code can add
// implementations at run time.

// clauseReachability tracks the coverage of a match or rescue subject.
type clauseReachability struct {
	components []Type // the subject's components, nil when not known
	remaining  []Type // components no earlier unguarded clause covers
	universal  bool   // an earlier unguarded clause matches every value
	joint      jointCoverage
	// universalName is the name that matches every value, if it is one.
	universalName *ast.Identifier
	subject       Type
}

func (c *Checker) newClauseReachability(subject Type) *clauseReachability {
	components, known := c.patternCoverageComponents(subject)
	r := &clauseReachability{subject: subject}
	if known {
		r.components = components
		r.remaining = append([]Type(nil), components...)
	}
	return r
}

// bindingNote says of a capitalized name that it is no type here, and so binds
// what it meets instead of comparing it (spec 5.2.1).
func (r *clauseReachability) bindingNote(env *Environment) string {
	if r.universalName == nil || !unicode.IsUpper([]rune(r.universalName.Name)[0]) {
		return ""
	}
	name := r.universalName.Name
	note := fmt.Sprintf(": `%s` names no type here, so the pattern is a variable", name)
	if hint := packageHint(env, name); hint != "" {
		return note + hint
	}
	if similar := similarTypeNames(env, nil, name); len(similar) != 0 {
		return note + "; did you mean " + strings.Join(similar, ", ") + "?"
	}
	var members []string
	for _, component := range r.components {
		if member, ok := structName(component); ok {
			members = append(members, member)
		}
	}
	if len(members) > 1 && len(members) < 8 {
		return note + "; the value is one of " + strings.Join(members, ", ")
	}
	return note
}

// check reports an impossible or unreachable clause, then records what the
// clause covers.
func (c *Checker) checkClauseReachability(env *Environment, r *clauseReachability, clause *ast.MatchClause) []Diagnostic {
	if r == nil || clause == nil || clause.Pattern == nil {
		return nil
	}
	var diags []Diagnostic
	switch {
	case r.universal:
		diags = append(diags, Diagnostic{Message: "typechecker: unreachable clause: an earlier clause matches every value" + r.bindingNote(env), Node: clause.Pattern})
	case r.components != nil:
		possible, stillReachable := false, false
		for _, component := range r.components {
			if c.patternMayMatch(env, clause.Pattern, component) {
				possible = true
				if containsSameType(r.remaining, component) {
					stillReachable = true
				}
			}
		}
		switch {
		case !possible:
			diags = append(diags, Diagnostic{Message: fmt.Sprintf("typechecker: pattern can never match a value of type %s%s", typeName(r.subject), taskNote(nil, r.subject)), Node: clause.Pattern})
		case !stillReachable:
			diags = append(diags, Diagnostic{Message: "typechecker: unreachable clause: earlier clauses already match these values", Node: clause.Pattern})
		}
	}
	if clause.Guard != nil {
		return diags
	}
	if c.patternUniversallyIrrefutable(env, clause.Pattern) {
		r.universal = true
		r.universalName, _ = clause.Pattern.(*ast.Identifier)
		return diags
	}
	if r.components != nil {
		uncovered := r.remaining[:0:0]
		whole := c.coveredUnion(env, clause.Pattern, r.subject)
		for _, component := range r.remaining {
			if !containsSameType(whole, component) && !c.clauseCovers(env, &r.joint, clause.Pattern, component) {
				uncovered = append(uncovered, component)
			}
		}
		r.remaining = uncovered
	}
	return diags
}

// coveredUnion lists the members of the subject's union, and of each named
// union written in it (`?U`, `!U`, `U | i32`), that as a whole implements the
// interface that the pattern names: its own implementation serves every value
// of it (spec 10.2.5).
func (c *Checker) coveredUnion(env *Environment, pattern ast.Pattern, subject Type) []Type {
	typed, ok := pattern.(*ast.TypedPattern)
	if !ok || typed.TypeAnnotation == nil || subject == nil {
		return nil
	}
	if _, _, ok := interfaceFromType(c.resolveTypeReference(typed.TypeAnnotation)); !ok {
		return nil
	}
	return c.servedUnions(env, pattern, subject)
}

func (c *Checker) servedUnions(env *Environment, pattern ast.Pattern, subject Type) []Type {
	union := normalizeSpecialType(unwrapPatternCoverageAlias(subject))
	var nested []Type
	switch value := union.(type) {
	case UnionType:
		nested = value.complete().Variants
	case UnionLiteralType:
		nested = value.Members
	case NullableType:
		return c.servedUnions(env, pattern, value.Inner)
	case AppliedType:
		if success, ok := resultSuccessType(value); ok {
			return c.servedUnions(env, pattern, success)
		}
		return nil
	default:
		return nil
	}
	if c.typedPatternWidens(env, pattern, union, nil) {
		members, _ := c.patternCoverageComponents(union)
		if !slices.ContainsFunc(members, openMember) { // `Source | T`: what T is, and implements, shows at the use
			return members
		}
	}
	var served []Type
	for _, member := range nested {
		served = append(served, c.servedUnions(env, pattern, member)...)
	}
	return served
}

func openMember(member Type) bool {
	switch normalizeSpecialType(unwrapPatternCoverageAlias(member)).(type) {
	case nil, UnknownType, TypeParameterType:
		return true
	}
	return false
}

func containsSameType(types []Type, target Type) bool {
	for _, typ := range types {
		if sameType(typ, target) {
			return true
		}
	}
	return false
}

// openPatternComponent reports a component whose values cannot be ruled out
// statically.
func openPatternComponent(typ Type) bool {
	switch normalizeSpecialType(unwrapPatternCoverageAlias(typ)).(type) {
	case nil, UnknownType, InterfaceType, TypeParameterType:
		return true
	case AppliedType:
		applied := normalizeSpecialType(unwrapPatternCoverageAlias(typ)).(AppliedType)
		_, iface := unwrapPatternCoverageAlias(applied.Base).(InterfaceType)
		return iface
	}
	return false
}

func (c *Checker) patternMayMatch(env *Environment, pattern ast.Pattern, component Type) bool {
	if pattern == nil || openPatternComponent(component) {
		return true
	}
	declared := component
	component = normalizeSpecialType(unwrapPatternCoverageAlias(component))
	switch pat := pattern.(type) {
	case *ast.WildcardPattern:
		return true
	case *ast.Identifier:
		if pat != nil && pat.Name == "void" {
			return isVoidType(component)
		}
		if pat == nil || !c.identifierPatternIsSingleton(env, pat.Name) {
			return true
		}
		name, ok := structName(component)
		return ok && name == c.singletonPatternStructName(pat.Name)
	case *ast.TypedPattern:
		if pat == nil || pat.TypeAnnotation == nil {
			return true
		}
		annotation := c.resolveTypeReference(pat.TypeAnnotation)
		if annotation == nil || isUnknownType(annotation) {
			return true
		}
		if !c.typesMayOverlap(annotation, component) {
			return false
		}
		return pat.Pattern == nil || c.patternMayMatch(env, pat.Pattern, component)
	case *ast.LiteralPattern:
		return pat == nil || literalMayMatch(pat.Literal, component)
	case *ast.StructPattern:
		if pat == nil {
			return true
		}
		info, ok := patternCoverageStruct(declared)
		if !ok {
			return false
		}
		if pat.StructType == nil || pat.StructType.Name == "" {
			return structPatternShapeMatches(pat, info) && c.structFieldsMayMatch(env, pat, info)
		}
		return c.structPatternMayName(pat, declared, info) && c.structFieldsMayMatch(env, pat, info)
	case *ast.ArrayPattern:
		if !arrayLikeComponent(component) {
			return false
		}
		if element, ok := arrayElementType(component); ok && pat != nil {
			for _, nested := range pat.Elements {
				if !c.patternMayMatchType(env, nested, element) {
					return false
				}
			}
		}
		return true
	}
	return true
}

// typesMayOverlap reports whether some value can have both types.
func (c *Checker) typesMayOverlap(annotation, component Type) bool {
	members, known := c.patternCoverageComponents(annotation)
	if !known {
		return true
	}
	for _, member := range members {
		if c.componentsMayOverlap(member, component) {
			return true
		}
	}
	return false
}

func (c *Checker) componentsMayOverlap(member, component Type) bool {
	if openPatternComponent(member) {
		return true
	}
	member = normalizeSpecialType(unwrapPatternCoverageAlias(member))
	// Any value coerces to void in expressions; a void pattern matches only void.
	if isVoidType(member) || isVoidType(component) {
		return isVoidType(member) && isVoidType(component)
	}
	// Applications of one generic type are the same type or have no value in
	// common: a `Box u8` is never a `Box i32` (spec 4.1.7).
	if left, ok := member.(AppliedType); ok {
		if right, ok := component.(AppliedType); ok && len(left.Arguments) == len(right.Arguments) {
			leftName, leftOK := structName(left.Base)
			rightName, rightOK := structName(right.Base)
			if leftOK && rightOK && leftName == rightName {
				return invariantTypeArgumentsEquivalentWithUnknown(left.Arguments, right.Arguments, true)
			}
		}
	}
	if _, number := primitiveNumericTarget(member); number {
		if _, number := primitiveNumericTarget(component); number {
			return typeAssignable(component, member) // an i32 widens to an i64, and is never a u8
		}
	}
	return typeAssignable(member, component) || typeAssignable(component, member)
}

// annotationCoversComponent reports whether a typed pattern's annotation
// contains every value of the component. A concrete type never covers an
// open interface, a type parameter or an unknown type, whatever the visible
// implementations (spec 8.1.2); a void pattern covers only void.
func annotationCoversComponent(annotation, component Type) bool {
	component = normalizeSpecialType(unwrapPatternCoverageAlias(component))
	if isVoidType(annotation) || isVoidType(component) {
		return isVoidType(annotation) && isVoidType(component)
	}
	// A type parameter covers its own component only: in `?T`,
	// `case v: T` leaves `nil` for a later `case nil` (spec 8.1.2).
	if _, isParameter := normalizeSpecialType(unwrapPatternCoverageAlias(annotation)).(TypeParameterType); isParameter {
		return sameType(annotation, component)
	}
	if _, function := normalizeSpecialType(unwrapPatternCoverageAlias(annotation)).(FunctionType); function {
		if _, called := component.(FunctionType); !called {
			return false // a value with a method `apply` is no function
		}
	}
	if !argumentsCoverParameters(annotation, component) {
		return false
	}
	switch component.(type) {
	case nil, UnknownType:
		return false
	case TypeParameterType:
		return annotationMemberCovers(annotation, component)
	}
	if openPatternComponent(component) {
		return annotationMemberCovers(annotation, component)
	}
	return true
}

// annotationMemberCovers looks through nullable and union annotations for a
// member that covers an open component (`mine: ?V := value` with value: V).
func annotationMemberCovers(annotation, component Type) bool {
	annotation = normalizeSpecialType(unwrapPatternCoverageAlias(annotation))
	switch value := annotation.(type) {
	case NullableType:
		return annotationMemberCovers(value.Inner, component)
	case UnionLiteralType:
		for _, member := range value.Members {
			if annotationMemberCovers(member, component) {
				return true
			}
		}
		return false
	case UnionType:
		for _, member := range value.complete().Variants {
			if annotationMemberCovers(member, component) {
				return true
			}
		}
		return false
	}
	if _, isParameter := component.(TypeParameterType); isParameter {
		return sameType(annotation, component)
	}
	return openPatternComponent(annotation)
}

func arrayLikeComponent(typ Type) bool {
	switch value := typ.(type) {
	case ArrayType:
		return true
	case AppliedType:
		name, ok := structName(value.Base)
		return ok && name == "Array"
	case StructType:
		return value.StructName == "Array"
	}
	return false
}

// literalMayMatch reports whether a value of the component can equal the
// literal: `300` and `-1` equal no u8, whatever the literal's own type.
func literalMayMatch(literal ast.Literal, component Type) bool {
	primitive, isPrimitive := component.(PrimitiveType)
	switch lit := literal.(type) {
	case *ast.NilLiteral:
		return isPrimitive && primitive.Kind == PrimitiveNil
	case *ast.StringLiteral:
		return isPrimitive && primitive.Kind == PrimitiveString
	case *ast.BooleanLiteral:
		return isPrimitive && primitive.Kind == PrimitiveBool
	case *ast.CharLiteral:
		return isPrimitive && primitive.Kind == PrimitiveChar
	case *ast.IntegerLiteral:
		switch component.(type) {
		case IntegerType, FloatType:
			_, misfit := integerLiteralFit(lit, lit.Value, component)
			return misfit == ""
		}
		return false
	case *ast.FloatLiteral:
		_, ok := component.(FloatType)
		return ok && len(floatLiteralFitDiagnostics(lit, component)) == 0
	}
	return true
}

func unqualifiedName(name string) string {
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '.' {
			return name[i+1:]
		}
	}
	return name
}

// argumentsCoverParameters is false where a type parameter in component's
// arguments meets another argument in annotation: `Box i32` covers `Box T`
// for some T only.
func argumentsCoverParameters(annotation, component Type) bool {
	want, have := structArguments(annotation), structArguments(component)
	if len(want) != len(have) {
		return true
	}
	for i := range have {
		if len(typeParameterNames(have[i])) != 0 && !containsUnknownType(want[i]) && !sameType(have[i], want[i]) {
			return false
		}
	}
	return true
}
