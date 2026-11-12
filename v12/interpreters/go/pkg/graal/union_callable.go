package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) callableSignatureType(value valType) valType {
	value = g.dynamicCallableType(value)
	if signature, found, err := g.unionCallableSignature(value); found && err == nil {
		return signature
	}
	return value
}

// A common input contract permits one argument evaluation and typed calls in
// each arm. Return types retain their semantic alternatives, including widths.
func (g *gen) unionCallableSignature(value valType) (valType, bool, error) {
	if value.kind != kindUnion {
		return valType{}, false, nil
	}
	layout := unionValueLayout(value)
	if layout == nil || len(layout.variants) == 0 {
		return valType{}, false, nil
	}
	var params, returns []valType
	for index, variant := range layout.variants {
		if variant.kind != kindFunc || variant.elem == nil {
			return valType{}, false, nil
		}
		shape := functionShape(variant)
		if index == 0 {
			params = shape.params
		} else {
			if !sameParameterTypes(params, shape.params) {
				return valType{}, false, nil
			}
			for i, param := range params {
				if conflictingTypeEvidence(param, shape.params[i]) {
					return valType{}, false, nil
				}
			}
		}
		returns = append(returns, *variant.elem)
	}
	ret, err := g.unionOf(returns)
	if err != nil {
		return valType{}, false, err
	}
	return funcType(params, ret), true, nil
}

func (g *gen) emitUnionFuncCall(call *ast.FunctionCall, target valType) (valType, bool, error) {
	raw, err := g.inferType(call.Callee)
	if err != nil {
		return valType{}, false, err
	}
	view := g.dynamicCallableType(raw)
	if _, found, err := g.unionCallableSignature(view); !found || err != nil {
		return valType{}, false, err
	}
	got, err := g.emitExpr(call.Callee)
	if err != nil {
		return valType{}, true, err
	}
	callee := g.allocDynamicCallStage(got)
	g.store(callee.slot, got)
	shape := functionShape(target)
	args := completeCallArguments(shape.params, call.Arguments)
	staged := make([]binding, len(args))
	for i, arg := range args {
		want := shape.params[i]
		if err := g.noteExpectedLambda(arg, want); err != nil {
			return valType{}, true, err
		}
		got, err := g.emitExpectedRaw(arg, want)
		if err != nil {
			return valType{}, true, err
		}
		staged[i] = g.allocDynamicCallStage(got)
		g.store(staged[i].slot, got)
	}
	prefix := append([]vinfo(nil), g.a.stack...)
	g.load(callee.slot, raw)
	if err := g.coerce(raw, view, call.Callee); err != nil {
		return valType{}, true, err
	}
	layout := unionValueLayout(view)
	labels := make([]string, len(layout.variants))
	for i := range labels {
		labels[i] = g.fresh("union_call")
	}
	bad, done := g.fresh("union_call_invalid"), g.fresh("union_called")
	g.a.dup()
	g.a.getfield(view.class, "tag", "I")
	g.a.tableSwitch(labels, bad)
	for i, label := range labels {
		g.a.setStack(append(append([]vinfo(nil), prefix...), view.vinfo()))
		g.a.label(label)
		variant := g.loadUnionPayload(view, i)
		for index, arg := range staged {
			g.load(arg.slot, arg.typ)
			if err := g.coerce(arg.typ, shape.params[index], args[index]); err != nil {
				return valType{}, true, err
			}
		}
		if err := g.invokeFunctionValue(variant, call); err != nil {
			return valType{}, true, err
		}
		if err := g.coerce(*variant.elem, *target.elem, call); err != nil {
			return valType{}, true, err
		}
		g.a.gotoLabel(done)
	}
	g.a.setStack(append(append([]vinfo(nil), prefix...), view.vinfo()))
	g.a.label(bad)
	g.a.popCat1()
	emitStateThrow(g.a, "invalid union tag")
	g.a.setStack(append(prefix, target.elem.vinfo()))
	g.a.label(done)
	return *target.elem, true, nil
}
