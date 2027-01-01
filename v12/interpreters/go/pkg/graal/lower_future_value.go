package graal

// A task returning !T already carries the language result representation.
// Observing it must not introduce another layer of result wrapping.
func futureValueType(payload valType) valType {
	if payload.kind == kindResult {
		return payload
	}
	return outcomeType(kindResult, payload)
}

const observedClass = futuresClass + "$Observed"

func (g *gen) emitFutureValue(payload valType) (valType, error) {
	g.a.invoke(0xb8, futuresClass, "observe", "(L"+futureClass+";)L"+observedClass+";", false)
	g.a.astore(g.scratchObj, "java/lang/Object")
	prefix := append([]vinfo(nil), g.a.stack...)
	failed, done := g.fresh("future_observed_error"), g.fresh("future_observed")
	g.a.aload(g.scratchObj)
	g.a.checkcast(observedClass)
	g.a.getfield(observedClass, "ok", "Z")
	g.a.ifBranch(0x99, failed)
	g.a.aload(g.scratchObj)
	g.a.checkcast(observedClass)
	g.a.getfield(observedClass, "value", "Ljava/lang/Object;")
	if err := g.decodeFuturePayload(payload, nil); err != nil {
		return valType{}, err
	}
	if payload.kind != kindResult {
		if isError(payload, g.structs) {
			if err := g.emitAsError(payload, nil); err != nil {
				return valType{}, err
			}
			g.makeFailure(futureValueType(payload))
		} else {
			g.makeSuccess(futureValueType(payload))
		}
	}
	result := append([]vinfo(nil), g.a.stack...)
	g.a.gotoLabel(done)
	g.a.setStack(prefix)
	g.a.label(failed)
	g.emitObservedError()
	g.makeFailure(futureValueType(payload))
	g.a.setStack(result)
	g.a.label(done)
	return futureValueType(payload), nil
}

// emitObservedError pushes the Error of the failed task observed in scratchObj:
// the one its body raised, or a FutureError when the future itself failed
// (cancellation, a host failure; spec §12.2.3).
func (g *gen) emitObservedError() {
	prefix := append([]vinfo(nil), g.a.stack...)
	joined := append(append([]vinfo(nil), prefix...), errorType().vinfo())
	done := g.fresh("future_error")
	branch := func(field, descriptor string, emit func()) {
		next := g.fresh("future_error_next")
		g.a.aload(g.scratchObj)
		g.a.checkcast(observedClass)
		g.a.getfield(observedClass, field, descriptor)
		g.a.ifNull(next)
		emit()
		g.a.setStack(joined)
		g.a.gotoLabel(done)
		g.a.setStack(prefix)
		g.a.label(next)
	}
	branch("raised", "Ljava/lang/Object;", func() {
		g.a.aload(g.scratchObj)
		g.a.checkcast(observedClass)
		g.a.getfield(observedClass, "raised", "Ljava/lang/Object;")
		g.a.checkcast(errorClass)
	})
	if g.languageErrorLayout("OverflowError") != nil {
		branch("overflow", "Ljava/lang/String;", func() {
			overflow := g.newArithmeticError("OverflowError")
			g.a.dup()
			g.a.aload(g.scratchObj)
			g.a.checkcast(observedClass)
			g.a.getfield(observedClass, "overflow", "Ljava/lang/String;")
			g.a.putfield(overflow.className, "operation", "Ljava/lang/String;")
		})
	}
	g.a.newObject(futureErrorClass)
	g.a.dup()
	g.a.invoke(0xb7, futureErrorClass, "<init>", "()V", true)
	g.a.dup()
	g.a.aload(g.scratchObj)
	g.a.checkcast(observedClass)
	g.a.getfield(observedClass, "error", "Ljava/lang/String;")
	g.a.putfield(futureErrorClass, "details", "Ljava/lang/String;")
	g.a.setStack(joined)
	g.a.label(done)
}
