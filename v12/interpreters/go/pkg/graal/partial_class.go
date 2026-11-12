package graal

import "fmt"

func (g *gen) emitPartial(plan *partialPlan) (valType, error) {
	if !plan.scanned {
		return valType{}, g.fail(nil, "partial callable captures were not scanned")
	}
	if err := g.emitPartialCaptures(plan); err != nil {
		return valType{}, err
	}
	if plan.invoke {
		for _, capture := range plan.captures {
			g.load(capture.slot.slot, capture.typ)
		}
		typ, _, err := g.invokeMemberCandidate(plan.member, plan.receiver, nil)
		return typ, err
	}
	class := partialClassName()
	body, err := g.emitPartialClass(class, plan)
	if err != nil {
		return valType{}, err
	}
	lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	g.a.newObject(class)
	g.a.dup()
	var types []valType
	for _, capture := range plan.captures {
		g.load(capture.slot.slot, capture.typ)
		types = append(types, capture.typ)
	}
	g.a.invoke(0xb7, class, "<init>", methodDesc(types, valType{kind: kindVoid}), true)
	return plan.typ, nil
}

func (g *gen) emitPartialClass(class string, plan *partialPlan) ([]byte, error) {
	pool := newConstPool()
	init := newAssembler(pool)
	init.noteLocal(0, vinfo{kind: vtObject, class: class})
	init.aload(0)
	init.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	var fields []fieldInfo
	var types []valType
	slot := 1
	for i, capture := range plan.captures {
		name := fmt.Sprintf("capture%d", i)
		fields = append(fields, fieldInfo{access: 0x0012, name: name, desc: capture.typ.descriptor()})
		types = append(types, capture.typ)
		init.noteLocal(slot, capture.typ.vinfo())
		init.aload(0)
		loadPartialLocal(init, slot, capture.typ)
		init.putfield(class, name, capture.typ.descriptor())
		slot += capture.typ.slots()
	}
	init.retV()
	constructor, err := init.finish(0x0001, "<init>", methodDesc(types, valType{kind: kindVoid}))
	if err != nil {
		return nil, err
	}
	call := newAssembler(pool)
	call.noteLocal(0, vinfo{kind: vtObject, class: class})
	for _, i := range partialInvocationOrder(plan) {
		capture := plan.captures[i]
		call.aload(0)
		call.getfield(class, fmt.Sprintf("capture%d", i), capture.typ.descriptor())
	}
	slot = 1
	for _, param := range plan.params {
		call.noteLocal(slot, param.vinfo())
		loadPartialLocal(call, slot, param)
		slot += param.slots()
	}
	actualResult := plan.ret
	if plan.futureMethod != "" {
		context := *g
		context.a = call
		context.scratchObj, context.scratchRef, context.scratchInt = slot, slot+1, slot+2
		call.growLocals(slot + 3)
		call.aconstNull()
		call.checkcast("java/lang/Object")
		call.astore(context.scratchObj, "java/lang/Object")
		call.aconstNull()
		call.checkcast("java/lang/String")
		call.astore(context.scratchRef, "java/lang/String")
		call.iconst(0)
		call.istore(context.scratchInt)
		var err error
		actualResult, err = context.emitFutureMethod(plan.receiver, plan.futureMethod, nil, nil)
		if err != nil {
			return nil, err
		}
	} else if plan.sig != nil {
		call.invoke(0xb8, programClass, plan.sig.jvm, plan.sig.desc, false)
		actualResult = plan.sig.ret
	} else if plan.member != nil {
		context := *g
		context.a = call
		var err error
		actualResult, _, err = context.invokeMemberCandidate(plan.member, plan.receiver, nil)
		if err != nil {
			return nil, err
		}
	} else {
		shape := functionShape(plan.function)
		context := *g
		context.a = call
		if err := context.invokeFunctionValue(plan.function, nil); err != nil {
			return nil, err
		}
		actualResult = shape.ret
	}
	if actualResult.kind == kindVoid && plan.ret.kind == kindUnit {
		call.getstatic(unitClass, "INSTANCE", "L"+unitClass+";")
	}
	returnPartialValue(call, plan.ret)
	method, err := call.finish(0x0001, "call", methodDesc(plan.params, plan.ret))
	if err != nil {
		return nil, err
	}
	return g.finishFunctionClass(&classImage{name: class, super: "java/lang/Object", access: 0x0031,
		interfaces: []string{plan.typ.class}, fields: fields,
		methods: []methodInfo{constructor, method}, pool: pool}, plan.typ)
}

func loadPartialLocal(a *assembler, slot int, typ valType) {
	switch typ.kind {
	case kindFloat, kindDouble:
		a.floatLoad(slot, typ.vinfo())
	case kindLong:
		a.lload(slot)
	case kindBool:
		a.iload(slot)
	default:
		a.aload(slot)
	}
}

func returnPartialValue(a *assembler, typ valType) {
	switch typ.kind {
	case kindFloat, kindDouble:
		a.floatReturn(typ.vinfo())
	case kindLong:
		a.lreturn()
	case kindBool:
		a.ireturn()
	case kindVoid:
		a.retV()
	default:
		a.areturn()
	}
}
