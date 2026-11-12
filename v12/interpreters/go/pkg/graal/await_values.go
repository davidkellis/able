package graal

// Arm expressions are evaluated before allocating the runtime wrapper. This
// preserves source order and keeps uninitialized JVM objects off branch frames.
func (g *gen) emitAwaitArmValues(spec awaitArmSpec) (int, int, int, error) {
	if err := g.emitArmRef(spec.carrier, spec.kind == 0); err != nil {
		return 0, 0, 0, err
	}
	carrier := g.storeAwaitObject("java/lang/Object")
	if spec.kind == 5 {
		if err := g.emitSleepDeadline(spec.payload); err != nil {
			return 0, 0, 0, err
		}
	} else if spec.kind == 3 {
		typ, err := g.inferType(spec.carrier)
		if err != nil {
			return 0, 0, 0, err
		}
		if typ.kind != kindChannel || typ.elem == nil {
			return 0, 0, 0, g.fail(spec.carrier, "await_send requires a channel")
		}
		got, err := g.emitExpected(spec.payload, *typ.elem)
		if err != nil {
			return 0, 0, 0, err
		}
		if err := g.coerce(got, *typ.elem, spec.payload); err != nil {
			return 0, 0, 0, err
		}
		g.box(*typ.elem)
	} else if err := g.emitArmRef(spec.payload, false); err != nil {
		return 0, 0, 0, err
	}
	payload := g.storeAwaitObject("java/lang/Object")
	if spec.callback != nil {
		if err := g.emitAwaitCallback(spec); err != nil {
			return 0, 0, 0, err
		}
	} else {
		g.a.aconstNull()
		g.a.checkcast(awaitFunctionClass)
	}
	callback := g.storeAwaitObject(awaitFunctionClass)
	return carrier, payload, callback, nil
}

func (g *gen) storeAwaitObject(class string) int {
	slot := g.totalSlots
	g.totalSlots++
	g.a.growLocals(g.totalSlots)
	g.a.astore(slot, class)
	return slot
}
