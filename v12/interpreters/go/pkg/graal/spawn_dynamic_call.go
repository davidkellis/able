package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

const dynamicSpawnsClass = "able/prog/DynSpawns"

type dynamicSpawnPlan struct{ binding dynBinding }

func dynamicSpawnTargetType() valType {
	return valType{kind: kindInterface, class: dynamicSpawnsClass + "$Target"}
}

func (g *gen) dynamicSpawnFunction(call *ast.FunctionCall, binding dynBinding, expected *valType) *fnSig {
	params := make([]valType, len(call.Arguments)+1)
	params[0] = dynamicSpawnTargetType()
	for index := 1; index < len(params); index++ {
		params[index] = fieldValueType()
	}
	// A containing Array or other expression may leave its own hint active.
	// Only an expected Future supplies a payload contract for this spawn.
	ret := dynamicValueType()
	if local := g.localDynamicFunction(call.Callee); local != nil {
		arguments := completeCallArguments(local.params, call.Arguments)
		if len(arguments) < len(local.params) {
			ret = funcType(local.params[len(arguments):], valueType(local.ret))
		} else {
			ret = valueType(local.ret)
		}
	}
	if expected != nil {
		ret = valueType(*expected)
	}
	return &fnSig{name: "$spawn_dynamic", params: params, ret: ret,
		spawnDynamic: &dynamicSpawnPlan{binding: binding}}
}

func (g *gen) contextualDynamicSpawnResult(sig *fnSig) {
	if sig.spawnOpenMember != nil && g.hinted && g.hint.kind == kindFuture && g.hint.elem != nil {
		applyOpenMemberSpawnContext(sig, *g.hint.elem)
	}
	if (sig.spawnDynamic != nil || sig.spawnOpen) && sig.ret.kind == kindFieldValue && g.hinted && g.hint.kind == kindFuture && g.hint.elem != nil {
		sig.ret = valueType(*g.hint.elem)
	}
}

// Callee capture precedes argument effects. The producer prepares converted
// native fields only after all arguments, and the task invokes that snapshot.
func (g *gen) emitDynamicSpawn(expr *ast.SpawnExpression, sig *fnSig) error {
	call := expr.Expression.(*ast.FunctionCall)
	defer g.source(call)()
	binding := sig.spawnDynamic.binding
	slots := g.spawnArgs[expr]
	g.emitDynamicConsumer(binding, "()"+dynamicSpawnTargetType().descriptor(), "capture")
	g.store(slots[0].slot, slots[0].typ)
	var semantic []valType
	local := g.localDynamicFunction(call.Callee)
	for index, argument := range call.Arguments {
		leave := g.withoutValueContext()
		want := fieldValueType()
		if local != nil && index < len(local.params) {
			want = local.params[index]
		}
		carrier, actual, err := g.emitDynamicArgumentShape(argument, want)
		if err == nil && carrier.kind != kindFieldValue {
			err = g.emitSemanticValue(carrier)
		}
		leave()
		if err != nil {
			return err
		}
		semantic = append(semantic, actual)
		g.store(slots[index+1].slot, fieldValueType())
	}
	previous, hinted := g.hint, g.hinted
	g.hint, g.hinted = sig.ret, sig.ret.kind != kindFieldValue
	request, err := g.dynamicGenericCallRequest(call, binding.method, semantic)
	g.hint, g.hinted = previous, hinted
	if err != nil {
		return err
	}
	callable := valType{kind: kindInterface, class: "java/util/concurrent/Callable"}
	if _, err := g.emitKernelOperation(func() (valType, error) {
		for _, argument := range slots {
			g.load(argument.slot, argument.typ)
		}
		desc := methodDesc(sig.params, callable)
		g.a.invokeDynamicIndex(g.a.pool.dynamicSpawnIndex(desc, request), desc)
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

// Result contracts belong to the body, so a failed result conversion is
// recorded by the Future rather than raised during argument preparation.
func (g *gen) wrapDynamicSpawnResult(want valType) error {
	class := fmt.Sprintf("able/prog/DynSpawnResult%d", len(lambdaClasses))
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, vinfo{kind: vtObject, class: "java/util/concurrent/Callable"})
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.aload(0)
	a.aload(1)
	a.putfield(class, "body", "Ljava/util/concurrent/Callable;")
	a.retV()
	init, err := a.finish(0x0001, "<init>", "(Ljava/util/concurrent/Callable;)V")
	if err != nil {
		return err
	}
	a = newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	context := g.callableConversionContext(a, 1)
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	if _, err := context.emitKernelOperation(func() (valType, error) {
		a.aload(0)
		a.getfield(class, "body", "Ljava/util/concurrent/Callable;")
		a.invokeInterface("java/util/concurrent/Callable", "call", "()Ljava/lang/Object;")
		a.checkcast(fieldValueClass)
		return want, context.coerce(fieldValueType(), want, nil)
	}); err != nil {
		return err
	}
	storage := futurePayloadABI(want)
	if err := context.convertBoundaryValue(want, storage, nil); err != nil {
		return err
	}
	context.box(storage)
	a.areturn()
	call, err := a.finish(0x0001, "call", "()Ljava/lang/Object;")
	if err != nil {
		return err
	}
	body := (&classImage{name: class, super: "java/lang/Object", interfaces: []string{"java/util/concurrent/Callable"},
		fields: []fieldInfo{{access: 0x0012, name: "body", desc: "Ljava/util/concurrent/Callable;"}}, methods: []methodInfo{init, call}, pool: pool}).bytes()
	lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	return g.emitSpawnResultWrapper(class, want)
}
