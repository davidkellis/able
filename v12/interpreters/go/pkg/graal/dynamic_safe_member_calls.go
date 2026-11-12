package graal

// An open receiver carries its actual nil alternative at runtime. Keep this
// check before field lookup and argument effects, then reuse the ordinary call.
func (g *gen) emitOpenSafeMemberCall(plan *safeMemberCallPlan) (valType, error) {
	prefix := append([]vinfo(nil), g.a.stack...)
	leave := g.safeMemberReceiverScope(plan.member)
	value, err := g.emitExpectedRaw(plan.member.Object, fieldValueType())
	leave()
	if err != nil {
		return valType{}, err
	}
	if err := g.emitSemanticValue(value); err != nil {
		return valType{}, err
	}
	if g.openMemberCalls[plan.expr] == nil {
		name, err := g.openFieldName(plan.member)
		if err != nil {
			return valType{}, err
		}
		g.a.ldcString(name)
		g.a.invoke(0xb6, fieldValueClass, "memberReceiver", "(Ljava/lang/String;)"+fieldValueType().descriptor(), true)
	}
	g.store(plan.receiver.slot, fieldValueType())
	locals := append([]vinfo(nil), g.a.locals...)
	present, done := g.fresh("open_safe_present"), g.fresh("open_safe_done")
	g.load(plan.receiver.slot, fieldValueType())
	g.a.getfield(fieldValueClass, "kind", "I")
	g.a.iconst(fieldValueKind(nilType()))
	g.a.ifIcmp(0xa0, present)
	emitNilFieldValue(g.a)
	g.a.gotoLabel(done)
	g.a.setStack(prefix)
	g.a.label(present)
	leave = g.safeMemberCallScope(plan)
	value, err = g.emitTransferExpr(plan.expr)
	leave()
	if err != nil {
		return valType{}, err
	}
	if value.kind != kindNever {
		if err := g.emitSemanticValue(value); err != nil {
			return valType{}, err
		}
		g.a.invoke(0xb6, fieldValueClass, "asOutcome", "()"+fieldValueType().descriptor(), true)
		g.a.gotoLabel(done)
	}
	g.a.locals = locals
	g.a.setStack(append(prefix, fieldValueType().vinfo()))
	g.a.label(done)
	return dynamicValueType(), nil
}
