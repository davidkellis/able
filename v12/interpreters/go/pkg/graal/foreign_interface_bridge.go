package graal

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

type foreignInterfaceBridge struct {
	target valType
	scope  string
}

var foreignInterfaceBridges map[string]foreignInterfaceBridge

func (g *gen) foreignInterfaceBridge(target valType) string {
	scope := g.foreignAdapterScope()
	key := sha256.Sum256([]byte(target.class + "\n" + scope))
	class := fmt.Sprintf("able/prog/ForeignView_%x", key[:12])
	foreignInterfaceBridges[class] = foreignInterfaceBridge{target, scope}
	return class
}

// The bridge ABI is emitted after specialization has finished. Every steady
// method uses an exact MethodHandle signature; reflection is confined to linking.
func emitForeignInterfaceBridge(class string, spec foreignInterfaceBridge) ([]byte, error) {
	iface := allIfaces[spec.target.class]
	if iface == nil {
		return nil, fmt.Errorf("missing foreign interface %s", spec.target)
	}
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, vinfo{kind: vtObject, class: foreignViewClass})
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.aload(0)
	a.aload(1)
	a.putfield(class, "foreign", "L"+foreignViewClass+";")
	a.retV()
	init, err := a.finish(0x0001, "<init>", "(L"+foreignViewClass+";)V")
	if err != nil {
		return nil, err
	}
	methods := []methodInfo{init}
	var slotSpec []string
	for index, slot := range interfaceBridgeSlots(iface) {
		slotSpec = append(slotSpec, foreignSlotRequest(class, slot))
		method, err := emitForeignInterfaceSlot(pool, class, index, slot)
		if err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	for _, projection := range []struct{ name, delegate, desc string }{
		{"$payload", "payload", "()Ljava/lang/Object;"},
		{"$carrier", "carrier", "()Ljava/lang/Object;"},
		{"$typeIdentity", "identity", "()Ljava/lang/String;"},
	} {
		a = newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: class})
		a.aload(0)
		a.getfield(class, "foreign", "L"+foreignViewClass+";")
		a.invoke(0xb6, foreignViewClass, projection.delegate, projection.desc, true)
		a.areturn()
		method, err := a.finish(0x0001, projection.name, projection.desc)
		if err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	a = newAssembler(pool)
	a.noteLocal(0, fieldValueType().vinfo())
	representable := true
	for _, slot := range interfaceBridgeSlots(iface) {
		representable = representable && foreignSlotRepresentable(slot)
	}
	if !representable {
		a.ldcString("foreign nominal interface slot conversion is not lowered yet")
		(&gen{a: a, scratchRef: 3}).emitStringRaise()
	} else {
		a.aload(0)
		selectionClass := foreignInterfacesClass + "$Selection"
		desc := "(L" + fieldValueClass + ";)L" + selectionClass + ";"
		a.invokeDynamicIndex(pool.foreignInterfaceAdaptIndex(foreignInterfaceIdentity(iface), spec.scope,
			strings.Join(slotSpec, "\n"), spec.target.class, programClass, desc), desc)
		a.astore(1, selectionClass)
		entry := append([]vinfo(nil), a.locals...)
		a.aload(1)
		a.getfield(selectionClass, "failure", "Ljava/lang/String;")
		a.ifNull("selected")
		a.aload(1)
		a.getfield(selectionClass, "failure", "Ljava/lang/String;")
		(&gen{a: a, scratchRef: 3}).emitStringRaise()
		a.setStack(nil)
		a.locals = append([]vinfo(nil), entry...)
		a.label("selected")
		a.aload(1)
		a.getfield(selectionClass, "view", "L"+foreignViewClass+";")
		a.astore(2, foreignViewClass)
		a.aload(2)
		a.ifNonNull("present")
		(&gen{a: a}).packNil()
		a.areturn()
		a.setStack(nil)
		a.label("present")
		a.newObject(class)
		a.dup()
		a.aload(2)
		a.invoke(0xb7, class, "<init>", "(L"+foreignViewClass+";)V", true)
		(&gen{a: a}).packSuccess(spec.target)
		a.areturn()
	}
	adapt, err := a.finish(0x0009, "adapt", methodDesc([]valType{fieldValueType()}, outcomeType(kindOption, spec.target)))
	if err != nil {
		return nil, err
	}
	methods = append(methods, adapt)
	a = newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.aload(0)
	a.getfield(class, "foreign", "L"+foreignViewClass+";")
	a.areturn()
	foreign, err := a.finish(0x0001, "$foreign", "()L"+foreignViewClass+";")
	if err != nil {
		return nil, err
	}
	methods = append(methods, foreign)
	implemented := append([]string{spec.target.class, interfaceViewClass, fieldTextClass, foreignBridgeMarker}, iface.concreteBases...)
	implemented = append(implemented, slotClasses(interfaceBridgeSlots(iface))...)
	text, err := emitFieldTextView(pool, class, spec.target, interfaceBridgeSlots(iface))
	if err != nil {
		return nil, err
	}
	methods = append(methods, text)
	if _, iterator := iteratorElement(spec.target); iterator {
		implemented = append(implemented, "java/lang/AutoCloseable")
		declaredClose := false
		for _, slot := range interfaceBridgeSlots(iface) {
			declaredClose = declaredClose || interfaceMethodJVM(slot)+methodDesc(slot.params, slot.ret) == "close()V"
		}
		if !declaredClose {
			a = newAssembler(pool)
			a.noteLocal(0, vinfo{kind: vtObject, class: class})
			a.aload(0)
			a.getfield(class, "foreign", "L"+foreignViewClass+";")
			a.invoke(0xb6, foreignViewClass, "close", "()V", true)
			a.retV()
			method, err := a.finish(0x0001, "close", "()V")
			if err != nil {
				return nil, err
			}
			methods = append(methods, method)
		}
	}
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031, interfaces: implemented, pool: pool,
		fields: []fieldInfo{{access: 0x0011, name: "foreign", desc: "L" + foreignViewClass + ";"}}, methods: methods}).bytes(), nil
}

func emitForeignInterfaceSlot(pool *constPool, class string, index int, slot ifaceMethod) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	next := 1
	for _, param := range slot.params {
		a.noteLocal(next, param.vinfo())
		next += param.slots()
	}
	a.aload(0)
	a.getfield(class, "foreign", "L"+foreignViewClass+";")
	next = 1
	for _, param := range slot.params {
		loadNative(a, next, param)
		next += param.slots()
	}
	ret := slot.ret
	if slot.selfRet {
		ret = nilType() // Object at the foreign dictionary boundary.
	}
	descriptor := methodDesc(append([]valType{{kind: kindStruct, class: foreignViewClass}}, slot.params...), ret)
	a.invokeDynamicIndex(pool.foreignInterfaceCallIndex(index, descriptor), descriptor)
	if slot.selfRet {
		a.astore(next, "java/lang/Object")
		a.newObject(class)
		a.dup()
		a.aload(0)
		a.getfield(class, "foreign", "L"+foreignViewClass+";")
		a.aload(next)
		a.invoke(0xb6, foreignViewClass, "withReceiver", "(Ljava/lang/Object;)L"+foreignViewClass+";", true)
		a.invoke(0xb7, class, "<init>", "(L"+foreignViewClass+";)V", true)
		a.areturn()
	} else {
		(&gen{a: a}).returnValue(ret)
	}
	return a.finish(0x0001, interfaceMethodJVM(slot), methodDesc(slot.params, slot.ret))
}
