package graal

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// A generic interface method (`map`) has a slot for each set of types it is
// used with, so which slots there are depends on the program. In a program
// that code compiled later can enter, a slot is therefore a JVM interface of
// its own, named by what it declares, and the class of the Able interface has
// only the methods written with it: it is the same in every program.
//
// A value from another program can lack a slot. The call then runs the default
// body of the interface, or asks the program that made the value to compile its
// own method for these types (dynruntime/ForeignSlotCalls.java).

const (
	slotClassPrefix     = "able/prog/Slot_"
	foreignSlotCalls    = "able/prog/ForeignSlotCalls"
	foreignBridgeMarker = foreignSlotCalls + "$Bridge"
)

type slotCall struct {
	iface    *ifaceLayout
	method   ifaceMethod
	fallback *fnSig // the default body for any value of the interface
}

// slotCalls are the classes through which the program calls slots.
var slotCalls map[string]*slotCall

func separateSlots() bool { return activeDeadCode == nil || activeDeadCode.keepsEntries() }

func separateSlot(method ifaceMethod) bool {
	return method.specialization != "" && !method.staticOnly && separateSlots()
}

func slotClass(method ifaceMethod) string {
	digest := sha256.Sum256([]byte(interfaceMethodJVM(method) + methodDesc(method.params, method.ret)))
	return fmt.Sprintf("%s%x", slotClassPrefix, digest[:16])
}

// slotClasses lists the slot interfaces that a class with these methods has.
func slotClasses(slots []ifaceMethod) []string {
	seen := map[string]bool{}
	for _, slot := range slots {
		if separateSlot(slot) {
			seen[slotClass(slot)] = true
		}
	}
	return sortedKeys(seen)
}

func emitIfaceClass(iface *ifaceLayout) ([]byte, error) {
	pool := newConstPool()
	var methods []methodInfo
	for _, method := range iface.methods {
		if method.staticOnly || separateSlot(method) {
			continue
		}
		methods = append(methods, methodInfo{
			access:   0x0401,
			name:     interfaceMethodJVM(method),
			desc:     methodDesc(method.params, method.ret),
			abstract: true,
		})
	}
	image := &classImage{
		name:       iface.className,
		super:      "java/lang/Object",
		access:     0x0601,
		interfaces: ifaceBaseClasses(iface),
		methods:    methods,
		pool:       pool,
	}
	return image.bytes(), nil
}

func emitSlotClass(slot ifaceMethod) ([]byte, error) {
	method := methodInfo{access: 0x0401, name: interfaceMethodJVM(slot), desc: methodDesc(slot.params, slot.ret), abstract: true}
	return (&classImage{name: slotClass(slot), super: "java/lang/Object", access: 0x0601, methods: []methodInfo{method}, pool: newConstPool()}).bytes(), nil
}

// invokeInterfaceMethod calls a method of an interface value; the receiver
// and the arguments are on the stack.
func (a *assembler) invokeInterfaceMethod(iface *ifaceLayout, method ifaceMethod) {
	name, desc := interfaceMethodJVM(method), methodDesc(method.params, method.ret)
	if !separateSlot(method) {
		a.invokeInterface(iface.className, name, desc)
		return
	}
	digest := sha256.Sum256([]byte(iface.className + "\n" + slotClass(method)))
	class := fmt.Sprintf("able/prog/SlotCall_%x", digest[:16])
	if slotCalls == nil {
		slotCalls = map[string]*slotCall{}
	}
	if slotCalls[class] == nil {
		slotCalls[class] = &slotCall{iface: iface, method: method}
	}
	a.invoke(0xb8, class, "call", "(L"+iface.className+";"+strings.TrimPrefix(desc, "("), false)
}

// queueSlotDefaults declares the default bodies that slot calls can need. In a
// program with entries they are compiled when a value first needs them.
func (b *programBuild) queueSlotDefaults() error {
	if b.slotDefaults == nil {
		b.slotDefaults = map[string]bool{}
	}
	for _, class := range sortedNew(slotCalls, b.slotDefaults) {
		call := slotCalls[class]
		owner := call.method.owner
		if call.method.selfRet || owner == nil {
			continue
		}
		for _, spec := range owner.specialized {
			sig := spec.tmpl.sig
			if spec.concrete.specialization != call.method.specialization || sig == nil || sig.DefaultImpl == nil {
				continue
			}
			self := valType{kind: kindInterface, class: owner.className, arguments: owner.args}
			carrier := &structLayout{name: typeKey(self), className: "able/native/" + typeKey(self), primitiveType: &self}
			definition := ast.NewFunctionDefinition(sig.Name, sig.Params, sig.DefaultImpl, sig.ReturnType, sig.GenericParams, sig.WhereClause, false, false)
			sourceOrigins[definition] = sourceFile(sig, owner.declaration)
			fn, err := spec.build(b.file, genericImpl{layout: carrier, method: spec.tmpl, fn: definition}, b.structs, b.ifaces)
			if err != nil {
				break // a bound that only a concrete receiver can prove
			}
			fn.jvm = "$slot_default_" + strings.TrimPrefix(slotClass(call.method), slotClassPrefix)
			fn.name, fn.onDemand = fn.jvm, true
			call.fallback = fn
			if b.specs[fn.jvm] == nil {
				b.specs[fn.jvm] = fn
				blanketPending = append(blanketPending, fn)
			}
			break
		}
	}
	return nil
}

func emitSlotCallClass(class string, call *slotCall) ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	slot := slotClass(call.method)
	a.noteLocal(0, vinfo{kind: vtObject, class: call.iface.className})
	next := 1
	for _, param := range call.method.params {
		a.noteLocal(next, param.vinfo())
		next += param.slots()
	}
	arguments := func() {
		next := 1
		for _, param := range call.method.params {
			loadNative(a, next, param)
			next += param.slots()
		}
	}
	entry := append([]vinfo(nil), a.locals...)
	desc := methodDesc(call.method.params, call.method.ret)
	a.aload(0)
	a.instanceof(slot)
	a.ifBranch(0x99, "foreign")
	a.aload(0)
	arguments()
	a.invokeInterface(slot, interfaceMethodJVM(call.method), desc)
	(&gen{a: a}).returnValue(call.method.ret)
	a.setStack(nil)
	a.locals = append([]vinfo(nil), entry...)
	a.label("foreign")
	a.aload(0)
	arguments()
	foreign := "(Ljava/lang/Object;" + strings.TrimPrefix(desc, "(")
	fallback := ""
	if call.fallback != nil {
		fallback = foreignDefaultKey(call.method)
	}
	a.invokeDynamicIndex(pool.foreignSlotCallIndex(call.method.name, foreignSlotRequest(class, call.method), fallback, call.iface.className, foreign), foreign)
	(&gen{a: a}).returnValue(call.method.ret)
	method, err := a.finish(0x0009, "call", "(L"+call.iface.className+";"+strings.TrimPrefix(desc, "("))
	if err != nil {
		return nil, err
	}
	methods := []methodInfo{method}
	if fn := call.fallback; fn != nil {
		a = newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: call.iface.className})
		next = 1
		for _, param := range call.method.params {
			a.noteLocal(next, param.vinfo())
			next += param.slots()
		}
		a.aload(0)
		arguments()
		a.invoke(0xb8, programClass, fn.jvm, fn.desc, false)
		(&gen{a: a}).returnValue(call.method.ret)
		if method, err = a.finish(0x0009, "fallback", "(L"+call.iface.className+";"+strings.TrimPrefix(desc, "(")); err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031, methods: methods, pool: pool}).bytes(), nil
}

// foreignSlotRequest is what ForeignInterfaces.Inventory links a slot from.
func foreignSlotRequest(class string, slot ifaceMethod) string {
	request := []string{interfaceMethodJVM(slot), methodDesc(slot.params, slot.ret), foreignSlotIdentity(slot), fmt.Sprint(slot.selfRet), foreignSelfReturnIdentity(slot), foreignSlotClasses(slot)}
	request = append(request, foreignDefaultRequest(class, slot)...)
	request = append(request, foreignGenericSlotRequest(slot)...)
	return strings.Join(request, "\t")
}

func (p *constPool) foreignSlotCallIndex(name, request, fallback, target, desc string) int {
	if p.dynamic == nil {
		p.dynamic = map[string]int{}
	}
	key := "$slot$" + request + "\x00" + target
	if index, known := p.dynamic[key]; known {
		return index
	}
	bootstrap := "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;Ljava/lang/Class;)Ljava/lang/invoke/CallSite;"
	ref := p.methodRef(foreignSlotCalls, "bootstrap", bootstrap)
	var handle [3]byte
	handle[0] = 6 // REF_invokeStatic
	binary.BigEndian.PutUint16(handle[1:], uint16(ref))
	index := len(p.bootstraps)
	p.bootstraps = append(p.bootstraps, bootstrapMethod{handle: p.addRefs(15, handle[:], 1, ref),
		args: []int{p.stringIndex(name), p.stringIndex(request), p.stringIndex(fallback), p.classIndex(target)}})
	var body [4]byte
	binary.BigEndian.PutUint16(body[:2], uint16(index))
	natIndex := p.nameAndType("$slot", desc)
	binary.BigEndian.PutUint16(body[2:], uint16(natIndex))
	constant := p.addRefs(18, body[:], 1, natIndex)
	p.dynamic[key] = constant
	return constant
}
