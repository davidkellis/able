package graal

import "fmt"

func emitGenericLambdaClass(plan *genericLambdaPlan) ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	class := plan.storage
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	fields := make([]fieldInfo, len(plan.captures))
	for i, capture := range plan.captures {
		typ := cellClass(capture.typ)
		name, desc := fmt.Sprintf("c%d", i), "L"+typ+";"
		a.noteLocal(i+1, vinfo{kind: vtObject, class: typ})
		a.aload(0)
		a.aload(i + 1)
		a.putfield(class, name, desc)
		fields[i] = fieldInfo{access: 0x0011, name: name, desc: desc}
	}
	a.retV()
	constructor, err := a.finish(0x0001, "<init>", cellInitDesc(plan.captures))
	if err != nil {
		return nil, err
	}
	methods := []methodInfo{constructor}
	transport, err := polymorphicClosureMethods(pool, plan)
	if err != nil {
		return nil, err
	}
	methods = append(methods, transport...)
	for _, use := range plan.family.uses {
		method, err := emitGenericLambdaBridge(pool, plan, use)
		if err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031,
		interfaces: []string{plan.typ.class, polymorphicClosureClass}, fields: fields, methods: methods, pool: pool}).bytes(), nil
}

func emitGenericLambdaBridge(pool *constPool, plan *genericLambdaPlan, use *genericLambdaUse) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: plan.storage})
	for index, capture := range plan.captures {
		a.aload(0)
		a.getfield(plan.storage, fmt.Sprintf("c%d", index), "L"+cellClass(capture.typ)+";")
	}
	slot := 1
	for _, parameter := range use.sig.params {
		a.noteLocal(slot, parameter.vinfo())
		loadPartialLocal(a, slot, parameter)
		slot += parameter.slots()
	}
	actual := use.implementations[plan]
	if actual == nil {
		return methodInfo{}, fmt.Errorf("missing generic closure implementation")
	}
	a.invoke(0xb8, programClass, actual.jvm, actual.desc, false)
	if actual.ret.kind == kindVoid && use.sig.ret.kind == kindUnit {
		a.getstatic(unitClass, "INSTANCE", "L"+unitClass+";")
	} else if actual.ret.kind == kindUnit && use.sig.ret.kind == kindVoid {
		a.popCat1()
	}
	returnPartialValue(a, use.sig.ret)
	return a.finish(0x0001, genericLambdaEntryName(use.sig), methodDesc(use.sig.params, use.sig.ret))
}

func emitGenericLambdaFamily(family *genericLambdaFamily) []byte {
	var methods []methodInfo
	for _, use := range family.uses {
		methods = append(methods, methodInfo{access: 0x0401, name: genericLambdaEntryName(use.sig), desc: methodDesc(use.sig.params, use.sig.ret), abstract: true})
	}
	return (&classImage{name: family.typ.class, super: "java/lang/Object", access: 0x0601, methods: methods, pool: newConstPool()}).bytes()
}

func emitGenericLambdaClasses() error {
	for _, family := range genericLambdaFamilyOrder {
		lambdaClasses = append(lambdaClasses, namedBytes{name: family.typ.class, body: emitGenericLambdaFamily(family)})
		for _, plan := range family.members {
			if !plan.class {
				continue
			}
			body, err := emitGenericLambdaClass(plan)
			if err != nil {
				return err
			}
			lambdaClasses = append(lambdaClasses, namedBytes{name: plan.storage, body: body})
		}
	}
	return nil
}
