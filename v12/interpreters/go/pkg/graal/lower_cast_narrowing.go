package graal

import (
	"fmt"
	"sort"

	"able/interpreter-go/pkg/ast"
)

// Spec 6.3.5 C1 rule 5: `v as T` narrows a union, nullable, result,
// interface or dynamic value to a member, raising when the value has another type. It
// lowers as `v match { case $cast: T => $cast, case _ => raise ... }`, planned
// while scanning so the binding has a slot.
//
// `v as? T` (6.3.5.1) yields nil instead of raising: the narrowing match's
// fallback is nil, and any other cast lowers as
// `(v as T) rescue { case _: Error => nil }`.
func (g *gen) planNarrowingCast(expr *ast.TypeCastExpression) ast.Expression {
	if planned, ok := g.castMatches[expr]; ok {
		return planned
	}
	target, err := g.testedType(expr.TargetType)
	if err != nil {
		return nil // reported when the cast is emitted
	}
	// The operand has no expected type (spec 6.1.1).
	hint, hinted := g.hint, g.hinted
	g.hinted = false
	got, err := g.inferType(expr.Expression)
	g.hint, g.hinted = hint, hinted
	if err != nil {
		return nil
	}
	var planned ast.Expression
	misses := g.castMisses(got, target)
	switch {
	case misses && !expr.Optional:
		// No clause would give a value: the operand runs, and the cast fails.
		other := ast.ID(fmt.Sprintf("$cast_%d_other", len(g.castMatches)))
		message := ast.Str("cannot cast the value to the requested type")
		g.castFailures[message] = castFailure{subject: other.Name, target: ast.TypeLabel(expr.TargetType)}
		planned = ast.NewBlockExpression([]ast.Statement{
			ast.NewAssignmentExpression(ast.AssignmentDeclare, other, expr.Expression), ast.NewRaiseStatement(message)})
	case g.narrowingCast(got, target) || expr.Optional && memberType(got) && !numberHeld(got, target) || misses:
		name := fmt.Sprintf("$cast_%d", len(g.castMatches))
		var fallback ast.Pattern = ast.NewWildcardPattern()
		var failure ast.Expression = ast.NewNilLiteral()
		if !expr.Optional {
			// The message names the value's runtime type and the target, as
			// the tree-walker's does: "cannot cast String to i32".
			other := name + "_other"
			message := ast.Str("cannot cast the value to the requested type")
			g.castFailures[message] = castFailure{subject: other, target: ast.TypeLabel(expr.TargetType)}
			fallback = ast.ID(other)
			failure = ast.NewBlockExpression([]ast.Statement{ast.NewRaiseStatement(message)})
		}
		planned = ast.NewMatchExpression(expr.Expression, []*ast.MatchClause{
			ast.NewMatchClause(ast.NewTypedPattern(ast.ID(name), expr.TargetType), ast.ID(name), nil),
			ast.NewMatchClause(fallback, failure, nil),
		})
		if !expr.Optional {
			clauses := planned.(*ast.MatchExpression).Clauses
			ast.MarkPatternTests(clauses[0].Pattern, false) // `as` converts, `as?` tests (spec 5.2.7)
		}
	case expr.Optional:
		plain := ast.NewTypeCastExpression(expr.Expression, expr.TargetType)
		ast.SetSpan(plain, expr.Span())
		planned = ast.NewRescueExpression(plain, []*ast.MatchClause{
			ast.NewMatchClause(ast.NewTypedPattern(ast.NewWildcardPattern(), ast.Ty("Error")), ast.NewNilLiteral(), nil),
		})
	default:
		return nil
	}
	ast.SetSpan(planned, expr.Span())
	g.castMatches[expr] = planned
	return planned
}

func (g *gen) narrowingCast(got, target valType) bool {
	switch got.kind {
	case kindUnion, kindOption, kindResult, kindInterface:
	case kindFieldValue:
		// A dynamic value of unknown type; a number converts instead (N2).
		return target.kind != kindFieldValue && (!target.numeric() || target.character)
	default:
		return false
	}
	if target.kind == kindInterface || g.assignable(got, target) {
		return false // an interface upcast or an already-compatible value
	}
	return !(g.implementsError(got) && target.kind == kindStruct) // error payload recovery
}

// castMisses reports a cast that no value of got can pass, in a body that is
// compiled for several types: `x as? i32` in `fn f<T>(x: T)`, for a String.
func (g *gen) castMisses(got, target valType) bool {
	if len(g.subst) == 0 || got.kind == kindFieldValue || target.kind == kindInterface || g.assignable(got, target) || got.same(target) {
		return false
	}
	if got.numeric() && target.numeric() && !got.character && !target.character {
		return false
	}
	return !(g.implementsError(got) && target.kind == kindStruct)
}

// memberType reports a union, optional or result, of which a cast can take one
// member.
func memberType(typ valType) bool {
	return typ.kind == kindUnion || typ.kind == kindOption || typ.kind == kindResult
}

type castFailure struct {
	subject string // the binding of the value that failed the cast
	target  string
}

// emitCastFailureMessage pushes "cannot cast <runtime type> to <target>".
func (g *gen) emitCastFailureMessage(at ast.Node, failure castFailure) (valType, error) {
	subject, ok := g.lookupBinding(failure.subject)
	if !ok {
		return valType{}, g.fail(at, "cast subject %s is not bound", failure.subject)
	}
	g.a.ldcString("cannot cast ")
	switch subject.typ.kind {
	case kindFieldValue, kindInterface, kindUnion, kindOption, kindResult:
		if subject.typ.kind == kindInterface {
			recordImplementorTypes(subject.typ.class, g.structs)
		}
		g.load(subject.slot, subject.typ)
		if err := g.emitSemanticValue(subject.typ); err != nil {
			return valType{}, err
		}
		g.a.invoke(0xb8, "able/prog/DynSemanticTypes", "label", "(Lable/prog/FieldValue;)Ljava/lang/String;", false)
	default:
		g.a.ldcString(patternTypeLabel(subject.typ))
	}
	g.a.invoke(0xb6, "java/lang/String", "concat", "(Ljava/lang/String;)Ljava/lang/String;", true)
	g.a.ldcString(" to " + failure.target)
	g.a.invoke(0xb6, "java/lang/String", "concat", "(Ljava/lang/String;)Ljava/lang/String;", true)
	return stringType(), nil
}

// recordImplementorTypes names, at run time, the concrete structs an
// interface value can hold.
func recordImplementorTypes(class string, structs map[string]*structLayout) {
	names := make([]string, 0, len(allStructs))
	for name := range allStructs {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		layout := allStructs[name]
		if layout == nil || layout.primitiveType != nil {
			continue
		}
		typ := valType{kind: kindStruct, class: layout.className}
		if typeImplementsClass(typ, class, structs) {
			recordDynamicSemanticType(typ)
		}
	}
}
