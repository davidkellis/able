package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) expectFutureValue(want valType) func() {
	previous := g.futureExpected
	g.futureExpected = &want
	return func() { g.futureExpected = previous }
}

// Explicit future patterns inspect the handle, just like status/value/cancel.
// A match must not block before it can select such a clause.
func (g *gen) matchUsesFutureHandle(expr *ast.MatchExpression) bool {
	if g.handleMatches[expr] {
		return true
	}
	for _, clause := range expr.Clauses {
		if clause == nil {
			continue
		}
		pattern, ok := clause.Pattern.(*ast.TypedPattern)
		if !ok {
			continue
		}
		want, err := g.typeOf(pattern.TypeAnnotation)
		if err != nil {
			continue
		}
		for _, alternative := range patternAlternatives(want) {
			if alternative.kind == kindFuture {
				return true
			}
		}
	}
	return false
}

// The type expected of a match is that of its arms, not of what it looks at.
func (g *gen) matchInputType(expr *ast.MatchExpression) (valType, error) {
	defer g.withoutValueContext()()
	if g.directDynamicResult(expr.Subject) {
		return fieldValueType(), nil
	}
	if g.matchUsesFutureHandle(expr) {
		return g.inferHandleType(expr.Subject)
	}
	return g.inferType(expr.Subject)
}

func (g *gen) emitMatchInput(expr *ast.MatchExpression) (valType, error) {
	defer g.withoutValueContext()()
	if g.directDynamicResult(expr.Subject) {
		typ, _, err := g.emitDynScalarCall(expr.Subject.(*ast.FunctionCall), "value")
		return typ, err
	}
	if g.matchUsesFutureHandle(expr) {
		return g.emitHandle(expr.Subject)
	}
	return g.emitExpr(expr.Subject)
}

// Expected handle supertypes keep the selected future. Other value contexts
// observe only the selected alternative, leaving every other task untouched.
func (g *gen) futureValueViewType(typ valType) (valType, error) {
	if typ.kind != kindFuture && typ.kind != kindUnion && typ.kind != kindOption && typ.kind != kindResult {
		return typ, nil
	}
	if typ.kind == kindFuture {
		if g.futureExpected != nil && g.futureHandleFits(typ, *g.futureExpected) {
			return typ, nil
		}
		return typ.futureResult(), nil
	}
	if (typ.kind == kindOption || typ.kind == kindResult) && typ.elem != nil {
		view, err := g.futureValueViewType(*typ.elem)
		if err != nil || view.same(*typ.elem) {
			return typ, err
		}
		return outcomeType(typ.kind, view), nil
	}
	layout := unionValueLayout(typ)
	if layout == nil {
		return typ, nil
	}
	changed := false
	variants := make([]valType, len(layout.variants))
	for tag, variant := range layout.variants {
		view, err := g.futureValueViewType(variant)
		if err != nil {
			return valType{}, err
		}
		variants[tag] = view
		changed = changed || !view.same(variant)
	}
	if !changed {
		return typ, nil
	}
	return g.unionOf(variants)
}

func (g *gen) futureHandleFits(handle, expected valType) bool {
	switch expected.kind {
	case kindFuture, kindInterface:
		return g.assignable(handle, expected)
	case kindUnion:
		layout := unionValueLayout(expected)
		if layout == nil {
			return false
		}
		for _, variant := range layout.variants {
			if g.futureHandleFits(handle, variant) {
				return true
			}
		}
	case kindOption, kindResult:
		return expected.elem != nil && g.futureHandleFits(handle, *expected.elem)
	}
	return false
}

func (g *gen) emitFutureValueView(got valType, at ast.Node) (valType, error) {
	want, err := g.futureValueViewType(got)
	if err != nil || got.same(want) {
		return want, err
	}
	if got.kind == kindFuture {
		return want, g.joinFuture(want)
	}
	if got.kind == kindOption || got.kind == kindResult {
		return want, g.emitFutureOutcomeView(got, want, at)
	}
	layout := unionValueLayout(got)
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	labels := make([]string, len(layout.variants))
	for tag := range labels {
		labels[tag] = g.fresh("future_union_view")
	}
	bad, done := g.fresh("future_union_invalid"), g.fresh("future_union_viewed")
	g.a.dup()
	g.a.getfield(got.class, "tag", "I")
	g.a.tableSwitch(labels, bad)
	for tag, label := range labels {
		g.a.setStack(append(append([]vinfo(nil), prefix...), got.vinfo()))
		g.a.label(label)
		variant := g.loadUnionPayload(got, tag)
		view, err := g.emitFutureValueView(variant, at)
		if err != nil {
			return valType{}, err
		}
		if err := g.coerce(view, want, at); err != nil {
			return valType{}, err
		}
		g.a.gotoLabel(done)
	}
	g.a.setStack(append(append([]vinfo(nil), prefix...), got.vinfo()))
	g.a.label(bad)
	g.a.popCat1()
	emitStateThrow(g.a, "invalid union tag")
	g.a.setStack(append(prefix, want.vinfo()))
	g.a.label(done)
	return want, nil
}

func (g *gen) emitFutureOutcomeView(got, want valType, at ast.Node) error {
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	absent, done := g.fresh("future_outcome_absent"), g.fresh("future_outcome_viewed")
	g.a.dup()
	g.a.getfield(outcomeClass, "ok", "Z")
	g.a.ifBranch(0x99, absent)
	g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
	g.unbox(*got.elem)
	view, err := g.emitFutureValueView(*got.elem, at)
	if err != nil {
		return err
	}
	if err := g.coerce(view, *want.elem, at); err != nil {
		return err
	}
	g.packSuccess(*want.elem)
	g.a.gotoLabel(done)
	g.a.setStack(append(append([]vinfo(nil), prefix...), got.vinfo()))
	g.a.label(absent)
	// Nil and Error lanes already have the shared outcome representation.
	g.a.setStack(append(prefix, want.vinfo()))
	g.a.label(done)
	return nil
}

// Spec 12.3.2 evaluates a future only where its payload type is required.
// Generic source that receives a future as a type argument only ever requires
// that type argument, i.e. the handle, so a specialization whose arguments are
// futures performs no implicit evaluation.
func (g *gen) opaqueFutureArguments() bool {
	for _, argument := range g.subst {
		if carriesFuture(argument) {
			return true
		}
	}
	return false
}
