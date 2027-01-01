package graal

const dynArgumentMismatchClass = "able/prog/Dyn$ArgumentMismatch"

// Linking failures are Able Errors at the explicit dynamic call boundary.
// Argument evaluation remains outside the handler; successful calls retain a
// primitive invokedynamic descriptor with no argument array or reflection.
func (g *gen) emitDynamicInvocation(binding dynBinding, descriptor string) {
	g.emitDynamicConsumer(binding, descriptor, "call")
}

func (g *gen) emitDynamicConsumer(binding dynBinding, descriptor, mode string, request ...string) {
	start, end := g.fresh("dynamic_call"), g.fresh("dynamic_called")
	failed, done := g.fresh("dynamic_failed"), g.fresh("dynamic_done")
	mismatched := g.fresh("dynamic_mismatch")
	g.a.label(start)
	g.a.invokeDynamicIndex(g.a.pool.dynamicConsumerIndex(binding.pkg, binding.method, descriptor, mode, request...), descriptor)
	g.raiseLinkFailures(start, end, failed, done, mismatched)
}

// raiseLinkFailures ends a dynamic use between start and here.
func (g *gen) raiseLinkFailures(start, end, failed, done, mismatched string) {
	g.a.label(end)
	result := append([]vinfo(nil), g.a.stack...)
	g.a.gotoLabel(done)
	// An argument that does not fit its parameter raises MatchError (spec 5.1).
	g.a.setStack([]vinfo{{kind: vtObject, class: dynArgumentMismatchClass}})
	g.a.label(mismatched)
	g.a.invoke(0xb6, "java/lang/Throwable", "getMessage", "()Ljava/lang/String;", true)
	g.emitMatchRaise()
	g.a.setStack([]vinfo{{kind: vtObject, class: "java/lang/IllegalStateException"}})
	g.a.label(failed)
	g.a.invoke(0xb6, "java/lang/Throwable", "getMessage", "()Ljava/lang/String;", true)
	g.emitDynMessageError()
	g.wrapRaised()
	g.a.handlers = append(g.a.handlers,
		exRange{start: start, end: end, handler: mismatched, catch: dynArgumentMismatchClass},
		exRange{start: start, end: end, handler: failed, catch: "java/lang/IllegalStateException"})
	g.a.setStack(result)
	g.a.label(done)
}
