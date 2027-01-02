package typechecker

import (
	"fmt"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Spec 5.2: a refutable pattern is allowed only in match/rescue clauses, in an
// if/elsif/while condition and in a declaration with an `else` block. A `for`
// pattern must be irrefutable for the element type (8.2.2), and a `match`
// must be exhaustive (8.1.2).

// markConditionAssignment records a declaration or assignment written as an
// if/elsif/while condition, where its pattern may be refutable.
func (c *Checker) markConditionAssignment(condition ast.Expression) {
	assignment, ok := condition.(*ast.AssignmentExpression)
	if !ok || assignment == nil {
		return
	}
	if c.conditionAssignments == nil {
		c.conditionAssignments = map[*ast.AssignmentExpression]bool{}
	}
	c.conditionAssignments[assignment] = true
}

// refutableDeclarationDiagnostics reports a declaration or assignment whose
// pattern may fail outside the positions that handle failure.
func (c *Checker) refutableDeclarationDiagnostics(env *Environment, s *ast.AssignmentExpression, value Type) []Diagnostic {
	if s == nil {
		return nil
	}
	if diags := c.impossiblePattern(env, s, value); diags != nil {
		return diags
	}
	if s.PatternChecked {
		return nil
	}
	if s.Operator != ast.AssignmentDeclare && s.Operator != ast.AssignmentAssign {
		return nil
	}
	pattern, ok := s.Left.(ast.Pattern)
	if !ok {
		return nil
	}
	if annotation, impossible := c.typedDeclarationImpossible(env, pattern, value, s.Right); impossible {
		if c.staticInterfaceUpcastAmbiguity(value, annotation) != "" {
			return nil // the assignment's own check names the candidates
		}
		note := ""
		if _, task := taskType(annotation); !task {
			note = taskNote(s.Right, value)
		}
		if note == "" {
			note = misfitLiteralNote(s.Right, annotation)
		}
		if note == "" {
			note = c.numberTestHint(pattern, value)
		}
		if note == "" {
			note = c.sameSpellingNote(value, annotation)
		}
		return []Diagnostic{{
			Message:  fmt.Sprintf("typechecker: a value of type %s can never have type %s (spec 5.2.8)%s", typeName(value), typeName(annotation), note),
			Node:     s.Left,
			thisType: c.conditionAssignments[s],
		}}
	}
	if c.conditionAssignments[s] {
		return nil
	}
	if !c.patternRefutable(env, pattern, value, s.Right) {
		if typed, ok := pattern.(*ast.TypedPattern); ok && typed.TypeAnnotation != nil {
			if annotation := c.resolveTypeReference(typed.TypeAnnotation); c.rejectsParameterValue(value, annotation, nil) {
				return []Diagnostic{{
					Message: fmt.Sprintf("typechecker: a value of type %s does not have the type %s: the caller picks each type parameter", typeName(value), typeName(annotation)),
					Node:    s.Left,
				}}
			}
		}
		return nil
	}
	if message := c.missingImplementationMessage(pattern, value); message != "" {
		return []Diagnostic{{Message: message, Node: s.Left}}
	}
	return []Diagnostic{{
		Message: fmt.Sprintf("typechecker: this pattern does not match every value of type %s; narrow with `as`, test it in an if condition or match, or add `else { ... }` (spec 5.2)", typeName(value)),
		Node:    s.Left,
	}}
}

// misfitLiteralNote names the literal inside value that keeps it from the
// expected type: `box(300)` is no `Box u8`.
func misfitLiteralNote(value ast.Expression, expected Type) string {
	applied, ok := normalizeSpecialType(expandAliasForUnion(expected)).(AppliedType)
	if !ok {
		return ""
	}
	var parts []ast.Expression
	switch e := value.(type) {
	case *ast.FunctionCall:
		parts = e.Arguments
	case *ast.StructLiteral:
		for _, field := range e.Fields {
			if field != nil {
				parts = append(parts, field.Value)
			}
		}
	}
	for _, part := range parts {
		for _, argument := range applied.Arguments {
			if target, ok := primitiveNumericTarget(argument); ok && untypedNumericExpression(part) {
				if _, message := untypedLiteralFit(part, target); message != "" {
					return "; " + message
				}
			}
		}
	}
	return ""
}

func (c *Checker) refutableForPatternDiagnostics(env *Environment, pattern ast.Pattern, element Type) []Diagnostic {
	if !c.patternRefutable(env, pattern, element, nil) {
		return nil
	}
	node, _ := pattern.(ast.Node)
	return []Diagnostic{{
		Message: fmt.Sprintf("typechecker: a for-loop pattern must match every element of type %s; take the whole element and test it in the body: `for x in ... { if pattern := x { ... } }` (spec 8.2.2)", typeName(element)),
		Node:    node,
	}}
}

// nonExhaustiveMatchDiagnostic reports a match whose clauses leave some of
// the subject's components unmatched.
func (c *Checker) nonExhaustiveMatchDiagnostic(env *Environment, expr *ast.MatchExpression, subject Type, r *clauseReachability) []Diagnostic {
	if expr == nil || expr.Optional || expr.DeclarationElse || r == nil || r.components == nil || r.universal || len(r.remaining) == 0 {
		return nil
	}
	if _, literal := expr.Subject.(*ast.ArrayLiteral); literal {
		// An array literal's length is known (spec 5.2.5).
		for _, clause := range expr.Clauses {
			if clause != nil && clause.Guard == nil && c.patternIrrefutable(env, clause.Pattern, subject, expr.Subject) {
				return nil
			}
		}
	}
	names := make([]string, 0, len(r.remaining))
	for _, component := range r.remaining {
		names = append(names, typeName(component))
	}
	missing := "every value of " + strings.Join(names, " | ") + "; add those cases"
	if len(names) == 1 && names[0] == "nil" {
		missing = "nil; add `case nil =>`"
	}
	return []Diagnostic{{
		Message: fmt.Sprintf("typechecker: non-exhaustive match: no clause covers %s or `case _ =>`, or use `match?` (spec 8.1.2)", missing),
		Node:    expr,
	}}
}

// patternRefutable reports a pattern that matches some but not all values of
// the subject's static type. An unknown subject (dynamic code) makes no
// static claim, and an impossible pattern is reported elsewhere.
func (c *Checker) patternRefutable(env *Environment, pattern ast.Pattern, subject Type, value ast.Expression) bool {
	if pattern == nil || subject == nil || isUnknownType(subject) || c.patternIrrefutable(env, pattern, subject, value) {
		return false
	}
	components, known := c.patternCoverageComponents(subject)
	if !known {
		return false
	}
	// A typed pattern on a single closed type either fits or is a type
	// mismatch, which the assignment checks report, unless its annotation has
	// an interface member the value might implement (`x: !void := 42`).
	if typed, ok := pattern.(*ast.TypedPattern); ok && len(components) == 1 && !openPatternComponent(components[0]) && !c.typedPatternMissesOpenAnnotation(typed, subject) {
		return false
	}
	for _, component := range components {
		if c.patternMayMatch(env, pattern, component) && structPatternShapeFits(pattern, component) {
			return true
		}
	}
	return false
}

// structPatternShapeFits rules out a struct pattern naming a field the
// struct lacks or giving the wrong number of positional fields: it can never
// match, and the binding checks report it.
func structPatternShapeFits(pattern ast.Pattern, component Type) bool {
	structPattern, ok := pattern.(*ast.StructPattern)
	if !ok || structPattern == nil {
		return true
	}
	info, ok := patternCoverageStruct(component)
	if !ok {
		return true
	}
	if structPattern.IsPositional || len(info.Positional) > 0 {
		return len(structPattern.Fields) == len(info.Positional)
	}
	for _, field := range structPattern.Fields {
		if field == nil || field.FieldName == nil {
			continue
		}
		if _, exists := info.Fields[field.FieldName.Name]; !exists {
			return false
		}
	}
	return true
}

func (c *Checker) patternIrrefutable(env *Environment, pattern ast.Pattern, subject Type, value ast.Expression) bool {
	if pattern == nil || subject == nil || isUnknownType(subject) || c.patternUniversallyIrrefutable(env, pattern) {
		return true
	}
	if array, ok := pattern.(*ast.ArrayPattern); ok {
		return c.arrayPatternIrrefutable(env, array, subject, value)
	}
	components, known := c.patternCoverageComponents(subject)
	if !known || len(components) > 1 && c.typedPatternWidens(env, pattern, subject, value) {
		return true // the union as a whole, `view: Area := shape`
	}
	for _, component := range components {
		if !c.patternIrrefutableForType(env, pattern, component) && !c.typedPatternWidens(env, pattern, component, value) {
			return false
		}
	}
	return true
}

// typedPatternWidens reports a typed pattern whose annotation accepts the
// component as an ordinary assignment would (`r: !Channel i32 :=
// Channel.new(1)`, `e: Error := Problem {}`): widening, so irrefutable.
func (c *Checker) typedPatternWidens(env *Environment, pattern ast.Pattern, component Type, value ast.Expression) bool {
	typed, ok := pattern.(*ast.TypedPattern)
	if !ok || typed == nil || typed.TypeAnnotation == nil || inferredTypeAnnotation(typed.TypeAnnotation) {
		return false
	}
	annotation := c.resolveTypeReference(typed.TypeAnnotation)
	if annotation == nil || isUnknownType(annotation) {
		return false
	}
	if !c.typeAssignableInExpectedContext(component, annotation) || typed.Tests && !c.numberHeld(component, annotation) {
		return false
	}
	return c.patternIrrefutable(env, typed.Pattern, annotation, value)
}

// arrayPatternIrrefutable: an Array type does not fix its length, so only
// `[...]`/`[...rest]` match every array, unless the value is an array
// literal whose element count the pattern accepts (spec 5.2.5).
func (c *Checker) arrayPatternIrrefutable(env *Environment, pattern *ast.ArrayPattern, subject Type, value ast.Expression) bool {
	element, ok := arrayElementType(normalizeSpecialType(unwrapPatternCoverageAlias(subject)))
	if !ok {
		return false
	}
	if len(pattern.Elements) == 0 && pattern.RestPattern != nil {
		return true
	}
	literal, ok := value.(*ast.ArrayLiteral)
	if !ok || literal == nil {
		return false
	}
	count := len(literal.Elements)
	if pattern.RestPattern == nil && count != len(pattern.Elements) || count < len(pattern.Elements) {
		return false
	}
	for i, elementPattern := range pattern.Elements {
		elementType := element
		if inferred, ok := c.infer.get(literal.Elements[i]); ok && inferred != nil && !isUnknownType(inferred) {
			elementType = inferred
		}
		if !c.patternIrrefutable(env, elementPattern, elementType, literal.Elements[i]) {
			return false
		}
	}
	return true
}

// typedDeclarationImpossible reports a typed declaration or assignment
// (`y: String := 4`) whose annotation no value of the static type can have
// (spec 5.2.8). Interface components, type parameters and unknown types may
// hold anything; an out-of-range literal is reported by the literal check.
func (c *Checker) typedDeclarationImpossible(env *Environment, pattern ast.Pattern, value Type, rhs ast.Expression) (Type, bool) {
	typed, ok := pattern.(*ast.TypedPattern)
	if !ok || typed == nil || typed.TypeAnnotation == nil || inferredTypeAnnotation(typed.TypeAnnotation) || value == nil || isUnknownType(value) {
		return nil, false
	}
	annotation := c.resolveTypeReference(typed.TypeAnnotation)
	if annotation == nil || isUnknownType(annotation) {
		return nil, false
	}
	if from, to := builtinShape(value), builtinShape(annotation); from != "" && to != "" && from != to {
		return annotation, true // whatever their element, parameter or literal types
	}
	if argumentShapesDiffer(value, annotation) || neverHolds(value, annotation, rhs) {
		return annotation, true
	}
	if containsUnknownType(value) {
		return nil, false // a partly inferred value type makes no claim
	}
	if _, literal := literalMismatchMessage(value, annotation); literal {
		return nil, false
	}
	if isFloatType(value) && isIntegerType(annotation) {
		return annotation, true // a float literal never adopts an integer type
	}
	_, scalar := primitiveNumericTarget(value)
	if (!scalar || untypedNumericExpression(rhs)) && containsUntypedNumericLiteral(rhs) && typeMentionsNumber(value, 0) && typeMentionsNumber(annotation, 0) {
		return nil, false // the literal's numbers adopt the annotation's (spec 6.1.1)
	}
	if from, ok := primitiveNumericTarget(value); ok {
		if to, ok := primitiveNumericTarget(annotation); ok {
			// An i64 is never an i32 and an f64 never an f32: only widening
			// (spec 6.3.2) converts between primitive number types.
			return annotation, !typeAssignable(from, to) || typed.Tests && !sameType(from, to)
		}
	}
	switch rhs.(type) {
	case *ast.ArrayLiteral, *ast.MapLiteral:
		if c.elementTypesOpen(annotation) {
			if c.arrayLiteralElementMisfits(value, annotation) {
				return annotation, true // an element fits no member (`Array !void := [42]`)
			}
			return nil, false // elements upcast to the annotation's interface element type
		}
	}
	if fn, function := normalizeSpecialType(value).(FunctionType); function {
		want, callable := normalizeSpecialType(annotation).(FunctionType)
		return annotation, callable && differentFunctionShapes(fn, want)
	}
	if _, function := normalizeSpecialType(annotation).(FunctionType); function {
		return nil, false
	}
	if sameSpelling(value, annotation) {
		return nil, false // two encodings of one type (`Array String` from `Array.new()`)
	}
	components, known := c.patternCoverageComponents(value)
	if !known {
		return nil, false
	}
	for _, component := range components {
		if openPatternComponent(component) || c.patternMayMatch(env, pattern, component) || c.typedPatternWidens(env, pattern, component, rhs) {
			return nil, false
		}
		if sameSpelling(component, annotation) {
			return nil, false
		}
	}
	return annotation, true
}

// argumentShapesDiffer reports one generic type applied to types of different
// built-in kinds, as `Box (Array ?)` and `Box u8` are.
func argumentShapesDiffer(a, b Type) bool {
	name := appliedTypeName(a)
	if name == "" || name != appliedTypeName(b) {
		return false
	}
	if _, array := arrayElementType(a); array {
		return false // neverHolds knows a literal's elements
	}
	have, want := structArguments(a), structArguments(b)
	if len(have) != len(want) {
		return false
	}
	for i := range have {
		from, to := builtinShape(have[i]), builtinShape(want[i])
		if from != "" && to != "" && from != to || argumentShapesDiffer(have[i], want[i]) {
			return true
		}
	}
	return false
}

// neverHolds reports a function or array for a type whose alternatives are all
// structs or of built-in types of another kind (`a: ?i32 := []`), at any depth
// of an array literal.
func neverHolds(value, annotation Type, rhs ast.Expression) bool {
	value = normalizeSpecialType(unwrapPatternCoverageAlias(value))
	annotation = normalizeSpecialType(unwrapPatternCoverageAlias(annotation))
	if nullable, ok := value.(NullableType); ok {
		if _, optional := annotation.(NullableType); optional {
			return false // both can be nil
		}
		return neverHolds(nullable.Inner, annotation, rhs)
	}
	if union, ok := value.(UnionLiteralType); ok { // one member that fits is enough
		return len(union.Members) != 0 && !slices.ContainsFunc(union.Members, func(member Type) bool { return !neverHolds(member, annotation, rhs) })
	}
	misses := func(member Type) bool { return neverHolds(value, member, rhs) }
	switch t := annotation.(type) {
	case NullableType:
		return misses(t.Inner)
	case UnionLiteralType:
		return !slices.ContainsFunc(t.Members, func(member Type) bool { return !misses(member) })
	case UnionType:
		return len(t.Variants) != 0 && !slices.ContainsFunc(t.Variants, func(member Type) bool { return !misses(member) })
	}
	shape := builtinShape(value)
	if shape != "function" && shape != "array" {
		return false
	}
	element, array := arrayElementType(annotation)
	if got, ok := arrayElementType(value); ok && array {
		_, written := rhs.(*ast.ArrayLiteral)
		if union, ok := normalizeSpecialType(got).(UnionLiteralType); ok && written { // each element has to fit
			return slices.ContainsFunc(union.Members, func(member Type) bool { return neverHolds(member, element, rhs) })
		}
		return written && neverHolds(got, element, rhs)
	}
	want := builtinShape(annotation)
	_, structure := annotation.(StructType)
	return want != "" && want != shape || isNilType(annotation) || structure && !array
}

// differentFunctionShapes reports two function types of which a parameter or
// the result differ in kind. Everything else follows the conversion rules of
// function values.
func differentFunctionShapes(a, b FunctionType) bool {
	differ := func(a, b Type) bool {
		from, to := builtinShape(a), builtinShape(b)
		return from != "" && to != "" && from != to
	}
	if len(a.Params) != len(b.Params) {
		return false
	}
	for i := range a.Params {
		if differ(a.Params[i], b.Params[i]) {
			return true
		}
	}
	return differ(a.Return, b.Return)
}

// builtinShape classifies the built-in types no conversion crosses: a number is
// never a String, and neither is ever a function or an Array. Other types,
// which may be unions, interfaces or implement Apply, have no shape.
func builtinShape(typ Type) string {
	switch t := normalizeSpecialType(unwrapPatternCoverageAlias(typ)).(type) {
	case IntegerType, FloatType:
		return "number"
	case PrimitiveType:
		switch t.Kind {
		case PrimitiveInt, PrimitiveFloat:
			return "number"
		case PrimitiveBool, PrimitiveChar, PrimitiveString:
			return string(t.Kind)
		}
	case FunctionType:
		return "function"
	case ArrayType:
		return "array"
	}
	return ""
}

// containsUntypedNumericLiteral reports a literal that contributes to expr's
// own type. A call's type is settled, by its context too, before it is asked.
func containsUntypedNumericLiteral(expr ast.Expression) bool {
	found := false
	if expr == nil {
		return false
	}
	ast.Walk(expr, func(node ast.Node) bool {
		if call, ok := node.(*ast.FunctionCall); ok && call != nil {
			return false
		}
		if pair, ok := node.(*ast.BinaryExpression); ok && pair != nil && pair.Operator == "/%" {
			return false // the operands alone type its DivMod
		}
		if numeric, ok := node.(ast.Expression); ok && untypedNumericExpression(numeric) {
			found = true
		}
		return !found
	})
	return found
}

func typeMentionsNumber(typ Type, depth int) bool {
	if typ == nil || depth > 16 {
		return false
	}
	switch t := normalizeSpecialType(unwrapPatternCoverageAlias(typ)).(type) {
	case IntegerType, FloatType:
		return true
	case NullableType:
		return typeMentionsNumber(t.Inner, depth+1)
	case ArrayType:
		return typeMentionsNumber(t.Element, depth+1)
	case RangeType:
		return typeMentionsNumber(t.Element, depth+1)
	case IteratorType:
		return typeMentionsNumber(t.Element, depth+1)
	case FutureType:
		return typeMentionsNumber(t.Result, depth+1)
	case MapType:
		return typeMentionsNumber(t.Key, depth+1) || typeMentionsNumber(t.Value, depth+1)
	case UnionLiteralType:
		for _, member := range t.Members {
			if typeMentionsNumber(member, depth+1) {
				return true
			}
		}
	case UnionType:
		for _, member := range t.Variants {
			if typeMentionsNumber(member, depth+1) {
				return true
			}
		}
	case AppliedType:
		for _, argument := range t.Arguments {
			if typeMentionsNumber(argument, depth+1) {
				return true
			}
		}
	case StructInstanceType:
		for _, argument := range t.TypeArgs {
			if typeMentionsNumber(argument, depth+1) {
				return true
			}
		}
	}
	return false
}

// elementTypesOpen reports an Array or Map annotation whose element, key or
// value type has an interface or type-parameter component.
func (c *Checker) elementTypesOpen(annotation Type) bool {
	var elements []Type
	switch t := normalizeSpecialType(unwrapPatternCoverageAlias(annotation)).(type) {
	case ArrayType:
		elements = []Type{t.Element}
	case MapType:
		elements = []Type{t.Key, t.Value}
	default:
		if element, ok := arrayElementType(t); ok {
			elements = []Type{element}
		}
	}
	for _, element := range elements {
		components, known := c.patternCoverageComponents(element)
		if !known {
			return true
		}
		for _, component := range components {
			if openPatternComponent(component) {
				return true
			}
		}
	}
	return false
}

// typedPatternMissesOpenAnnotation reports a value that does not fit an
// annotation with an interface, type parameter or unknown component; such a
// pattern is refutable rather than impossible (spec 5.2.8).
func (c *Checker) typedPatternMissesOpenAnnotation(typed *ast.TypedPattern, subject Type) bool {
	if typed == nil || typed.TypeAnnotation == nil || inferredTypeAnnotation(typed.TypeAnnotation) {
		return false
	}
	annotation := c.resolveTypeReference(typed.TypeAnnotation)
	if annotation == nil || isUnknownType(annotation) || c.typeAssignableInExpectedContext(subject, annotation) {
		return false
	}
	components, known := c.patternCoverageComponents(annotation)
	if !known {
		return false
	}
	open := false
	for _, component := range components {
		if !openPatternComponent(component) {
			continue
		}
		iface, args, isInterface := interfaceFromType(normalizeSpecialType(unwrapPatternCoverageAlias(component)))
		if !isInterface {
			return false // a type parameter or unknown member makes no claim
		}
		if implemented, detail := c.typeImplementsInterface(subject, iface, args); implemented || isAmbiguousImplementationDetail(detail) ||
			(!knownInterfaceQuery(subject, args) && c.mayImplementInterface(subject, iface.InterfaceName)) {
			return false // the value may upcast to that interface
		}
		open = true
	}
	return open
}

// arrayLiteralElementMisfits reports an array literal with an element that
// fits no member of the annotation's element type, even by upcast.
func (c *Checker) arrayLiteralElementMisfits(value, annotation Type) bool {
	valueElement, ok := arrayElementType(normalizeSpecialType(value))
	if !ok {
		return false
	}
	annotationElement, ok := arrayElementType(normalizeSpecialType(unwrapPatternCoverageAlias(annotation)))
	if !ok {
		return false
	}
	components, known := c.patternCoverageComponents(valueElement)
	if !known {
		return false
	}
	for _, component := range components {
		if openPatternComponent(component) {
			return false
		}
		if !c.typeAssignableInExpectedContext(component, annotationElement) &&
			!c.typeAssignableToExpectedInterfaceMember(component, annotationElement) {
			return true
		}
	}
	return false
}

// knownInterfaceQuery reports a question about implementations that has a
// definite answer: a concrete subject and concrete interface arguments. An
// implementation whose bounds the subject fails then gives nothing (§10.2.2).
func knownInterfaceQuery(subject Type, args []Type) bool {
	for _, typ := range append([]Type{subject}, args...) {
		if typ == nil || containsUnknownType(typ) || implementationTargetUsesTypeParams(typ) {
			return false
		}
	}
	return true
}

// mayImplementInterface reports any implementation of the named interface
// whose target could be the subject's type, whatever its arguments.
func (c *Checker) mayImplementInterface(subject Type, name string) bool {
	head := typeHeadName(subject)
	for _, spec := range c.implementations {
		if spec.InterfaceName != name {
			continue
		}
		target := normalizeSpecialType(spec.Target)
		if isTypeParameter(target) || head == "" || typeHeadName(target) == head {
			return true
		}
	}
	return false
}

func typeHeadName(t Type) string {
	t = normalizeSpecialType(t)
	if t == nil || isUnknownType(t) {
		return ""
	}
	if name, ok := structName(t); ok {
		return name
	}
	if applied, ok := t.(AppliedType); ok {
		return typeHeadName(applied.Base)
	}
	return typeName(t)
}
