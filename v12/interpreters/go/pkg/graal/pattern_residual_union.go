package graal

// A residual is a restriction of the original value domain. In particular,
// discard-to-void assignability is not evidence that an excluded value fits.
func (g *gen) residualAlternativeFits(value, narrowed valType) bool {
	for _, alternative := range patternAlternatives(narrowed) {
		if value.same(alternative) {
			return true
		}
		if alternative.kind != kindVoid && alternative.kind != kindUnit && g.assignable(value, alternative) {
			return true
		}
	}
	return false
}

func (g *gen) emitResidualAlternative(value, narrowed valType) (bool, error) {
	if value.same(narrowed) {
		return true, nil
	}
	switch value.kind {
	case kindUnion:
		return true, g.emitUnionResidual(value, narrowed)
	case kindOption, kindResult:
		return true, g.emitOutcomeResidual(value, narrowed)
	}
	if g.residualAlternativeFits(value, narrowed) {
		return true, g.coerce(value, narrowed, nil)
	}
	g.discard(value)
	g.raiseEmpty("MatchError")
	return false, nil
}

// Earlier unguarded clauses proved the excluded tags unreachable. Decode the
// remaining tags normally, preserving each payload and its native carrier.
func (g *gen) emitUnionResidual(value, narrowed valType) error {
	layout := unionValueLayout(value)
	if layout == nil {
		return g.fail(nil, "residual union has no layout")
	}
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	labels := make([]string, len(layout.variants))
	for i := range labels {
		labels[i] = g.fresh("residual_union_tag")
	}
	bad, done := g.fresh("residual_union_invalid"), g.fresh("residual_union_joined")
	g.a.dup()
	g.a.getfield(value.class, "tag", "I")
	g.a.tableSwitch(labels, bad)
	for i, label := range labels {
		g.a.setStack(append(append([]vinfo(nil), prefix...), value.vinfo()))
		g.a.label(label)
		g.loadUnionPayload(value, i)
		falls, err := g.emitResidualAlternative(layout.variants[i], narrowed)
		if err != nil {
			return err
		}
		if falls {
			g.a.gotoLabel(done)
		}
	}
	g.a.setStack(append(append([]vinfo(nil), prefix...), value.vinfo()))
	g.a.label(bad)
	g.a.popCat1()
	emitStateThrow(g.a, "invalid residual union tag")
	g.a.setStack(append(prefix, narrowed.vinfo()))
	g.a.label(done)
	return nil
}
