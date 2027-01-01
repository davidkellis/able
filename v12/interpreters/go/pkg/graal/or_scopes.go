package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

type orPlan struct {
	fails          bool // the handler may run
	result         valType
	literalHandler bool // the handler's literals adopt result
}

func (r *bindingResolver) resolveOrElse(expr *ast.OrElseExpression) error {
	if err := r.expression(&expr.Expression); err != nil {
		return err
	}
	if expr.Handler == nil {
		return r.fail(expr, "or needs a handler")
	}
	r.push()
	defer r.pop()
	expr.ErrorBinding = r.bind(expr.ErrorBinding, true)
	return r.statements(expr.Handler.Body)
}

func (g *gen) outcomeFailures(typ valType) (nilFailure, errorFailure bool) {
	switch typ.kind {
	case kindFieldValue:
		return true, true
	case kindOption, kindResult:
		nilFailure, errorFailure = g.outcomeFailures(*typ.elem)
		return nilFailure || typ.kind == kindOption, errorFailure || typ.kind == kindResult
	case kindUnion:
		if valueError(typ, g.structs) {
			return false, true
		}
		for _, variant := range unionValueLayout(typ).variants {
			n, e := g.outcomeFailures(variant)
			nilFailure, errorFailure = nilFailure || n, errorFailure || e
		}
		return
	default:
		return typ.kind == kindNil, isError(typ, g.structs)
	}
}

// orFailureType is the type of `e` in `or { e => ... }`: what the operand can
// fail with (spec 11.2.4). In generic code the declaration decides, which the
// checker has seen, and not the type arguments.
func (g *gen) orFailureType(expr *ast.OrElseExpression, operand valType, nilFailure, errorFailure bool) valType {
	if g.fn != nil && g.fn.subst != nil {
		if declared, ok := g.checkedNameType(expr.ErrorBinding); ok {
			return declared
		}
	}
	if hasOpenOutcome(operand) {
		return dynamicValueType() // known at run time only, like the operand
	}
	switch {
	case nilFailure && errorFailure:
		return nullableTypeOf(errorType())
	case nilFailure:
		return nilType()
	}
	return errorType()
}

// uncontextedType is expr's own type: a call of a function defined at run time
// has the type its context asks for while the context is set.
func (g *gen) uncontextedType(expr ast.Expression, inContext valType) valType {
	defer g.withoutValueContext()()
	if typ, err := g.inferType(expr); err == nil {
		return typ
	}
	return inContext
}

func hasOpenOutcome(typ valType) bool {
	switch typ.kind {
	case kindFieldValue:
		return true
	case kindOption, kindResult:
		return hasOpenOutcome(*typ.elem)
	case kindUnion:
		return slices.ContainsFunc(unionMembers(typ), hasOpenOutcome)
	}
	return false
}

func (g *gen) scanOrElse(expr *ast.OrElseExpression) error {
	if g.orScanned[expr] {
		return nil
	}
	g.orScanned[expr] = true
	defer func() {
		if _, ready := g.orPlans[expr]; !ready {
			delete(g.orScanned, expr)
		}
	}()
	if expr.Handler == nil {
		return g.fail(expr, "or needs a handler")
	}
	leave := g.expectSuccess(expr.Expression)
	defer func() { leave() }()
	if err := g.scanExpr(expr.Expression); err != nil {
		return err
	}
	inner, err := g.inferType(expr.Expression)
	declared := inner
	if g.directDynamicResult(expr.Expression) {
		if err != nil {
			declared = fieldValueType()
		}
		inner, err = fieldValueType(), nil
	}
	leave()
	leave = func() {}
	if err != nil {
		return err
	}
	nilFailure, errorFailure := g.outcomeFailures(inner)
	rule := g.failureRule(expr, inner)
	nilFailure, errorFailure = nilFailure && rule.onNil, errorFailure && rule.onError
	plan := orPlan{fails: nilFailure || errorFailure}
	if g.inDynamicRealm() && g.fn.subst == nil && g.certainSuccess(declared) && g.certainSuccess(g.uncontextedType(expr.Expression, declared)) {
		return g.fail(expr, "%s%s", typechecker.UselessOrMessage(expr.Expression, declared.String()), taskHint(declared)) // the checker's rule
	}
	success, err := g.successTypeUnder(rule, inner)
	if err != nil {
		return err
	}
	types := []valType{success}
	saved := g.overlay
	defer func() { g.overlay = saved }()
	fromSuccess := false
	adoptSuccess := func(handler *ast.BlockExpression) {
		if fromSuccess || g.hinted || success.kind == kindNever || success.kind == kindVoid || !g.handlerNeedsContext(handler) {
			return
		}
		g.hint, g.hinted, fromSuccess = success, true, true
	}
	context := g.hint
	defer func() {
		if fromSuccess {
			g.hint, g.hinted = context, false
		}
	}()
	if plan.fails {
		if expr.ErrorBinding != nil {
			failure := g.orFailureType(expr, inner, nilFailure, errorFailure)
			bound, exists := g.orBound[expr]
			if !exists || !bound.typ.same(failure) {
				bound = g.allocSlot(failure)
				g.orBound[expr] = bound
			}
			g.bindings[expr.ErrorBinding.Name] = bound
			g.overlay = g.withOverlay(expr.ErrorBinding.Name, bound)
		}
		adoptSuccess(expr.Handler)
		if err := g.scanStmts(expr.Handler.Body); err != nil {
			return err
		}
		typ, err := g.blockValueType(expr.Handler)
		if err != nil {
			return err
		}
		types = append(types, typ)
	}
	g.overlay = saved
	// A literal-only handler adopts the success type, as a branch result adopts
	// its sibling's (spec 6.1.1).
	results := []ast.Expression{expr.Expression, resultExpression(expr.Handler)}[:min(len(types), 2)]
	if !g.hinted {
		g.adoptCollectionSiblings(results, types[:len(results)], nil)
	}
	shared, adopts := siblingLiteralType(results, types[:len(results)])
	if fromSuccess && g.allAssignable(types[1:], success) {
		plan.result, plan.literalHandler = success, true
	} else if adopts && !g.hinted {
		plan.result, plan.literalHandler = shared, true
	} else if plan.result, err = g.joinFlowTypes(types); err != nil {
		return err
	}
	g.orPlans[expr] = plan
	return nil
}

// handlerNeedsContext reports an `or` handler whose value cannot be typed
// alone (`{ [] }`, `{ Array.new() }`). It takes the success type, with which the
// handler has to be compatible (spec 11.2.4).
func (g *gen) handlerNeedsContext(handler *ast.BlockExpression) bool {
	switch result := resultExpression(handler).(type) {
	case *ast.ArrayLiteral:
		return len(result.Elements) == 0
	case *ast.MapLiteral:
		return len(result.Elements) == 0
	case *ast.FunctionCall, *ast.StructLiteral:
		if len(handler.Body) != 1 {
			return false
		}
		_, err := g.inferType(result)
		return err != nil
	}
	return false
}

func (g *gen) allAssignable(types []valType, want valType) bool {
	for _, typ := range types {
		if typ.kind != kindNever && !g.assignable(typ, want) {
			return false
		}
	}
	return true
}

// certainSuccess reports a type whose values are never nil or an error. One of
// an interface may be an error.
func (g *gen) certainSuccess(typ valType) bool {
	switch typ.kind {
	case kindNever, kindFieldValue, kindInterface, kindDyn, kindNil, kindOption, kindResult:
		return false
	case kindUnion:
		if valueError(typ, g.structs) {
			return false
		}
		return !slices.ContainsFunc(unionMembers(typ), func(member valType) bool { return !g.certainSuccess(member) })
	}
	return !isError(typ, g.structs)
}
