package graal

import "able/interpreter-go/pkg/ast"

// Resolve a spawned call using the ordinary callable pool. Captures stay in
// caller evaluation order; the task only invokes the already selected target.
func (g *gen) spawnedCallTarget(call *ast.FunctionCall) (*partialPlan, error) {
	if sig, found, err := g.explicitImplementationFunction(call.Callee, call.Arguments, call.TypeArguments); found || err != nil {
		if err != nil {
			return nil, err
		}
		if _, err := g.functionReturn(sig); err != nil {
			return nil, err
		}
		args := completeCallArguments(sig.params, call.Arguments)
		if len(args) != len(sig.params) {
			return nil, g.fail(call, "spawn target needs complete arguments")
		}
		plan := &partialPlan{sig: sig, ret: sig.ret}
		plan.captureArguments(sig.params, args)
		return plan, nil
	}
	if mem, ok := call.Callee.(*ast.MemberAccessExpression); ok && !mem.Safe {
		if field, found, err := g.packageGlobal(mem); found || err != nil {
			if err != nil {
				return nil, err
			}
			if view := g.dynamicCallableType(field.typ); view.kind == kindFunc {
				return g.spawnedFunctionValue(call, view)
			}
			return g.spawnedApplyTarget(call, field.typ)
		}
		if plan, found, err := g.spawnedStaticTarget(mem, call); found || err != nil {
			return plan, err
		}
		value, err := g.inferMemberReceiver(mem, call)
		if err != nil {
			return nil, nil // Preserve namespace and ordinary callable diagnostics.
		}
		if field, found := g.callableValueField(value, mem); found {
			view := g.fieldCallableType(value, mem, field)
			if view.kind == kindFunc {
				return g.spawnedFunctionValue(call, view)
			}
			if plan, err := g.spawnedApplyTarget(call, field); plan != nil || err != nil {
				return plan, err
			}
		}
		name, named := mem.Member.(*ast.Identifier)
		if !named {
			return nil, nil
		}
		candidate, found, err := g.memberCallable(value, name.Name, call.Arguments, call.TypeArguments, mem)
		if err != nil || !found {
			return nil, err
		}
		plan := &partialPlan{member: candidate, receiver: value, ret: candidate.ret,
			captures: []partialCapture{{expr: mem.Object, typ: candidate.params[0]}}}
		if candidate.closure != nil {
			plan.member = nil
			plan.function = funcType(candidate.params, candidate.ret)
			plan.calleeIndex = 1
			plan.captures = append(plan.captures, partialCapture{expr: ast.ID(candidate.closure.name), typ: plan.function})
		}
		plan.captureArguments(candidate.params[1:], candidate.arguments)
		return plan, nil
	}
	value, err := g.inferHandleType(call.Callee)
	if err != nil || value.kind == kindFunc || value.kind == kindPolyFunc {
		return nil, nil
	}
	return g.spawnedApplyTarget(call, value)
}

func (g *gen) spawnedApplyTarget(call *ast.FunctionCall, value valType) (*partialPlan, error) {
	plan, err := g.applyCall(call, value)
	if err != nil || plan == nil {
		return nil, err
	}
	if !plan.invoke {
		return nil, g.fail(call, "spawn target needs complete arguments")
	}
	return plan, nil
}

func (g *gen) spawnedFunctionValue(call *ast.FunctionCall, value valType) (*partialPlan, error) {
	shape := functionShape(value)
	args := completeCallArguments(shape.params, call.Arguments)
	if len(call.TypeArguments) != 0 || len(args) != len(shape.params) {
		return nil, g.fail(call, "spawn callable has no matching signature")
	}
	plan := &partialPlan{function: value, ret: shape.ret,
		captures: []partialCapture{{expr: call.Callee, typ: value}}}
	plan.captureArguments(shape.params, args)
	return plan, nil
}

func capturedSpawnSignature(plan *partialPlan) *fnSig {
	params := make([]valType, len(plan.captures))
	for i, capture := range plan.captures {
		params[i] = capture.typ
	}
	return &fnSig{name: "$spawn_call", params: params, ret: plan.ret,
		desc: methodDesc(params, plan.ret), spawnTarget: plan}
}

// A partial call constructs a callable; its target body runs only when that
// callable is invoked. Preserve ordinary construction and transport its result.
func capturedSpawnResult(expr ast.Expression, typ valType) *fnSig {
	return &fnSig{name: "$spawn_result", params: []valType{typ}, ret: typ,
		spawnResult: expr, desc: methodDesc([]valType{typ}, typ)}
}

func spawnCallArguments(call *ast.FunctionCall, sig *fnSig) []ast.Expression {
	if sig.spawnResult != nil {
		return []ast.Expression{sig.spawnResult}
	}
	if sig.spawnTarget != nil {
		args := make([]ast.Expression, len(sig.spawnTarget.captures))
		for i, capture := range sig.spawnTarget.captures {
			args[i] = capture.expr
		}
		return args
	}
	arguments := call.Arguments
	if sig.spawnCallable != nil || sig.spawnOpen {
		arguments = append([]ast.Expression{call.Callee}, arguments...)
	}
	return completeCallArguments(sig.params, arguments)
}

func (g *gen) scanSpawnCall(expr *ast.SpawnExpression, sig *fnSig) error {
	if sig.spawnDynamic != nil {
		for _, argument := range expr.Expression.(*ast.FunctionCall).Arguments {
			leave := g.withoutValueContext()
			err := g.scanExpr(argument)
			leave()
			if err != nil {
				return err
			}
		}
		return nil
	}
	if sig.spawnOpenMember != nil {
		return g.scanOpenMemberSpawn(sig.spawnOpenMember)
	}
	if sig.spawnSafe != nil {
		return g.scanSafeSpawnCall(sig.spawnSafe)
	}
	if _, block := expr.Expression.(*ast.BlockExpression); block {
		return nil
	}
	call := expr.Expression.(*ast.FunctionCall)
	if sig.spawnTarget == nil && sig.spawnCallable == nil && sig.spawnResult == nil && !sig.spawnOpen {
		return g.scanExpr(call)
	}
	args := spawnCallArguments(call, sig)
	if len(args) != len(sig.params) {
		return g.fail(call, "spawn target needs complete arguments")
	}
	for i, argument := range args {
		previous, hinted := g.hint, g.hinted
		g.hint, g.hinted = sig.params[i], true
		err := g.noteExpectedLambda(argument, sig.params[i])
		if err == nil {
			err = g.scanExpr(argument)
		}
		g.hint, g.hinted = previous, hinted
		if err != nil {
			return err
		}
	}
	return nil
}

func (g *gen) spawnedStaticTarget(mem *ast.MemberAccessExpression, call *ast.FunctionCall) (*partialPlan, bool, error) {
	owner, ok := mem.Object.(*ast.Identifier)
	name, named := mem.Member.(*ast.Identifier)
	if !ok || !named {
		return nil, false, nil
	}
	if bound, exists := g.lookupBinding(owner.Name); exists && bound.typ.kind != kindDefinition {
		return nil, false, nil
	}
	resolve := []func() (*fnSig, bool, error){
		func() (*fnSig, bool, error) {
			if g.boundStatic(mem) {
				return nil, false, nil
			}
			return g.declaredStaticTarget(owner.Name, name.Name, call.Arguments, call.TypeArguments)
		},
		func() (*fnSig, bool, error) {
			return g.staticInterfaceImpl(owner.Name, name.Name, call.Arguments, call.TypeArguments, mem)
		},
		func() (*fnSig, bool, error) {
			return g.staticMethodTarget(owner.Name, name.Name, call.Arguments, call.TypeArguments)
		},
	}
	for _, selectTarget := range resolve {
		sig, found, err := selectTarget()
		if !found || err != nil || sig == nil {
			if err != nil {
				return nil, found, err
			}
			continue
		}
		if _, err := g.functionReturn(sig); err != nil {
			return nil, true, err
		}
		args := completeCallArguments(sig.params, call.Arguments)
		if len(args) != len(sig.params) {
			return nil, true, g.fail(call, "spawn target needs complete arguments")
		}
		plan := &partialPlan{sig: sig, ret: sig.ret}
		plan.captureArguments(sig.params, args)
		return plan, true, nil
	}
	return nil, false, nil
}
