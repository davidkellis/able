package graal

// returnTaskResult returns the value on the stack, a task's result, from the
// call method of its body. A result that is an Error is handed over together
// with that Error: nobody may ever ask for it, as for one that the body raises
// (spec 12.2.5).
func (g *gen) returnTaskResult(payload valType) error {
	onError := failureRule{onError: true}
	finish := func() error {
		storage := futurePayloadABI(payload)
		if err := g.convertBoundaryValue(payload, storage, nil); err != nil {
			return err
		}
		g.box(storage)
		return nil
	}
	if !g.failsUnder(onError, payload) {
		if err := finish(); err != nil {
			return err
		}
		g.a.areturn()
		return nil
	}
	g.nextSlot = max(g.nextSlot, len(g.a.locals), g.scratchObj+1)
	value := g.allocSlot(payload)
	g.store(value.slot, payload)
	plain := g.fresh("task_result")
	base := append([]vinfo(nil), g.a.stack...)
	g.load(value.slot, payload)
	err := g.dispatchAlternatives(payload, onError, func(valType) bool { return true }, func(other valType) error {
		g.discard(other)
		g.a.gotoLabel(plain)
		return nil
	}, func(failed valType) error {
		g.newRaised()
		g.load(value.slot, payload)
		if err := finish(); err != nil {
			return err
		}
		g.a.swap()
		g.a.invoke(0xb8, futuresClass, "returned", "(Ljava/lang/Object;Ljava/lang/Throwable;)Ljava/lang/Object;", false)
		g.a.areturn()
		return nil
	})
	if err != nil {
		return err
	}
	g.a.setStack(base)
	g.a.label(plain)
	g.load(value.slot, payload)
	if err := finish(); err != nil {
		return err
	}
	g.a.areturn()
	return nil
}
