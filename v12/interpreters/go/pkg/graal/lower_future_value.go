package graal

// A task returning !T already carries the language result representation.
// Observing it must not introduce another layer of result wrapping.
func futureValueType(payload valType) valType {
	if payload.kind == kindResult {
		return payload
	}
	return outcomeType(kindResult, payload)
}

func (g *gen) emitFutureValue(payload valType) (valType, error) {
	observed := futuresClass + "$Observed"
	g.a.invoke(0xb8, futuresClass, "observe", "(L"+futureClass+";)L"+observed+";", false)
	g.a.astore(g.scratchObj, "java/lang/Object")
	prefix := append([]vinfo(nil), g.a.stack...)
	failed, done := g.fresh("future_observed_error"), g.fresh("future_observed")
	g.a.aload(g.scratchObj)
	g.a.checkcast(observed)
	g.a.getfield(observed, "ok", "Z")
	g.a.ifBranch(0x99, failed)
	g.a.aload(g.scratchObj)
	g.a.checkcast(observed)
	g.a.getfield(observed, "value", "Ljava/lang/Object;")
	if err := g.decodeFuturePayload(payload, nil); err != nil {
		return valType{}, err
	}
	if payload.kind != kindResult {
		if implementsErrorType(payload, g.structs) {
			if extendsError(payload) {
				g.emitErrorOfView()
			}
			g.packFailure()
		} else {
			g.packSuccess(payload)
		}
	}
	result := append([]vinfo(nil), g.a.stack...)
	g.a.gotoLabel(done)
	g.a.setStack(prefix)
	g.a.label(failed)
	g.a.aload(g.scratchObj)
	g.a.checkcast(observed)
	g.a.getfield(observed, "error", "Ljava/lang/String;")
	g.a.astore(g.scratchRef, "java/lang/String")
	g.a.newObject(futureErrorClass)
	g.a.dup()
	g.a.invoke(0xb7, futureErrorClass, "<init>", "()V", true)
	g.a.dup()
	g.a.aload(g.scratchRef)
	g.a.putfield(futureErrorClass, "details", "Ljava/lang/String;")
	g.packFailure()
	g.a.setStack(result)
	g.a.label(done)
	return futureValueType(payload), nil
}
