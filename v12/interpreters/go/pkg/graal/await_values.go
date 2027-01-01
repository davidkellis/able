package graal

// Arm expressions are evaluated before allocating the runtime wrapper. This
// preserves source order and keeps uninitialized JVM objects off branch frames.
func (g *gen) emitAwaitArmValues(spec awaitArmSpec) (int, int, int, error) {
	if err := g.emitArmRef(spec.carrier); err != nil {
		return 0, 0, 0, err
	}
	carrier := g.storeAwaitObject("java/lang/Object")
	if err := g.emitArmRef(spec.payload); err != nil {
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
