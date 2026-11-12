package graal

import "sort"

func emitGeneratorHelpers(pool *constPool, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) ([]methodInfo, []namedBytes, error) {
	var methods []methodInfo
	var classes []namedBytes
	keys := make([]string, 0, len(generatorFamilies))
	for class := range generatorFamilies {
		keys = append(keys, class)
	}
	sort.Strings(keys)
	for _, class := range keys {
		family := generatorFamilies[class]
		image, err := emitGeneratorClass(family, structs, ifaces)
		if err != nil {
			return nil, nil, err
		}
		classes = append(classes, namedBytes{name: class, body: image})
		for _, name := range []string{"next", "close", "yield", "stop", "$put"} {
			method, err := emitGeneratorBridge(pool, family, name, structs, ifaces)
			if err != nil {
				return nil, nil, err
			}
			methods = append(methods, method)
		}
	}
	keys = keys[:0]
	for class := range iteratorCloseBridges {
		keys = append(keys, class)
	}
	sort.Strings(keys)
	for _, class := range keys {
		method, err := emitGeneratorOperation(pool, iteratorCloseBridges[class], structs, ifaces, true)
		if err != nil {
			return nil, nil, err
		}
		methods = append(methods, method)
	}
	return methods, classes, nil
}

func emitGeneratorBridge(pool *constPool, family *generatorFamily, name string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (methodInfo, error) {
	return emitGeneratorOperation(pool, family.methods[name], structs, ifaces, false)
}

func emitGeneratorOperation(pool *constPool, sig *fnSig, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, indirect bool) (methodInfo, error) {
	a := newAssembler(pool)
	slot := 0
	for _, typ := range sig.params {
		a.noteLocal(slot, typ.vinfo())
		slot += typ.slots()
	}
	g := &gen{a: a, structs: structs, ifaces: ifaces, scratchRef: slot, scratchObj: slot + 1}
	a.ldcString("")
	a.astore(g.scratchRef, "java/lang/String")
	a.aconstNull()
	a.checkcast("java/lang/Object")
	a.astore(g.scratchObj, "java/lang/Object")
	_, err := g.emitHostOperation(func() (valType, error) {
		slot := 0
		for _, typ := range sig.params {
			loadPartialLocal(a, slot, typ)
			slot += typ.slots()
		}
		if indirect {
			a.invoke(0xb8, generatorRuntimeClass, "closeObject", "(Ljava/lang/Object;)V", false)
		} else {
			a.invoke(0xb6, sig.params[0].class, sig.name, methodDesc(sig.params[1:], sig.ret), true)
		}
		return sig.ret, nil
	}, false)
	if err != nil {
		return methodInfo{}, err
	}
	returnPartialValue(a, sig.ret)
	return a.finish(0x0009, sig.jvm, sig.desc)
}

func emitGeneratorClass(family *generatorFamily, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) ([]byte, error) {
	pool := newConstPool()
	class, bodyType, elem := family.typ.class, family.bodyType, *family.typ.elem
	a := newAssembler(pool)
	a.noteLocal(0, family.typ.vinfo())
	a.noteLocal(1, bodyType.vinfo())
	a.aload(0)
	a.invoke(0xb7, generatorRuntimeClass, "<init>", "()V", true)
	a.aload(0)
	a.aload(1)
	a.putfield(class, "body", bodyType.descriptor())
	a.retV()
	init, err := a.finish(0x0001, "<init>", "("+bodyType.descriptor()+")V")
	if err != nil {
		return nil, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, family.typ.vinfo())
	a.aload(0)
	a.getfield(class, "body", bodyType.descriptor())
	a.aload(0)
	bodyResult := functionShape(bodyType).ret
	a.invokeInterface(bodyType.class, "call", methodDesc([]valType{family.typ}, bodyResult))
	if bodyResult.kind == kindUnit {
		a.popCat1()
	}
	a.retV()
	execute, err := a.finish(0x0004, "execute", "()V")
	if err != nil {
		return nil, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, family.typ.vinfo())
	a.noteLocal(1, elem.vinfo())
	a.aload(0)
	a.invoke(0xb6, generatorRuntimeClass, "requireActive", "()V", true)
	a.aload(0)
	loadPartialLocal(a, 1, elem)
	a.putfield(class, "value", elem.descriptor())
	a.aload(0)
	a.invoke(0xb6, generatorRuntimeClass, "publish", "()V", true)
	a.retV()
	yield, err := a.finish(0x0001, "yield", "("+elem.descriptor()+")V")
	if err != nil {
		return nil, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, family.typ.vinfo())
	a.aload(0)
	a.invoke(0xb6, generatorRuntimeClass, "advance", "()Z", true)
	a.ifBranch(0x99, "end")
	a.aload(0)
	a.getfield(class, "value", elem.descriptor())
	g := &gen{a: a, structs: structs, ifaces: ifaces}
	if err := g.coerce(elem, family.step, nil); err != nil {
		return nil, err
	}
	a.areturn()
	a.setStack(nil)
	a.label("end")
	end := family.end
	a.newObject(end.class)
	a.dup()
	a.invoke(0xb7, end.class, "<init>", "()V", true)
	if err := g.coerce(end, family.step, nil); err != nil {
		return nil, err
	}
	a.areturn()
	next, err := a.finish(0x0001, "next", "()"+family.step.descriptor())
	if err != nil {
		return nil, err
	}
	directMethods, err := emitGeneratorDirectMethods(pool, family)
	if err != nil {
		return nil, err
	}
	return (&classImage{name: class, super: generatorRuntimeClass, access: 0x0031, pool: pool,
		fields:  []fieldInfo{{access: 0x0012, name: "body", desc: bodyType.descriptor()}, {access: 0x0012, name: "resume", desc: family.resumeType.descriptor()}, {access: 0x0002, name: "value", desc: elem.descriptor()}},
		methods: append([]methodInfo{init, execute, yield, next}, directMethods...)}).bytes(), nil
}
