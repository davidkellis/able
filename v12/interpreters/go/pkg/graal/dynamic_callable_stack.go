package graal

import "able/interpreter-go/pkg/ast"

// Calling a runtime value requires its callable alternative. Reading or storing
// an optional/result value still retains nil/Error until this checked use.
func (g *gen) dynamicCallableType(value valType) valType {
	if g.inDynamicRealm() {
		for (value.kind == kindOption || value.kind == kindResult) && value.elem != nil {
			value = *value.elem
		}
	}
	return value
}

func (g *gen) dynamicCallableNeedsCheck(expr ast.Expression) bool {
	if !g.inDynamicRealm() {
		return false
	}
	raw, err := g.inferHandleType(expr)
	return err == nil && !g.dynamicCallableType(raw).same(raw)
}

// Keep the callee's value while all arguments run. An indexed Error is still a
// value at this point; callable/type checks occur after argument evaluation.
func (g *gen) emitDynamicCallStack(call *ast.FunctionCall, target valType, params []valType, handle bool) error {
	var got valType
	var err error
	if handle {
		got, err = g.emitHandle(call.Callee)
	} else {
		got, err = g.emitExpr(call.Callee)
	}
	if err != nil {
		return err
	}
	callee := g.allocDynamicCallStage(got)
	g.store(callee.slot, got)
	args := completeCallArguments(params, call.Arguments)
	if len(args) != len(params) {
		return g.fail(call, "function expects %d arguments", len(params))
	}
	staged := make([]binding, len(args))
	for i, arg := range args {
		if err := g.noteExpectedLambda(arg, params[i]); err != nil {
			return err
		}
		raw, err := g.emitExpectedRaw(arg, params[i])
		if err != nil {
			return err
		}
		staged[i] = g.allocDynamicCallStage(raw)
		g.store(staged[i].slot, raw)
	}
	g.load(callee.slot, callee.typ)
	if err := g.coerce(callee.typ, target, call.Callee); err != nil {
		return err
	}
	for i, value := range staged {
		g.load(value.slot, value.typ)
		if err := g.coerce(value.typ, params[i], args[i]); err != nil {
			return err
		}
	}
	return nil
}

func (g *gen) emitPartialCaptures(plan *partialPlan) error {
	// Ordinary static captures keep their existing direct lowering.
	if !g.inDynamicRealm() {
		for _, capture := range plan.captures {
			got, err := g.emitPartialCapture(capture, false)
			if err != nil {
				return err
			}
			if err := g.coerce(got, capture.typ, capture.expr); err != nil {
				return err
			}
			g.store(capture.slot.slot, capture.typ)
		}
		return nil
	}
	staged := make([]binding, len(plan.captures))
	for i, capture := range plan.captures {
		got, err := g.emitPartialCapture(capture, true)
		if err != nil {
			return err
		}
		if capture.rawSlot == nil {
			return g.fail(capture.expr, "partial capture staging was not scanned")
		}
		if !got.same(capture.rawSlot.typ) {
			return g.fail(capture.expr, "partial capture staging changed after scanning: got %s, planned %s", got.descriptor(), capture.rawSlot.typ.descriptor())
		}
		staged[i] = *capture.rawSlot
		g.store(staged[i].slot, got)
	}
	for i, capture := range plan.captures {
		value := staged[i]
		g.load(value.slot, value.typ)
		if err := g.coerce(value.typ, capture.typ, capture.expr); err != nil {
			return err
		}
		g.store(capture.slot.slot, capture.typ)
	}
	return nil
}

func (g *gen) emitPartialCapture(capture partialCapture, raw bool) (valType, error) {
	if capture.generic != nil {
		leave := g.withoutValueContext()
		value, err := g.emitHandle(capture.expr)
		leave()
		return genericLambdaCallView(value, capture.generic), err
	}
	if err := g.noteExpectedLambda(capture.expr, capture.typ); err != nil {
		return valType{}, err
	}
	if raw {
		return g.emitExpectedRaw(capture.expr, capture.typ)
	}
	return g.emitExpected(capture.expr, capture.typ)
}

// Prescan leaves nextSlot before the reserved scratch/temporary block. Staging
// during emission must follow that block and every already materialized local.
func (g *gen) allocDynamicCallStage(typ valType) binding {
	slot := max(g.totalSlots, g.nextSlot, len(g.a.locals))
	g.totalSlots = slot + typ.slots()
	g.nextSlot = g.totalSlots
	g.a.growLocals(g.totalSlots)
	return binding{slot: slot, typ: typ}
}
