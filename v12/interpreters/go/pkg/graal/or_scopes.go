package graal

import "able/interpreter-go/pkg/ast"

type nilHandlerScope struct {
	body         *ast.BlockExpression
	local        string
	fallbackName string
}

var nilHandlerScopes map[*ast.OrElseExpression]nilHandlerScope

type orPlan struct {
	nilFailure, errorFailure bool
	nilBinding               binding
	nilInitializer           ast.Expression
	nilMissing               string
	result                   valType
	literalHandler           bool // the handler's literals adopt result
}

func (r *bindingResolver) resolveOrElse(expr *ast.OrElseExpression) error {
	if err := r.expression(&expr.Expression); err != nil {
		return err
	}
	if expr.Handler == nil {
		return r.fail(expr, "or needs a handler")
	}
	if expr.ErrorBinding != nil {
		info := nilHandlerScope{body: cloneSyntax(expr.Handler)}
		name := expr.ErrorBinding.Name
		r.push()
		if r.lookup(name) == "" {
			info.local = r.bind(ast.ID(name), true).Name
			info.fallbackName = name
		}
		err := r.statements(info.body.Body)
		r.pop()
		if err != nil {
			return err
		}
		nilHandlerScopes[expr] = info
	}
	r.push()
	defer r.pop()
	expr.ErrorBinding = r.bind(expr.ErrorBinding, true)
	if expr.Handler != nil {
		return r.statements(expr.Handler.Body)
	}
	return nil
}

func (g *gen) outcomeFailures(typ valType) (nilFailure, errorFailure bool) {
	switch typ.kind {
	case kindFieldValue:
		return true, true
	case kindOption, kindResult:
		nilFailure, errorFailure = g.outcomeFailures(*typ.elem)
		return nilFailure || typ.kind == kindOption, errorFailure || typ.kind == kindResult
	case kindUnion:
		for _, variant := range unionValueLayout(typ).variants {
			n, e := g.outcomeFailures(variant)
			nilFailure, errorFailure = nilFailure || n, errorFailure || e
		}
		return
	default:
		return typ.kind == kindNil, implementsErrorType(typ, g.structs)
	}
}

func (g *gen) scanOrElse(expr *ast.OrElseExpression) error {
	if g.hinted && expectsFutureHandle(g.hint) {
		g.markHandleOutcome(expr)
	}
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
	previous := g.rawFuture
	g.rawFuture = g.orHandles[expr]
	var inner valType
	var err error
	if g.directDynamicResult(expr.Expression) {
		inner = fieldValueType()
	} else {
		inner, err = g.inferType(expr.Expression)
	}
	g.rawFuture = previous
	leave()
	leave = func() {}
	if err != nil {
		return err
	}
	plan := orPlan{}
	plan.nilFailure, plan.errorFailure = g.outcomeFailures(inner)
	success, err := g.outcomeSuccessType(inner)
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
	if plan.errorFailure || expr.ErrorBinding == nil && plan.nilFailure {
		if expr.ErrorBinding != nil {
			bound, exists := g.orBound[expr]
			if !exists {
				bound = g.allocSlot(errorType())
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
	if plan.nilFailure && expr.ErrorBinding != nil {
		info := nilHandlerScopes[expr]
		if info.body == nil {
			return g.fail(expr, "missing nil-handler lexical scope")
		}
		if info.local != "" {
			fallback := ast.ID(info.fallbackName)
			typ, err := g.inferHandleType(fallback)
			if err != nil {
				if g.fns[info.fallbackName] != nil || g.generics[info.fallbackName] != nil {
					return err
				}
				typ, plan.nilMissing = errorType(), info.fallbackName
			} else {
				plan.nilInitializer = fallback
			}
			plan.nilBinding = g.allocSlot(typ)
			g.bindings[info.local] = plan.nilBinding
			if plan.nilMissing != "" {
				g.undefinedSlots[plan.nilBinding.slot] = plan.nilMissing
			}
		}
		adoptSuccess(info.body)
		if err := g.scanStmts(info.body.Body); err != nil {
			return err
		}
		typ, err := g.blockValueType(info.body)
		if err != nil {
			return err
		}
		types = append(types, typ)
	}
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
