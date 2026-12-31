package graal

import "able/interpreter-go/pkg/ast"

type openMemberSpawnPlan struct {
	member   *openMemberCallPlan
	fallback *ast.SpawnExpression
	sig      *fnSig
	field    *ast.SpawnExpression
	fieldSig *fnSig
	name     string
	callee   binding
}

// Use ordinary field-first resolution, but prepare either selected call in the
// caller. Both tasks transport semantic results, including nested Future handles.
func (g *gen) openMemberSpawnFunction(member *openMemberCallPlan, expected *valType) (*fnSig, error) {
	plan := &openMemberSpawnPlan{member: member,
		fallback: &ast.SpawnExpression{Expression: member.fallback},
		name:     "$" + g.fresh("spawn_member_field"), callee: binding{typ: fieldValueType()}}
	var err error
	if member.hasFallback && !member.scoped {
		leave := g.openMemberCallScope(member)
		plan.sig, err = g.spawnFunction(plan.fallback)
		leave()
		if err != nil {
			return nil, err
		}
	}
	for _, variant := range member.variants {
		if variant.failure != nil {
			continue
		}
		variant.spawn = &ast.SpawnExpression{Expression: variant.fallback}
		leave := g.closedMemberScope(member, variant)
		variant.sig, err = g.spawnFunction(variant.spawn)
		leave()
		if err != nil {
			return nil, err
		}
	}
	call := *member.call
	call.Callee = ast.ID(plan.name)
	plan.field = &ast.SpawnExpression{Expression: &call}
	plan.fieldSig = openSpawnSignature(&call)
	if plan.sig == nil {
		plan.sig = plan.fieldSig
	}
	g.noteSpawnFn(plan.field, plan.fieldSig)
	result := &fnSig{name: "$spawn_open_member", ret: dynamicValueType(), spawnOpenMember: plan}
	if expected != nil {
		applyOpenMemberSpawnContext(result, *expected)
	}
	return result, nil
}

func applyOpenMemberSpawnContext(sig *fnSig, expected valType) {
	plan := sig.spawnOpenMember
	if plan == nil || plan.sig.spawnDynamic == nil && !plan.sig.spawnOpen {
		return
	}
	want := valueType(expected)
	sig.ret, plan.sig.ret, plan.fieldSig.ret = want, want, want
}

func (g *gen) scanOpenMemberSpawn(plan *openMemberSpawnPlan) error {
	member := plan.member
	if !member.scanned {
		if err := g.scanExpr(member.member.Object); err != nil {
			return err
		}
		member.receiver = g.allocSlot(fieldValueType())
		member.scanned = true
	}
	plan.callee = g.allocSlot(fieldValueType())
	for _, variant := range member.variants {
		variant.receiver = g.allocSlot(variant.receiver.typ)
		leave := g.closedMemberScope(member, variant)
		var err error
		if variant.failure != nil {
			err = g.scanMemberFailureArguments(member)
		} else {
			err = g.scanSpawnCall(variant.spawn, variant.sig)
		}
		leave()
		if err != nil {
			return err
		}
	}
	if member.hasFallback && !member.scoped {
		leave := g.openMemberCallScope(member)
		err := g.scanSpawnCall(plan.fallback, plan.sig)
		leave()
		if err != nil {
			return err
		}
	}
	previous := g.overlay
	g.overlay = g.withOverlay(plan.name, plan.callee)
	defer func() { g.overlay = previous }()
	return g.scanSpawnCall(plan.field, plan.fieldSig)
}

func (g *gen) emitOpenMemberSpawn(plan *openMemberSpawnPlan) error {
	member := plan.member
	if err := g.emitBoundaryValue(member.member.Object); err != nil {
		return err
	}
	g.store(member.receiver.slot, member.receiver.typ)
	if _, err := g.emitKernelOperation(func() (valType, error) {
		g.load(member.receiver.slot, member.receiver.typ)
		g.a.ldcString(member.member.Member.(*ast.Identifier).Name)
		g.a.invoke(0xb8, "able/prog/OpenCalls", "calledField", methodDesc([]valType{fieldValueType(), stringType()}, fieldValueType()), false)
		return fieldValueType(), nil
	}); err != nil {
		return err
	}
	present, done := g.fresh("spawn_member_field"), g.fresh("spawn_member_done")
	locals := append([]vinfo(nil), g.a.locals...)
	g.a.dup()
	g.a.ifNonNull(present)
	g.a.popCat1()
	prefix := append([]vinfo(nil), g.a.stack...)
	produced := false
	for _, variant := range member.variants {
		next := g.fresh("spawn_member_closed_next")
		if err := g.emitClosedMemberGuard(member, variant, next); err != nil {
			return err
		}
		leave := g.closedMemberScope(member, variant)
		var err error
		if variant.failure != nil {
			_, err = g.emitMemberFailure(member, variant.failure)
			if err == nil {
				g.a.checkcast(futureClass) // The failure helper never returns.
			}
		} else {
			err = g.emitPreparedSpawnCall(variant.spawn, variant.sig, dynamicValueType())
		}
		leave()
		if err != nil && err != transferredOperand {
			return err
		}
		if err == nil {
			g.a.gotoLabel(done)
			produced = true
		}
		g.a.locals, g.a.stack = append([]vinfo(nil), locals...), append([]vinfo(nil), prefix...)
		g.a.label(next)
	}
	leave := g.openMemberCallScope(member)
	var err error
	if member.scoped {
		_, err = g.emitScopedMemberCall(member, plan.sig.ret)
		if err == nil && plan.sig.ret.kind != kindFieldValue {
			err = g.wrapDynamicSpawnResult(plan.sig.ret)
		}
		if err == nil {
			g.a.invoke(0xb8, futuresClass, "start", "(Ljava/util/concurrent/Callable;)L"+futureClass+";", false)
		}
	} else if !member.hasFallback {
		g.load(member.receiver.slot, fieldValueType())
		g.calledMember = member.member
		_, err = g.emitOpenFieldRead(member.member, fieldValueType())
	} else if plan.sig.spawnDynamic != nil {
		err = g.emitSpawnRef(plan.fallback)
	} else {
		err = g.emitPreparedSpawnCall(plan.fallback, plan.sig, dynamicValueType())
	}
	leave()
	if err != nil && err != transferredOperand {
		return err
	}
	if err == nil {
		if member.hasFallback || member.scoped {
			g.a.gotoLabel(done)
			produced = true
		} else {
			g.a.gotoLabel(present)
		}
	}
	g.a.locals = append([]vinfo(nil), locals...)
	g.a.setStack(append(prefix, fieldValueType().vinfo()))
	g.a.label(present)
	g.store(plan.callee.slot, plan.callee.typ)
	previous := g.overlay
	g.overlay = g.withOverlay(plan.name, plan.callee)
	err = g.emitOpenSpawn(plan.field, plan.fieldSig)
	g.overlay = previous
	if err != nil && err != transferredOperand {
		return err
	}
	if err == nil {
		g.a.gotoLabel(done)
		produced = true
	}
	g.a.locals = locals
	if !produced {
		g.a.setStack(prefix)
		return transferredOperand
	}
	g.a.setStack(append(prefix, futureType(dynamicValueType()).vinfo()))
	g.a.label(done)
	return nil
}
