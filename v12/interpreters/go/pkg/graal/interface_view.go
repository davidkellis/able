package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

var primitiveImplLayouts map[string]*structLayout
var interfaceViews map[string]interfaceView

type interfaceView struct {
	captured      bool
	value         valType
	iface         *ifaceLayout
	layout        *structLayout
	iteratorClose *callableCandidate
	errorView     string // the class of the Error that an interface built on Error views
}

const interfaceViewClass = "able/prog/InterfaceView"

func interfaceViewName(value valType, iface valType) string {
	return "able/prog/View_" + typeKey(value) + "_" + strings.ReplaceAll(iface.class, "/", "_")
}

func (g *gen) unwrapInterfaceSelf(value, iface valType, at ast.Node) error {
	g.a.checkcast(interfaceViewClass)
	g.a.invokeInterface(interfaceViewClass, "$carrier", "()Ljava/lang/Object;")
	g.unbox(value)
	return nil
}

func emitInterfaceViewMarker() ([]byte, error) {
	image := &classImage{name: interfaceViewClass, super: "java/lang/Object", access: 0x0601, pool: newConstPool(), methods: []methodInfo{{access: 0x0401, name: "$payload", desc: "()Ljava/lang/Object;", abstract: true}, {access: 0x0401, name: "$carrier", desc: "()Ljava/lang/Object;", abstract: true}, {access: 0x0401, name: "$typeIdentity", desc: "()Ljava/lang/String;", abstract: true}}}
	return image.bytes(), nil
}

func layoutSelfType(layout *structLayout) valType {
	if layout.primitiveType != nil {
		return *layout.primitiveType
	}
	return valType{kind: kindStruct, class: layout.className}
}

func implementationLayout(typ valType, structs map[string]*structLayout) *structLayout {
	typ = voidCarrier(typ)
	layout := implementationCarrierLayout(typ, structs)
	if layout != nil {
		if err := ensureInterfaceImpls(typ, structs); err != nil {
			return nil
		}
	}
	return layout
}

// implementationCarrierFor keeps one implementation carrier per runtime class.
// Every package's struct map holds its own ambient copy of a language-owned
// layout (DivMod, IndexError, ParseError, ...), so that the name is visible
// but never exported. Implementations attach to and are found on the layout
// registered for the class this compile: a blanket `impl<T> Reader for T`
// applied while one package is compiled must be the one another package's
// code finds for DivMod i64.
func implementationCarrierFor(layout *structLayout) *structLayout {
	if layout == nil || !layout.ambient {
		return layout
	}
	if canonical := allStructs[layout.className]; canonical != nil {
		return canonical
	}
	return layout
}

// An implementation under construction needs its carrier without recursively
// demanding every other dictionary for the same value.
func implementationCarrierLayout(typ valType, structs map[string]*structLayout) *structLayout {
	evidenceReads++
	typ = voidCarrier(typ)
	if typ.kind == kindStruct {
		return implementationCarrierFor(layoutByClassName(structs, typ.class))
	}
	if typ.kind == kindVoid || typ.kind == kindNever || typ.kind == kindDyn || typ.kind == kindFieldValue {
		return nil
	}
	if typ.kind == kindLong && typ.bits() > 64 {
		return nil
	}
	key := typeKey(typ)
	if layout := primitiveImplLayouts[key]; layout != nil {
		return layout
	}
	copyType := typ
	layout := &structLayout{name: key, className: "able/native/" + key, primitiveType: &copyType}
	if primitiveImplLayouts == nil {
		primitiveImplLayouts = map[string]*structLayout{}
	}
	primitiveImplLayouts[key] = layout
	if typ.kind == kindUnion {
		registerUnionCarrier(layout)
	}
	return layout
}

func (g *gen) emitInterfaceView(got, want valType, at ast.Node) error {
	name, got, err := g.interfaceViewOf(got, want, at)
	if err == nil {
		g.constructView(name, got)
	}
	return err
}

// interfaceViewOf plans the view class of a value and converts the value on the
// stack, if need be, to the union whose implementation it uses.
func (g *gen) interfaceViewOf(got, want valType, at ast.Node) (string, valType, error) {
	iface, err := interfaceValueLayout(want, g.structs, g.ifaces)
	if err != nil {
		return "", got, g.fail(at, "%v", err)
	}
	if iface == nil {
		return "", got, g.fail(at, "interface %s is not available", want)
	}
	selected, err := selectTypeInterfaceImplementation(got, iface, g.structs)
	if err != nil {
		return "", got, g.fail(at, "%v", err)
	}
	iface = selected
	layout := implementationOwnerLayout(got, iface, g.structs)
	if layout == nil {
		return "", got, g.fail(at, "missing implementation carrier for %s", iface.name)
	}
	carrier := implementationReceiverType(layout, iface)
	if carrier.kind == kindUnion && !carrier.same(got) {
		if err := g.coerce(got, carrier, at); err != nil {
			return "", got, err
		}
		got = carrier
	}
	name := interfaceViewName(got, valType{kind: kindInterface, class: iface.className}) + "_" + implementationIdentity(iface)
	view := interfaceView{value: got, iface: iface, layout: layout, captured: true}
	if _, iterator := iteratorElement(want); iterator {
		candidate, found, err := g.memberCallable(got, "close", nil, nil, constructMember(nil, "Iterator", "close"))
		if err != nil {
			return "", got, err
		}
		if found && candidate.field == nil && len(candidate.params) > 0 && candidate.params[0].same(got) {
			view.iteratorClose = candidate
		}
	}
	if want.class != namedErrorClass() && extendsError(valType{kind: kindInterface, class: iface.className}) && valueError(got, g.structs) {
		if view.errorView, _, err = g.interfaceViewOf(got, valType{kind: kindInterface, class: namedErrorClass()}, at); err != nil {
			return "", got, err
		}
	}
	interfaceViews[name] = view
	return name, got, nil
}

// constructView replaces the value on the stack with a view of it.
func (g *gen) constructView(name string, got valType) {
	g.box(got)
	g.a.astore(g.scratchObj, "java/lang/Object")
	g.a.newObject(name)
	g.a.dup()
	g.a.aload(g.scratchObj)
	g.unbox(got)
	g.a.invoke(0xb7, name, "<init>", "("+got.descriptor()+")V", true)
}

func loadNative(a *assembler, slot int, typ valType) {
	switch typ.kind {
	case kindLong:
		a.lload(slot)
	case kindFloat, kindDouble:
		a.floatLoad(slot, typ.vinfo())
	case kindBool:
		a.iload(slot)
	default:
		a.aload(slot)
	}
}

func emitInterfaceViewClass(name string, view interfaceView) ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: name})
	a.noteLocal(1, view.value.vinfo())
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.aload(0)
	loadNative(a, 1, view.value)
	a.putfield(name, "value", view.value.descriptor())
	a.retV()
	init, err := a.finish(0x0001, "<init>", "("+view.value.descriptor()+")V")
	if err != nil {
		return nil, err
	}
	methods := []methodInfo{init}
	payload := newAssembler(pool)
	payload.noteLocal(0, vinfo{kind: vtObject, class: name})
	payload.aload(0)
	payload.getfield(name, "value", view.value.descriptor())
	(&gen{a: payload}).box(view.value)
	if view.value.kind == kindInterface {
		payload.checkcast(interfaceViewClass)
		payload.invokeInterface(interfaceViewClass, "$payload", "()Ljava/lang/Object;")
	}
	payload.areturn()
	payloadMethod, err := payload.finish(0x0001, "$payload", "()Ljava/lang/Object;")
	if err != nil {
		return nil, err
	}
	if view.value.kind == kindUnion {
		payloadMethod, err = emitUnionViewProjection(pool, name, view.value, false)
		if err != nil {
			return nil, err
		}
	}
	methods = append(methods, payloadMethod)
	carrier := newAssembler(pool)
	carrier.noteLocal(0, vinfo{kind: vtObject, class: name})
	carrier.aload(0)
	carrier.getfield(name, "value", view.value.descriptor())
	(&gen{a: carrier}).box(view.value)
	carrier.areturn()
	carrierMethod, err := carrier.finish(0x0001, "$carrier", "()Ljava/lang/Object;")
	if err != nil {
		return nil, err
	}
	methods = append(methods, carrierMethod)
	identity := newAssembler(pool)
	identity.noteLocal(0, vinfo{kind: vtObject, class: name})
	if view.value.kind == kindInterface {
		identity.aload(0)
		identity.getfield(name, "value", view.value.descriptor())
		identity.checkcast(interfaceViewClass)
		identity.invokeInterface(interfaceViewClass, "$typeIdentity", "()Ljava/lang/String;")
	} else {
		identity.ldcString(typeIdentity(view.value))
	}
	identity.areturn()
	identityMethod, err := identity.finish(0x0001, "$typeIdentity", "()Ljava/lang/String;")
	if err != nil {
		return nil, err
	}
	if view.value.kind == kindUnion {
		identityMethod, err = emitUnionViewProjection(pool, name, view.value, true)
		if err != nil {
			return nil, err
		}
	}
	methods = append(methods, identityMethod)
	declared := view.iface
	if declared.origin != nil {
		declared = declared.origin
	}
	if declared.abi != nil {
		declared = declared.abi
	}
	slots := append([]ifaceMethod(nil), declared.methods...)
	for _, base := range view.iface.concreteBaseLayouts {
		source := base
		if source.origin != nil {
			source = source.origin
		}
		if source.abi != nil {
			source = source.abi
		}
		slots = append(slots, source.methods...)
	}
	seenSlot := map[string]bool{}
	for _, method := range slots {
		if method.staticOnly {
			continue
		}
		slotKey := interfaceMethodJVM(method) + methodDesc(method.params, method.ret)
		if seenSlot[slotKey] {
			continue
		}
		seenSlot[slotKey] = true
		var selected *boundMethod
		for i := range view.layout.methodImpls {
			bound := &view.layout.methodImpls[i]
			if interfaceMethodJVM(bound.method) == interfaceMethodJVM(method) && methodDesc(bound.method.params, bound.method.ret) == methodDesc(method.params, method.ret) && bound.iface == view.iface {
				if selected != nil {
					// The same declaration adopted twice (a default reached
					// through a template and its specialization) fills one slot.
					if selected.method.sig != nil && selected.method.sig == bound.method.sig {
						continue
					}
					return nil, fmt.Errorf("ambiguous interface slot %s", method.name)
				}
				selected = bound
			}
		}
		if selected == nil {
			return nil, fmt.Errorf("missing interface slot %s on %s (%s)", slotKey, name, view.value.String())
		}
		f := newAssembler(pool)
		f.noteLocal(0, vinfo{kind: vtObject, class: name})
		slot := 1
		for _, param := range method.params {
			f.noteLocal(slot, param.vinfo())
			slot += param.slots()
		}
		if selected.sig != nil && len(selected.sig.params) > 0 && selected.sig.params[0].kind == kindInterface && !selected.sig.params[0].same(view.value) {
			f.aload(0)
		} else {
			f.aload(0)
			f.getfield(name, "value", view.value.descriptor())
		}
		slot = 1
		for _, param := range method.params {
			loadNative(f, slot, param)
			slot += param.slots()
		}
		ret := method.ret
		if method.selfRet {
			ret = view.value
		}
		desc := methodDesc(append([]valType{view.value}, method.params...), ret)
		if selected.sig != nil {
			desc = selected.sig.desc
			ret = selected.sig.ret
		}
		f.invoke(0xb8, programClass, selected.jvm, desc, false)
		if method.selfRet && ret.kind == kindInterface && !ret.same(view.value) {
			f.checkcast(interfaceViewClass)
			f.invokeInterface(interfaceViewClass, "$carrier", "()Ljava/lang/Object;")
			(&gen{a: f}).unbox(view.value)
			ret = view.value
		}
		if method.selfRet && ret.same(view.value) {
			// The returned primitive retains this same captured interface view.
			loadSlot := slot
			f.growLocals(slot + ret.slots())
			switch ret.kind {
			case kindLong:
				f.lstore(loadSlot)
			case kindFloat, kindDouble:
				f.floatStore(loadSlot, ret.vinfo())
			case kindBool:
				f.istore(loadSlot)
			default:
				f.astore(loadSlot, ret.class)
			}
			f.newObject(name)
			f.dup()
			loadNative(f, loadSlot, ret)
			f.invoke(0xb7, name, "<init>", "("+ret.descriptor()+")V", true)
			f.areturn()
		} else if ret.kind == kindVoid {
			f.retV()
		} else {
			(&gen{a: f}).returnValue(ret)
		}
		info, err := f.finish(0x0001, interfaceMethodJVM(method), methodDesc(method.params, method.ret))
		if err != nil {
			return nil, err
		}
		methods = append(methods, info)
	}
	implemented := []string{view.iface.className, interfaceViewClass, fieldTextClass}
	text, err := emitFieldTextView(pool, name, valType{kind: kindInterface, class: view.iface.className}, slots)
	if err != nil {
		return nil, err
	}
	methods = append(methods, text)
	if _, iterator := iteratorElement(valType{kind: kindInterface, class: view.iface.className}); iterator {
		implemented = append(implemented, "java/lang/AutoCloseable")
		if !seenSlot["close()V"] {
			method, err := emitIteratorViewClose(pool, name, view)
			if err != nil {
				return nil, err
			}
			methods = append(methods, method)
		}
	}
	if view.errorView != "" {
		implemented = append(implemented, "java/util/function/Supplier") // see Identity.errorOf
		a := newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: name})
		a.newObject(view.errorView)
		a.dup()
		a.aload(0)
		a.getfield(name, "value", view.value.descriptor())
		a.invoke(0xb7, view.errorView, "<init>", "("+view.value.descriptor()+")V", true)
		a.areturn()
		get, err := a.finish(0x0001, "get", "()Ljava/lang/Object;")
		if err != nil {
			return nil, err
		}
		methods = append(methods, get)
	}
	implemented = append(append(implemented, view.iface.concreteBases...), slotClasses(slots)...)
	if view.value.kind == kindArray && readsArrayViews() {
		implemented = append(implemented, "java/util/concurrent/Callable") // see FieldValue.ofView
		array, err := emitArrayOfView(pool, name, view.value)
		if err != nil {
			return nil, err
		}
		methods = append(methods, array)
	}
	if view.iface.className == namedErrorClass() {
		implemented = append(implemented, errorClass) // its methods are those of Error
		payload, err := emitViewedErrorPayload(pool, name, view.value)
		if err != nil {
			return nil, err
		}
		methods = append(methods, payload)
	}
	image := &classImage{name: name, super: "java/lang/Object", interfaces: implemented, fields: []fieldInfo{{access: 0x0011, name: "value", desc: view.value.descriptor()}}, methods: methods, pool: pool}
	return image.bytes(), nil
}

// voidCarrier gives a type argument bound to void (`show(void)` binds T to
// void) the void value's carrier, whose implementations `impl X for void`
// declares.
func voidCarrier(typ valType) valType {
	if typ.kind == kindVoid && typ.class == "" && len(typ.dictionaries) == 0 {
		return unitType()
	}
	return typ
}
