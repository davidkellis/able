package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

const awaitFunctionClass = "java/util/function/Function"

func (g *gen) awaitCallbackType(spec awaitArmSpec) (valType, error) {
	var params []valType
	if spec.kind == 2 {
		carrier, err := g.inferType(spec.carrier)
		if err != nil {
			return valType{}, err
		}
		if carrier.kind != kindChannel || carrier.elem == nil {
			return valType{}, g.fail(spec.carrier, "await_receive requires a channel")
		}
		params = []valType{outcomeType(kindOption, *carrier.elem)}
	}
	return g.awaitCallbackWithParams(spec.callback, params)
}

func (g *gen) awaitCallbackWithParams(callback ast.Expression, params []valType) (valType, error) {
	return g.callbackWithInputTypes(callback, params, "await callback")
}

func (g *gen) emitAwaitCallback(spec awaitArmSpec) error {
	typ, err := g.awaitCallbackType(spec)
	if err != nil {
		return err
	}
	class := fmt.Sprintf("able/prog/AwaitCallback_%d", len(lambdaClasses))
	body, err := emitAwaitCallbackClass(class, typ)
	if err != nil {
		return err
	}
	lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	got, err := g.emitExpr(spec.callback)
	if err != nil {
		return err
	}
	if err := g.coerce(got, typ, spec.callback); err != nil {
		return err
	}
	slot := g.storeAwaitObject(typ.class)
	g.a.newObject(class)
	g.a.dup()
	g.a.aload(slot)
	g.a.invoke(0xb7, class, "<init>", methodDesc([]valType{typ}, valType{kind: kindVoid}), true)
	return nil
}

func emitAwaitCallbackClass(class string, typ valType) ([]byte, error) {
	return emitAwaitCallbackInput(class, typ, nil)
}

func emitAwaitCallbackInput(class string, typ valType, adapt func(*assembler, valType) error) ([]byte, error) {
	pool := newConstPool()
	init := newAssembler(pool)
	init.noteLocal(0, vinfo{kind: vtObject, class: class})
	init.noteLocal(1, typ.vinfo())
	init.aload(0)
	init.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	init.aload(0)
	init.aload(1)
	init.putfield(class, "callback", typ.descriptor())
	init.retV()
	constructor, err := init.finish(0x0001, "<init>", methodDesc([]valType{typ}, valType{kind: kindVoid}))
	if err != nil {
		return nil, err
	}
	call := newAssembler(pool)
	call.noteLocal(0, vinfo{kind: vtObject, class: class})
	call.noteLocal(1, vinfo{kind: vtObject, class: "java/lang/Object"})
	context := &gen{a: call}
	shape := functionShape(typ)
	call.aload(0)
	call.getfield(class, "callback", typ.descriptor())
	for _, parameter := range shape.params {
		call.aload(1)
		if adapt == nil {
			context.unbox(parameter)
		} else if err := adapt(call, parameter); err != nil {
			return nil, err
		}
	}
	if err := context.invokeFunctionValue(typ, nil); err != nil {
		return nil, err
	}
	if shape.ret.kind == kindVoid {
		call.getstatic(unitClass, "INSTANCE", "L"+unitClass+";")
	} else {
		context.box(shape.ret)
	}
	call.areturn()
	method, err := call.finish(0x0001, "apply", "(Ljava/lang/Object;)Ljava/lang/Object;")
	if err != nil {
		return nil, err
	}
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031,
		interfaces: []string{awaitFunctionClass}, pool: pool,
		fields:  []fieldInfo{{access: 0x0012, name: "callback", desc: typ.descriptor()}},
		methods: []methodInfo{constructor, method}}).bytes(), nil
}
