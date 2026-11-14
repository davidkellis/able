package typechecker

import (
	"fmt"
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
	if s == nil || s.PatternChecked || c.conditionAssignments[s] {
		return nil
	}
	if s.Operator != ast.AssignmentDeclare && s.Operator != ast.AssignmentAssign {
		return nil
	}
	pattern, ok := s.Left.(ast.Pattern)
	if !ok || !c.patternRefutable(env, pattern, value, s.Right) {
		return nil
	}
	return []Diagnostic{{
		Message: fmt.Sprintf("typechecker: this pattern does not match every value of type %s; narrow with `as`, test it in an if condition or match, or add `else { ... }` (spec 5.2)", typeName(value)),
		Node:    s.Left,
	}}
}

func (c *Checker) refutableForPatternDiagnostics(env *Environment, pattern ast.Pattern, element Type) []Diagnostic {
	if !c.patternRefutable(env, pattern, element, nil) {
		return nil
	}
	node, _ := pattern.(ast.Node)
	return []Diagnostic{{
		Message: fmt.Sprintf("typechecker: a for-loop pattern must match every element of type %s; test elements in the body (spec 8.2.2)", typeName(element)),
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
	return []Diagnostic{{
		Message: fmt.Sprintf("typechecker: non-exhaustive match: no clause covers every value of %s; add those cases or `case _ =>`, or use `match?` (spec 8.1.2)", strings.Join(names, " | ")),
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
	// mismatch, which the assignment checks report.
	if _, typed := pattern.(*ast.TypedPattern); typed && len(components) == 1 && !openPatternComponent(components[0]) {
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
	if !known {
		return true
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
	if future, ok := component.(FutureType); ok {
		// A future read where its value is expected awaits it (spec 12.3).
		if _, wantsFuture := annotation.(FutureType); !wantsFuture {
			return c.typedPatternWidens(env, pattern, future.Result, value)
		}
	}
	if !c.typeAssignableInExpectedContext(component, annotation) {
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
