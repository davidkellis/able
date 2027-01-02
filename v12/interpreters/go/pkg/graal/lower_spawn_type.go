package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) spawnType(expr *ast.SpawnExpression) (valType, error) {
	sig, err := g.spawnFunction(expr)
	if err != nil {
		return valType{}, err
	}
	ret, err := g.functionReturn(sig)
	return futureType(ret), err
}

// spawnBlockName names the function a spawn block compiles to.
const spawnBlockName = "$spawn"

func (g *gen) spawnFunction(expr *ast.SpawnExpression) (*fnSig, error) {
	if expr == nil || expr.Expression == nil {
		return nil, g.fail(expr, "spawn needs a body")
	}
	if g.spawnFns == nil {
		g.spawnFns, g.spawnOrder = map[*ast.SpawnExpression]*fnSig{}, map[*ast.SpawnExpression]int{}
	}
	if sig := g.spawnFns[expr]; sig != nil {
		g.contextualSpawnBlockResult(expr, sig)
		g.contextualDynamicSpawnResult(sig)
		return sig, nil
	}
	if block, ok := expr.Expression.(*ast.BlockExpression); ok {
		def := &ast.FunctionDefinition{ID: ast.ID(spawnBlockName), Body: block}
		sig := &fnSig{name: spawnBlockName, fn: def, inferReturn: true, dynImports: g.capturedDynImports(),
			home: g.fn.home, self: g.fn.self, subst: g.subst, defaultIface: g.fn.defaultIface, defaultOwner: g.fn.defaultOwner}
		for _, name := range blockFree(block) {
			if b, ok := g.lookupBinding(name); ok && b.slot >= 0 {
				sig.captureNames = append(sig.captureNames, name)
				sig.captureTypes = append(sig.captureTypes, b.typ)
				if missing := g.undefinedSlots[b.slot]; missing != "" {
					if sig.undefinedCaptures == nil {
						sig.undefinedCaptures = map[string]string{}
					}
					sig.undefinedCaptures[name] = missing
				}
			}
		}
		g.noteSpawnFn(expr, sig)
		if _, err := g.functionReturn(sig); err != nil {
			delete(g.spawnFns, expr)
			return nil, err
		}
		g.contextualSpawnBlockResult(expr, sig)
		return sig, nil
	}
	call, ok := expr.Expression.(*ast.FunctionCall)
	if !ok {
		return nil, g.fail(expr, "spawn needs a function call or block")
	}
	previous, hinted := g.hint, g.hinted
	var expected *valType
	if hinted && previous.kind == kindFuture && previous.elem != nil {
		g.hint = *previous.elem
		expected = previous.elem
	}
	defer func() { g.hint, g.hinted = previous, hinted }()
	if sig, found, err := g.safeSpawnFunction(call); found || err != nil {
		if err == nil {
			g.noteSpawnFn(expr, sig)
		}
		return sig, err
	}
	if plan, err := g.prepareUsingMethodCall(call); plan != nil || err != nil {
		if err != nil {
			return nil, err
		}
		target := &partialPlan{sig: plan.sig, ret: plan.sig.ret}
		target.captureArguments(plan.sig.params, plan.call.Arguments)
		sig := capturedSpawnSignature(target)
		g.noteSpawnFn(expr, sig)
		return sig, nil
	}
	if typ, owned, err := g.placeholderType(call); owned || err != nil {
		if err != nil {
			return nil, err
		}
		sig := capturedSpawnResult(call, typ)
		g.noteSpawnFn(expr, sig)
		return sig, nil
	}
	if binding, found := g.dynFunctionBinding(call.Callee); found {
		sig := g.dynamicSpawnFunction(call, binding, expected)
		g.noteSpawnFn(expr, sig)
		return sig, nil
	}
	if sig, err := g.spawnedKernelCall(call); sig != nil || err != nil {
		if err == nil {
			g.noteSpawnFn(expr, sig)
		}
		return sig, err
	}
	if g.openCallableValue(call) {
		if member, err := g.openMemberCall(call); member != nil || err != nil {
			if err != nil {
				return nil, err
			}
			sig, err := g.openMemberSpawnFunction(member, expected)
			if err == nil {
				g.noteSpawnFn(expr, sig)
			}
			return sig, err
		}
		sig := openSpawnSignature(call)
		if expected != nil {
			sig.ret = valueType(*expected)
		}
		g.noteSpawnFn(expr, sig)
		return sig, nil
	}
	if fn := g.localDynamicFunction(call.Callee); fn != nil && len(call.TypeArguments) == 0 {
		args := completeCallArguments(fn.params, call.Arguments)
		if len(args) < len(fn.params) {
			// Let the ordinary live call construct the producer's partial.
			typ := funcType(fn.params[len(args):], valueType(fn.ret))
			sig := capturedSpawnResult(call, typ)
			g.noteSpawnFn(expr, sig)
			return sig, nil
		}
	}
	if plan, err := g.partialValue(call); plan != nil || err != nil {
		if err != nil {
			return nil, err
		}
		if !plan.invoke && plan.typ.kind == kindFunc {
			sig := capturedSpawnResult(call, plan.typ)
			g.noteSpawnFn(expr, sig)
			return sig, nil
		}
	}
	var sig *fnSig
	if _, specialized, found, err := g.genericLambdaCall(call); found {
		if err != nil {
			return nil, err
		}
		callee := funcType(specialized.params, specialized.ret)
		sig = &fnSig{name: "$spawn_callable", params: append([]valType{callee}, specialized.params...), ret: specialized.ret,
			desc: methodDesc(specialized.params, specialized.ret), spawnCallable: &callee}
	}
	if id, ok := call.Callee.(*ast.Identifier); ok && sig == nil {
		if _, bound := g.lookupBinding(id.Name); !bound {
			var err error
			sig, _, err = g.namedFunction(g.fns[id.Name], g.generics[id.Name], call)
			if err != nil {
				return nil, err
			}
			if sig == nil {
				resolved, _, err := g.methodFunctionSig(activeGlobals, id.Name, call)
				if err != nil {
					return nil, err
				}
				sig = resolved
			}
		}
	}
	if sig == nil {
		plan, err := g.spawnedCallTarget(call)
		if err != nil {
			return nil, err
		}
		if plan != nil {
			sig = capturedSpawnSignature(plan)
		}
	}
	if sig == nil {
		resolved, _, found, err := g.packageFunction(call)
		if err != nil {
			return nil, err
		}
		if found {
			sig = resolved
		}
	}
	if sig == nil {
		callee, err := g.inferType(call.Callee)
		if err != nil {
			return nil, err
		}
		shape, ok := knownFunctionShape(callee)
		if callee.kind != kindFunc || !ok {
			return nil, g.fail(call, "spawn target is not callable")
		}
		sig = &fnSig{name: "$spawn_callable", params: append([]valType{callee}, shape.params...), ret: shape.ret, desc: methodDesc(shape.params, shape.ret), spawnCallable: &callee}
	}
	g.noteSpawnFn(expr, sig)
	return sig, nil
}
