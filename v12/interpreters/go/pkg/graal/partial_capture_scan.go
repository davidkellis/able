package graal

// Raw captures survive evaluation of later operands before conversions run.
// Reserve their locals during scanning so every incoming control-flow edge
// receives the same initialized slots, including a loop's zero-iteration edge.
func (g *gen) scanPartialCaptureStage(capture *partialCapture) error {
	previous, hinted, raw := g.hint, g.hinted, g.rawFuture
	defer func() { g.hint, g.hinted, g.rawFuture = previous, hinted, raw }()
	want := capture.typ
	g.hint, g.hinted = want, true
	defer g.expectFutureValue(want)()
	g.rawFuture = want.kind == kindFuture || want.kind == kindFieldValue
	var typ valType
	var err error
	if capture.generic != nil {
		g.hinted = false
		typ, err = g.inferHandleType(capture.expr)
		typ = genericLambdaCallView(typ, capture.generic)
	} else {
		leave := g.withoutValueContext()
		stored, storedErr := g.inferHandleType(capture.expr)
		leave()
		if storedErr == nil && g.dynamicCallableType(stored).kind == kindPolyFunc {
			// A generic callable keeps its family carrier until the later
			// conversion creates the requested monomorphic adapter.
			typ = stored
		} else {
			if err := g.noteExpectedLambda(capture.expr, want); err != nil {
				return err
			}
			typ, err = g.inferType(capture.expr)
		}
	}
	if err != nil {
		return err
	}
	slot := capture.slot
	if !typ.same(want) {
		slot = g.allocSlot(typ)
	}
	capture.rawSlot = &slot
	return nil
}
