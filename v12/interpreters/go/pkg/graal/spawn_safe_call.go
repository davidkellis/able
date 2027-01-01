package graal

import "able/interpreter-go/pkg/ast"

type safeSpawnCallPlan struct {
	member *safeMemberCallPlan
	expr   *ast.SpawnExpression
	sig    *fnSig
	result valType
	nil    binding
	source binding
}

// Safe navigation owns only the caller's receiver branch. The present branch
// uses ordinary spawn preparation; its selected body alone runs in the task.
func (g *gen) safeSpawnFunction(call *ast.FunctionCall) (*fnSig, bool, error) {
	member, err := g.safeMemberCall(call)
	if member == nil || err != nil {
		return nil, member != nil, err
	}
	if member.open {
		if g.ownsPlaceholder(call) {
			sig, err := g.safeSpawnPlaceholder(member)
			return sig, true, err
		}
		defer g.safeMemberCallScope(member)()
		expr := &ast.SpawnExpression{Expression: member.expr}
		sig, err := g.spawnFunction(expr)
		if err != nil {
			return nil, true, err
		}
		return safeSpawnSignature(member, expr, sig, dynamicValueType()), true, nil
	}
	if containsPlaceholder(call) {
		// A callable parameter can own a smaller shorthand expression. Let the
		// ordinary target matcher supply that context before owning the call.
		leave := g.safeMemberCallScope(member)
		plan, matchErr := g.spawnedCallTarget(member.expr.(*ast.FunctionCall))
		leave()
		if matchErr == nil && plan != nil {
			sig := capturedSpawnSignature(plan)
			expr := &ast.SpawnExpression{Expression: member.expr}
			g.noteSpawnFn(expr, sig)
			result := valueType(sig.ret)
			if result.kind != kindOption {
				result = outcomeType(kindOption, result)
			}
			return safeSpawnSignature(member, expr, sig, result), true, nil
		}
	}
	if g.ownsPlaceholder(call) {
		sig, err := g.safeSpawnPlaceholder(member)
		if sig != nil || err != nil {
			return sig, true, err
		}
	}
	result, err := g.safeMemberCallType(member)
	if err != nil {
		return nil, true, err
	}
	defer g.safeMemberCallScope(member)()
	call, _ = member.expr.(*ast.FunctionCall)
	if applied, ok := g.applied(call).(*ast.FunctionCall); ok {
		call = applied
	}
	expr := &ast.SpawnExpression{Expression: call}
	sig, err := g.spawnFunction(expr)
	if err != nil {
		return nil, true, err
	}
	return safeSpawnSignature(member, expr, sig, result), true, nil
}

func safeSpawnSignature(member *safeMemberCallPlan, expr *ast.SpawnExpression, sig *fnSig, result valType) *fnSig {
	result = canonicalOutcome(result)
	plan := &safeSpawnCallPlan{member: member, expr: expr, sig: sig, result: result}
	return &fnSig{name: "$spawn_safe", ret: result, spawnSafe: plan}
}

// An owned placeholder constructs a function. Its safe receiver and arguments
// belong to that function's eventual invocation, including its nil branch.
func (g *gen) safeSpawnPlaceholder(member *safeMemberCallPlan) (*fnSig, error) {
	leave := g.safeMemberCallScope(member)
	lambda, owned, err := g.placeholderLambda(member.expr)
	if !owned || err != nil {
		leave()
		return nil, err
	}
	typ, err := g.lambdaType(lambda)
	leave()
	if err != nil {
		return nil, err
	}
	ret := functionShape(typ).ret
	if ret.kind != kindOption {
		ret = outcomeType(kindOption, valueType(ret))
	}
	result, ok := typeExprOf(canonicalOutcome(ret))
	if !ok {
		return nil, g.fail(member.member, "safe placeholder result is not lowered yet")
	}
	body := *lambda.Body.(*ast.FunctionCall)
	access := *body.Callee.(*ast.MemberAccessExpression)
	access.Object, access.Safe = rewritePlaceholder(member.member.Object), true
	body.Callee = &access
	lambda.Body, lambda.ReturnType = &body, result
	typ, err = g.lambdaType(lambda)
	if err != nil {
		return nil, err
	}
	return capturedSpawnResult(lambda, typ), nil
}

func (g *gen) scanSafeSpawnCall(plan *safeSpawnCallPlan) error {
	member := plan.member
	if !member.scanned {
		leave := g.safeMemberReceiverScope(member.member)
		err := g.scanExpr(member.member.Object)
		leave()
		if err != nil {
			return err
		}
		member.receiver = g.allocSlot(member.receiver.typ)
		plan.nil = g.allocSlot(plan.result)
		if member.optional {
			plan.source = g.allocSlot(member.source)
		}
		member.scanned = true
	}
	defer g.safeMemberCallScope(member)()
	return g.scanSpawnCall(plan.expr, plan.sig)
}

func (g *gen) emitSafeSpawnCall(plan *safeSpawnCallPlan) error {
	member := plan.member
	if member.open {
		return g.emitOpenSafeSpawnCall(plan)
	}
	prefix := append([]vinfo(nil), g.a.stack...)
	leave := g.safeMemberReceiverScope(member.member)
	value, err := g.emitExpr(member.member.Object)
	leave()
	if err != nil {
		return err
	}
	if err := g.coerce(value, member.source, member.member.Object); err != nil {
		return err
	}
	done := ""
	var locals []vinfo
	if member.optional {
		saved := plan.source
		g.store(saved.slot, member.source)
		locals = append([]vinfo(nil), g.a.locals...)
		present := g.fresh("spawn_safe_present")
		done = g.fresh("spawn_safe_done")
		g.load(saved.slot, saved.typ)
		g.a.getfield(outcomeClass, "ok", "Z")
		g.a.ifBranch(0x9a, present)
		if plan.result.kind == kindResult {
			g.a.aconstNull()
			g.a.checkcast("java/lang/Object")
			if err := g.coerce(nilType(), plan.result, member.member); err != nil {
				return err
			}
		} else {
			g.makeNil(plan.result)
		}
		g.store(plan.nil.slot, plan.nil.typ)
		if err := g.launchSpawn(spawnSite{result: true, inline: true, argc: 1,
			params: []valType{plan.result}, argSlots: []int{plan.nil.slot}, ret: plan.result}); err != nil {
			return err
		}
		g.a.gotoLabel(done)
		g.a.setStack(prefix)
		g.a.locals = append([]vinfo(nil), locals...)
		g.a.label(present)
		g.load(saved.slot, saved.typ)
		g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
		g.unbox(member.receiver.typ)
	}
	g.store(member.receiver.slot, member.receiver.typ)
	leave = g.safeMemberCallScope(member)
	err = g.emitPreparedSpawnCall(plan.expr, plan.sig, plan.result)
	leave()
	if err != nil && !(member.optional && err == transferredOperand) {
		return err
	}
	if member.optional {
		if err == nil {
			g.a.gotoLabel(done)
		}
		g.a.locals = locals
		g.a.setStack(append(prefix, futureType(plan.result).vinfo()))
		g.a.label(done)
	}
	return nil
}
