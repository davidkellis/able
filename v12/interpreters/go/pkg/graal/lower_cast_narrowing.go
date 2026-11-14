package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Spec 6.3.5 C1 rule 5: `v as T` narrows a union, nullable, result or
// interface value to a member, raising when the value has another type. It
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
	target, err := g.typeOf(expr.TargetType)
	if err != nil {
		return nil // reported when the cast is emitted
	}
	got, err := g.inferType(expr.Expression)
	if err != nil {
		return nil
	}
	var planned ast.Expression
	switch {
	case g.narrowingCast(got, target):
		name := fmt.Sprintf("$cast_%d", len(g.castMatches))
		var failure ast.Expression = ast.NewBlockExpression([]ast.Statement{ast.NewRaiseStatement(ast.Str("cannot cast the value to the requested type"))})
		if expr.Optional {
			failure = ast.NewNilLiteral()
		}
		planned = ast.NewMatchExpression(expr.Expression, []*ast.MatchClause{
			ast.NewMatchClause(ast.NewTypedPattern(ast.ID(name), expr.TargetType), ast.ID(name), nil),
			ast.NewMatchClause(ast.NewWildcardPattern(), failure, nil),
		})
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
	default:
		return false
	}
	if target.kind == kindInterface || g.assignable(got, target) {
		return false // an interface upcast or an already-compatible value
	}
	return !(g.implementsError(got) && target.kind == kindStruct) // error payload recovery
}
