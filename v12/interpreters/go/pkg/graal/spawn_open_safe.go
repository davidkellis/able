package graal

// Inspect nil before resolving a callable or evaluating arguments. A skipped
// safe call still returns a Future whose actual successful result is nil.
func (g *gen) emitOpenSafeSpawnCall(plan *safeSpawnCallPlan) error {
	member := plan.member
	prefix := append([]vinfo(nil), g.a.stack...)
	leave := g.safeMemberReceiverScope(member.member)
	err := g.emitBoundaryValue(member.member.Object)
	leave()
	if err != nil {
		return err
	}
	if g.openMemberCalls[member.expr] == nil {
		name, err := g.openFieldName(member.member)
		if err != nil {
			return err
		}
		g.a.ldcString(name)
		g.a.invoke(0xb6, fieldValueClass, "memberReceiver", "(Ljava/lang/String;)"+fieldValueType().descriptor(), true)
	}
	g.store(member.receiver.slot, member.receiver.typ)
	locals := append([]vinfo(nil), g.a.locals...)
	present, done := g.fresh("spawn_open_safe_present"), g.fresh("spawn_open_safe_done")
	g.load(member.receiver.slot, member.receiver.typ)
	g.a.getfield(fieldValueClass, "kind", "I")
	g.a.iconst(fieldValueKind(nilType()))
	g.a.ifIcmp(0xa0, present)
	emitNilFieldValue(g.a)
	g.store(plan.nil.slot, plan.nil.typ)
	if err := g.launchSpawn(spawnSite{result: true, inline: true, argc: 1,
		params: []valType{plan.result}, argSlots: []int{plan.nil.slot}, ret: plan.result}); err != nil {
		return err
	}
	g.a.gotoLabel(done)
	g.a.locals = append([]vinfo(nil), locals...)
	g.a.setStack(prefix)
	g.a.label(present)
	leave = g.safeMemberCallScope(member)
	err = g.emitSpawnRef(plan.expr)
	leave()
	if err != nil && err != transferredOperand {
		return err
	}
	if err == nil {
		g.a.gotoLabel(done)
	}
	g.a.locals = locals
	g.a.setStack(append(prefix, futureType(plan.result).vinfo()))
	g.a.label(done)
	return nil
}
