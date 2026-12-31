package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// Shorthand outcomes and user unions share the same nil/Error failure rules.
// Recurse through both shorthand orders so one ! unwraps ?(!T) and !(?T).
func (g *gen) outcomeSuccessType(typ valType) (valType, error) {
	var successes []valType
	var visit func(valType)
	visit = func(value valType) {
		switch value.kind {
		case kindOption, kindResult:
			visit(*value.elem)
		case kindFieldValue:
			successes = append(successes, dynamicValueType())
		case kindUnion:
			if !g.unionCanFail(value) {
				successes = append(successes, value)
				return
			}
			for _, member := range unionMembers(value) {
				visit(member)
			}
		default:
			if value.kind != kindNil && !implementsErrorType(value, g.structs) {
				successes = append(successes, value)
			}
		}
	}
	visit(typ)
	if len(successes) == 0 {
		return valType{kind: kindNever}, nil
	}
	if len(successes) == 1 {
		return valueType(successes[0]), nil
	}
	return g.unionOf(successes)
}

// expectSuccess makes the expected type that of a success value, which is what
// an expected type says about the operand of `or` (spec 7.1.4).
func (g *gen) expectSuccess(operand ast.Expression) func() {
	previous, outer := g.hint, g.successOperand
	g.successOperand = operand
	if g.hinted {
		if success, err := g.outcomeSuccessType(g.hint); err == nil && success.kind != kindNever {
			g.hint = success
		}
	}
	return func() { g.hint, g.successOperand = previous, outer }
}

// returnsOwnOutcome reports a call before `or` whose whole result is a type
// parameter: what the parameter stands for includes the failures that `or`
// handles, so the type expected on success does not bind it.
func (g *gen) returnsOwnOutcome(tmpl *fnSig, call *ast.FunctionCall) bool {
	// Overload selection looks at copies of a call, which share its callee.
	operand, ok := g.successOperand.(*ast.FunctionCall)
	if !ok || operand == nil || operand.Callee != call.Callee {
		return false
	}
	name, simple := typeNameOf(tmpl.fn.ReturnType)
	return simple && slices.Contains(tmpl.typeParams, name)
}

// unionCanFail reports whether a union has a nil or Error member at any depth.
// One that has none is a success as a whole: it keeps its declared type, and
// with it the methods of that type.
func (g *gen) unionCanFail(typ valType) bool {
	switch typ.kind {
	case kindOption, kindResult:
		return true
	case kindUnion:
		for _, variant := range unionValueLayout(typ).variants {
			if g.unionCanFail(variant) {
				return true
			}
		}
		return false
	}
	return typ.kind == kindNil || implementsErrorType(typ, g.structs)
}

// dispatchOutcome runs success or failure for the alternative a value holds. A
// union that cannot fail is one alternative (see outcomeSuccessType).
func (g *gen) dispatchOutcome(typ valType, success, failure func(valType) error) error {
	return g.dispatchAlternatives(typ, g.unionCanFail, success, failure)
}

// dispatchLeaves is dispatchOutcome with every union taken apart.
func (g *gen) dispatchLeaves(typ valType, success, failure func(valType) error) error {
	return g.dispatchAlternatives(typ, func(valType) bool { return true }, success, failure)
}

// Each leaf callback must transfer control (return, throw, or jump). The stack
// prefix is preserved independently for every alternative, including wide values.
func (g *gen) dispatchAlternatives(typ valType, split func(valType) bool, success, failure func(valType) error) error {
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	switch typ.kind {
	case kindFieldValue:
		return g.dispatchFieldOutcome(success, func(value valType) error {
			previous := g.dynamicOutcomeFailure
			g.dynamicOutcomeFailure = true
			defer func() { g.dynamicOutcomeFailure = previous }()
			return failure(value)
		})
	case kindUnion:
		if !split(typ) {
			return success(typ)
		}
		layout := unionValueLayout(typ)
		labels := make([]string, len(layout.variants))
		for i := range labels {
			labels[i] = g.fresh("outcome_variant")
		}
		bad := g.fresh("outcome_invalid")
		g.a.dup()
		g.a.getfield(typ.class, "tag", "I")
		g.a.tableSwitch(labels, bad)
		for tag, label := range labels {
			g.a.setStack(append(append([]vinfo(nil), prefix...), typ.vinfo()))
			g.a.label(label)
			variant := g.loadUnionPayload(typ, tag)
			if err := g.dispatchAlternatives(variant, split, success, failure); err != nil {
				return err
			}
		}
		g.a.setStack(append(prefix, typ.vinfo()))
		g.a.label(bad)
		g.a.popCat1()
		emitStateThrow(g.a, "invalid union tag")
		return nil
	case kindOption, kindResult:
		ok := g.fresh("outcome_success")
		g.a.dup()
		g.a.getfield(outcomeClass, "ok", "Z")
		if g.failureLeaves && nativeImage {
			failure := g.fresh("outcome_failure")
			g.a.rarely(0x99, failure)
			g.a.branch(0xa7, ok)
			g.a.label(failure)
		} else {
			g.a.ifBranch(0x9a, ok)
		}
		failed := nilType()
		if typ.kind == kindResult {
			g.a.getfield(outcomeClass, "error", "Ljava/lang/Object;")
			failed = errorType()
			g.unbox(failed)
		} else {
			g.a.popCat1()
			g.a.aconstNull()
			g.a.checkcast("java/lang/Object")
		}
		if err := failure(failed); err != nil {
			return err
		}
		g.a.setStack(append(prefix, typ.vinfo()))
		g.a.label(ok)
		g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
		g.unbox(*typ.elem)
		return g.dispatchAlternatives(*typ.elem, split, success, failure)
	default:
		if extendsError(typ) {
			g.emitErrorOfView()
			return failure(errorType())
		}
		if typ.kind == kindNil || implementsErrorType(typ, g.structs) {
			return failure(typ)
		}
		return success(typ)
	}
}

// emitOutcomeOperand emits the operand of `!` or `!!` as an outcome whose
// success and failure variants can be dispatched. unwrap raises the bounds
// Error of an array read, which `!` returns.
func (g *gen) emitOutcomeOperand(operand ast.Expression, unwrap bool) (valType, *outcomeSink, error) {
	sink, inner, err := g.offerOutcome(operand, g.inferHandleType, func() (valType, error) {
		return g.emitOutcomeValue(operand, unwrap)
	})
	return inner, sink, err
}

func (g *gen) emitOutcomeValue(operand ast.Expression, unwrap bool) (valType, error) {
	var inner valType
	var err error
	if g.directDynamicResult(operand) {
		// Propagation inspects the producer's actual success/failure variants.
		// An open dynamic result cannot use a guessed scalar return carrier.
		inner, _, err = g.emitDynScalarCall(operand.(*ast.FunctionCall), "value")
	} else if _, ok := g.nativeIndexPayload(operand); ok {
		previous, unwrapping := g.propagatingIndex, g.unwrappingIndex
		g.propagatingIndex, g.unwrappingIndex = operand.(*ast.IndexExpression), unwrap
		inner, err = g.emitHandle(operand)
		g.propagatingIndex, g.unwrappingIndex = previous, unwrapping
	} else {
		inner, err = g.emitHandle(operand)
		// Observe a task that produces the outcome, but keep tasks inside an
		// outcome intact. The surrounding context decides whether to read them.
		for err == nil && inner.kind == kindFuture {
			inner = inner.futureResult()
			err = g.joinFuture(inner)
		}
	}
	return inner, err
}

func (g *gen) emitPropagate(expr *ast.PropagationExpression) (valType, error) {
	if g.inModuleInitializer() && g.fn.name != dynamicEvaluationEntry && !g.inDynamicRealm() {
		return valType{}, g.fail(expr, "`!` at package level has no enclosing function to receive the failure; handle it with or, else or match")
	}
	inner, sink, err := g.emitOutcomeOperand(expr.Expression, false)
	if err != nil {
		return valType{}, err
	}
	if inner.kind == kindNever {
		return inner, nil
	}
	result, err := g.outcomeSuccessType(inner)
	if err != nil {
		return valType{}, err
	}
	if sink != nil {
		if err := g.checkPropagated(inner, inner, expr); err != nil {
			return valType{}, err
		}
	}
	done := g.fresh("propagated_success")
	prefix, err := g.dispatchLeaving(sink, inner, func(value valType) error {
		if err := g.coerce(value, result, expr); err != nil {
			return err
		}
		g.a.gotoLabel(done)
		return nil
	}, func(failed valType) error {
		return g.emitPropagatedFailure(failed, inner, expr)
	})
	if err == nil && result.kind != kindNever {
		g.a.setStack(append(prefix, result.vinfo()))
		g.a.label(done)
	}
	return result, err
}

// emitPropagatedFailure leaves the current function with the failure on the
// stack, which `!` found in an operand of type inner.
func (g *gen) emitPropagatedFailure(failed, inner valType, at ast.Node) error {
	if g.refusesPropagated(failed, inner) {
		return g.fail(at, "the enclosing function must accept propagated %s", failed.String())
	}
	if g.fn.name == spawnBlockName {
		// A spawn block is its own propagation context: an Error fails
		// the task's Future, and nil is the task's result (§12.2.2).
		if failed.kind == kindNil {
			if g.fn.ret.kind == kindVoid {
				g.discard(failed)
				g.a.retV()
				return nil
			}
			if g.fn.ret.kind == kindFieldValue || g.propagationFailureFits(failed, g.fn.ret, map[string]bool{}) {
				return g.adaptReturn(failed, at)
			}
		} else {
			g.wrapRaised()
			return nil
		}
	}
	if g.fn.ret.kind == kindVoid || g.fn.ret.kind == kindUnit {
		if failed.kind == kindNil {
			g.discard(failed)
			emitStateThrow(g.a, "dynamic failure")
		} else {
			g.wrapRaised()
		}
		return nil
	}
	if !g.acceptsPropagated(failed) {
		if failed.kind == kindNil {
			g.discard(failed)
			g.a.newObject("able/prog/MessageError")
			g.a.dup()
			g.a.invoke(0xb7, "able/prog/MessageError", "<init>", "()V", true)
			g.a.dup()
			g.a.ldcString("return type does not accept propagated nil")
			g.a.putfield("able/prog/MessageError", "message", "Ljava/lang/String;")
			g.wrapRaised()
			return nil
		}
		// An explicit dynamic boundary checks the actual failure variant
		// against the consumer's return contract when it is encountered.
		if err := g.emitDynamicProjection(failed, g.fn.ret, at); err != nil {
			return err
		}
		return g.rawReturn(g.fn.ret)
	}
	return g.adaptReturn(failed, at)
}

func (g *gen) acceptsPropagated(failed valType) bool {
	if g.hasExplicitSourceReturnContract() {
		return g.propagationFailureFits(failed, g.fn.ret, map[string]bool{})
	}
	return g.assignable(failed, g.fn.ret)
}

// refusesPropagated reports a failure that the current function's declared
// result has no place for. Dynamic code finds that out when it happens.
func (g *gen) refusesPropagated(failed, inner valType) bool {
	if g.inDynamicRealm() || inner.kind == kindFieldValue || g.dynamicOutcomeFailure {
		return false
	}
	if g.fn.name == spawnBlockName && (failed.kind != kindNil || g.fn.ret.kind == kindVoid || g.fn.ret.kind == kindFieldValue) {
		return false
	}
	if g.fn.ret.kind == kindVoid || g.fn.ret.kind == kindUnit {
		return g.hasExplicitSourceReturnContract()
	}
	return !g.acceptsPropagated(failed)
}

// checkPropagated reports a failure in typ, an operand's type, that the
// current function refuses. An operand delivered by branch may turn out not to
// fail; the program is wrong all the same.
func (g *gen) checkPropagated(typ, inner valType, at ast.Node) error {
	switch {
	case typ.kind == kindOption || typ.kind == kindResult:
		failed := nilType()
		if typ.kind == kindResult {
			failed = errorType()
		}
		if err := g.checkPropagated(failed, inner, at); err != nil {
			return err
		}
		return g.checkPropagated(*typ.elem, inner, at)
	case typ.kind == kindUnion && g.unionCanFail(typ):
		for _, member := range unionMembers(typ) {
			if err := g.checkPropagated(member, inner, at); err != nil {
				return err
			}
		}
	case typ.kind == kindNil || implementsErrorType(typ, g.structs):
		if g.refusesPropagated(typ, inner) {
			return g.fail(at, "the enclosing function must accept propagated %s", typ.String())
		}
	}
	return nil
}

func (g *gen) orValueType(expr *ast.OrElseExpression) (valType, error) {
	if err := g.scanExpr(expr); err != nil {
		return valType{}, err
	}
	plan, ready := g.orPlans[expr]
	if !ready {
		return valType{}, g.fail(expr, "or result type is not ready")
	}
	return plan.result, nil
}

func (g *gen) emitOrElse(expr *ast.OrElseExpression) (valType, error) {
	result, err := g.orValueType(expr)
	if err != nil {
		return valType{}, err
	}
	plan := g.orPlans[expr]
	previous := g.rawFuture
	g.rawFuture = g.orHandles[expr]
	var inner valType
	var sink *outcomeSink
	if call, ok := expr.Expression.(*ast.FunctionCall); ok && g.directDynamicResult(call) {
		mode := "operand"
		if g.orHandles[expr] {
			mode = "value"
		}
		inner, _, err = g.emitDynScalarCall(call, mode)
	} else {
		leave := g.expectSuccess(expr.Expression)
		sink, inner, err = g.offerOutcome(expr.Expression, g.inferType, func() (valType, error) {
			return g.emitTransferExpr(expr.Expression)
		})
		leave()
	}
	g.rawFuture = previous
	if err != nil {
		return valType{}, err
	}
	if inner.kind == kindNever {
		return inner, nil
	}
	joinLocals := append([]vinfo(nil), g.a.locals...)
	if sink != nil {
		joinLocals = sink.locals
	}
	done, handler, nilHandler := g.fresh("or_done"), g.fresh("or_error"), g.fresh("or_nil")
	prefix, err := g.dispatchProduced(sink, inner, func(value valType) error {
		if err := g.coerce(value, result, expr); err != nil {
			return err
		}
		g.a.gotoLabel(done)
		return nil
	}, func(failed valType) error {
		if failed.kind == kindNil && expr.ErrorBinding != nil {
			g.discard(failed)
			if err := g.initializeNilBinding(expr, plan); err != nil {
				return err
			}
			g.a.gotoLabel(nilHandler)
		} else {
			if expr.ErrorBinding == nil {
				g.discard(failed)
			} else {
				bound := g.orBound[expr]
				g.freshHandlerCell(bound)
				g.store(bound.slot, errorType())
			}
			g.a.gotoLabel(handler)
		}
		return nil
	})
	if err != nil {
		return valType{}, err
	}
	saved := g.overlay
	if plan.errorFailure || expr.ErrorBinding == nil && plan.nilFailure {
		g.a.setStack(prefix)
		g.a.locals = append([]vinfo(nil), joinLocals...)
		g.a.label(handler)
		if expr.ErrorBinding != nil {
			g.overlay = g.withOverlay(expr.ErrorBinding.Name, g.orBound[expr])
		}
		if err := g.emitOrHandler(expr.Handler, plan, done); err != nil {
			g.overlay = saved
			return valType{}, err
		}
		g.overlay = saved
	}
	if plan.nilFailure && expr.ErrorBinding != nil {
		g.a.setStack(prefix)
		g.a.locals = append([]vinfo(nil), joinLocals...)
		g.a.label(nilHandler)
		if err := g.emitOrHandler(nilHandlerScopes[expr].body, plan, done); err != nil {
			return valType{}, err
		}
	}
	if result.kind != kindNever {
		g.a.setStack(append(prefix, result.vinfo()))
		// Dynamic capture stages initialized in a handler do not exist on
		// the successful edge. Only pre-dispatch locals survive this join.
		g.a.locals = append([]vinfo(nil), joinLocals...)
		g.a.label(done)
	}
	return result, nil
}

func (g *gen) emitOrHandler(body *ast.BlockExpression, plan orPlan, done string) error {
	result := plan.result
	if plan.literalHandler {
		previous, hinted := g.hint, g.hinted
		g.hint, g.hinted = result, true
		defer func() { g.hint, g.hinted = previous, hinted }()
	}
	typ, err := g.emitValueBlock(body)
	if err != nil {
		return err
	}
	if typ.kind != kindNever {
		if err := g.coerce(typ, result, body); err != nil {
			return err
		}
		g.a.gotoLabel(done)
	}
	return nil
}

func (g *gen) freshHandlerCell(bound binding) {
	if cell, ok := g.cellSlot(bound.slot); ok {
		g.pushCell(bound.typ)
		g.a.astore(cell, cellClass(bound.typ))
	}
}

func (g *gen) initializeNilBinding(expr *ast.OrElseExpression, plan orPlan) error {
	if nilHandlerScopes[expr].local == "" {
		return nil
	}
	bound := plan.nilBinding
	g.freshHandlerCell(bound)
	if plan.nilMissing != "" {
		cell, _ := g.cellSlot(bound.slot)
		g.a.aload(cell)
		g.a.ldcString("Undefined variable '" + sourceVariableName(plan.nilMissing) + "'")
		g.a.putfield(cellRefClass, "undefined", "Ljava/lang/String;")
		return nil
	}
	typ, err := g.emitExpected(plan.nilInitializer, bound.typ)
	if err != nil {
		return err
	}
	if err := g.coerce(typ, bound.typ, expr); err != nil {
		return err
	}
	g.store(bound.slot, bound.typ)
	return nil
}
