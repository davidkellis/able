package graal

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) rawAwaitBridge(call *ast.FunctionCall, method string) (rawSyncBridge, error) {
	bridge := rawSyncBridge{method: method, params: []valType{longType()}, awaitKind: 2}
	if method == "channelAwaitSend" {
		bridge.awaitKind = 3
		bridge.params = append(bridge.params, fieldValueType())
	} else if method == "mutexAwaitLock" {
		bridge.awaitKind = 4
	}
	arity := len(bridge.params) + 1
	if len(call.Arguments) != arity || len(call.TypeArguments) != 0 {
		return bridge, g.fail(call, "%s expects %d arguments and no type arguments", method, arity)
	}
	callback := call.Arguments[arity-1]
	var params []valType
	if bridge.awaitKind == 2 {
		parameter := fieldValueType()
		if lambda, ok := callback.(*ast.LambdaExpression); ok {
			if len(lambda.Params) == 1 && lambda.Params[0].ParamType != nil {
				var err error
				parameter, err = g.typeOf(lambda.Params[0].ParamType)
				if err != nil {
					return bridge, err
				}
			}
		} else {
			typ, err := g.inferType(callback)
			if err != nil {
				return bridge, err
			}
			if typ.kind != kindFunc || len(functionShape(typ).params) != 1 {
				return bridge, g.fail(callback, "raw receive callback expects one parameter")
			}
			parameter = functionShape(typ).params[0]
		}
		params = []valType{valueType(parameter)}
	}
	typ, err := g.awaitCallbackWithParams(callback, params)
	if err != nil {
		return bridge, err
	}
	bridge.callback = typ
	bridge.params = append(bridge.params, typ)
	bridge.iface, bridge.ret, err = kernelAwaitInterface(g.file, functionShape(typ).ret, g.structs, g.ifaces)
	return bridge, err
}

// Keep temporary carrier/arm locals inside the factory method. In particular,
// no local allocated while packing a value can leak into a caller's handler.
func (g *gen) rawAwaitFactory(bridge rawSyncBridge) (string, error) {
	key := sha256.Sum256([]byte(fmt.Sprintf("%d:%s:%s", bridge.awaitKind, typeIdentity(bridge.callback), bridge.iface.className)))
	class := fmt.Sprintf("able/prog/RawAwait_%x", key[:12])
	for _, known := range lambdaClasses {
		if known.name == class {
			return class, nil
		}
	}
	callbackClass := class + "$Callback"
	var adapt func(*assembler, valType) error
	if bridge.awaitKind == 2 {
		adapt = func(a *assembler, parameter valType) error {
			context := &gen{a: a, file: g.file, structs: g.structs, ifaces: g.ifaces, subst: g.subst, fn: g.fn}
			a.checkcast(outcomeClass)
			a.dup()
			a.getfield(outcomeClass, "ok", "Z")
			absent, done := context.fresh("raw_absent"), context.fresh("raw_received")
			a.ifBranch(0x99, absent)
			a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
			a.checkcast(fieldValueClass)
			prefix := append([]vinfo(nil), a.stack...)
			a.gotoLabel(done)
			a.setStack(append(append([]vinfo(nil), prefix[:len(prefix)-1]...), outcomeType(kindOption, fieldValueType()).vinfo()))
			a.label(absent)
			a.popCat1()
			emitNilFieldValue(a)
			a.gotoLabel(done)
			a.setStack(prefix)
			a.label(done)
			return context.coerce(fieldValueType(), parameter, nil)
		}
	}
	callbackBody, err := emitAwaitCallbackInput(callbackClass, bridge.callback, adapt)
	if err != nil {
		return "", err
	}
	lambdaClasses = append(lambdaClasses, namedBytes{name: callbackClass, body: callbackBody})
	nativeClass, err := g.nativeAwaitClass(bridge.iface)
	if err != nil {
		return "", err
	}
	pool := newConstPool()
	a := newAssembler(pool)
	slot, callback := 0, 0
	for _, parameter := range bridge.params {
		a.noteLocal(slot, parameter.vinfo())
		callback = slot
		slot += parameter.slots()
	}
	carrier, carrierClass, lookup := slot, chanClass, "channel"
	if bridge.awaitKind == 4 {
		carrierClass, lookup = mutexClass, "mutex"
	}
	a.lload(0)
	a.invoke(0xb8, rawSyncClass, lookup, "(J)L"+carrierClass+";", false)
	a.astore(carrier, carrierClass)
	a.newObject(armClass)
	a.dup()
	a.iconst(bridge.awaitKind)
	a.aload(carrier)
	if bridge.awaitKind == 3 {
		a.aload(2)
	} else {
		a.aconstNull()
		a.checkcast("java/lang/Object")
	}
	a.newObject(callbackClass)
	a.dup()
	a.aload(callback)
	a.invoke(0xb7, callbackClass, "<init>", methodDesc([]valType{bridge.callback}, valType{kind: kindVoid}), true)
	a.invoke(0xb7, armClass, "<init>", "(ILjava/lang/Object;Ljava/lang/Object;Ljava/util/function/Function;)V", true)
	a.astore(carrier+1, armClass)
	a.newObject(nativeClass)
	a.dup()
	a.aload(carrier + 1)
	a.invoke(0xb7, nativeClass, "<init>", "(L"+awaitProtocolArmClass+";)V", true)
	a.areturn()
	make, err := a.finish(0x0009, "make", methodDesc(bridge.params, bridge.ret))
	if err != nil {
		return "", err
	}
	body := (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool, methods: []methodInfo{make}}).bytes()
	lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	return class, nil
}
