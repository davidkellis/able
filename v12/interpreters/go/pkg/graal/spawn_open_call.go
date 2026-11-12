package graal

import "able/interpreter-go/pkg/ast"

func openSpawnSignature(call *ast.FunctionCall) *fnSig {
	params := make([]valType, len(call.Arguments)+1)
	for i := range params {
		params[i] = fieldValueType()
	}
	return &fnSig{name: "$spawn_open", params: params, ret: dynamicValueType(), spawnOpen: true}
}

// Producers prepare native captures and conversions before task submission.
// The task invokes only the resulting thunk, retaining the ordinary executor.
func (g *gen) emitOpenSpawn(expr *ast.SpawnExpression, sig *fnSig) error {
	call := expr.Expression.(*ast.FunctionCall)
	arguments := spawnCallArguments(call, sig)
	var types []valType
	for i, argument := range arguments {
		leave := g.withoutValueContext()
		carrier, semantic, err := g.emitDynamicArgumentShape(argument, fieldValueType())
		if err == nil {
			err = g.emitSemanticValue(carrier)
		}
		leave()
		if err != nil {
			return err
		}
		if i == 0 {
			if _, err := g.emitKernelOperation(func() (valType, error) {
				g.a.invoke(0xb8, "able/prog/DynReferences", "captureForSpawn", "("+fieldValueType().descriptor()+")"+fieldValueType().descriptor(), false)
				return fieldValueType(), nil
			}); err != nil {
				return err
			}
		} else {
			types = append(types, semantic)
		}
		g.store(g.spawnArgs[expr][i].slot, fieldValueType())
	}
	leave := g.withoutValueContext()
	g.hint, g.hinted = sig.ret, sig.ret.kind != kindFieldValue
	request, err := g.openCallableRequest(call, types, false)
	leave()
	if err != nil {
		return err
	}
	for _, argument := range g.spawnArgs[expr] {
		g.load(argument.slot, argument.typ)
	}
	callable := valType{kind: kindInterface, class: "java/util/concurrent/Callable"}
	if _, err := g.emitKernelOperation(func() (valType, error) {
		desc := methodDesc(sig.params, callable)
		g.a.invokeDynamicIndex(g.a.pool.openSpawnIndex(desc, openCallableContext{request, len(call.TypeArguments) != 0}), desc)
		return callable, nil
	}); err != nil {
		return err
	}
	if sig.ret.kind != kindFieldValue {
		if err := g.wrapDynamicSpawnResult(sig.ret); err != nil {
			return err
		}
	}
	g.a.invoke(0xb8, futuresClass, "start", "(Ljava/util/concurrent/Callable;)L"+futureClass+";", false)
	return nil
}
