package graal

// The Array methods a view forwards (open_array_projection.go). A parameter
// or result of the element type is a FieldValue on the view's side and the
// concrete element on the concrete array's side.

type openArrayValue uint8

const (
	openVoid    openArrayValue = iota
	openLong                   // J on both sides
	openBool                   // Z on both sides
	openElem                   // FieldValue; the concrete element
	openOutcome                // an Outcome whose payload is not an element
	openOption                 // an Outcome whose payload is an element
	openSelf                   // Array_FieldValue; the concrete array
)

type openArrayMethod struct {
	name   string
	params []openArrayValue
	ret    openArrayValue
}

var openArrayMethods = []openArrayMethod{
	{"get", []openArrayValue{openLong}, openElem},
	{"set", []openArrayValue{openLong, openElem}, openVoid},
	{"set_result", []openArrayValue{openLong, openElem}, openOutcome},
	{"size", nil, openLong},
	{"len", nil, openLong},
	{"capacity", nil, openLong},
	{"push", []openArrayValue{openElem}, openVoid},
	{"pop", nil, openOption},
	{"first", nil, openOption},
	{"last", nil, openOption},
	{"get_option", []openArrayValue{openLong}, openOption},
	{"is_empty", nil, openBool},
	{"clear", nil, openVoid},
	{"push_all", []openArrayValue{openSelf}, openVoid},
	{"reserve", []openArrayValue{openLong}, openVoid},
	{"clone_shallow", nil, openSelf},
	{"slice", []openArrayValue{openLong, openLong}, openSelf},
	{"read_slot", []openArrayValue{openLong}, openElem},
	{"write_slot", []openArrayValue{openLong, openElem}, openVoid},
	{"refresh_metadata", nil, openVoid},
	{"$set_capacity", []openArrayValue{openLong}, openVoid},
	{"$set_length", []openArrayValue{openLong}, openVoid},
}

var openArraySnapshot = openArrayMethod{name: "$snapshot", ret: openSelf}

// descriptor of v with elem and self standing for the element and the array.
func (v openArrayValue) descriptor(elem valType, self string) string {
	switch v {
	case openVoid:
		return "V"
	case openLong:
		return "J"
	case openBool:
		return "Z"
	case openElem:
		return elem.descriptor()
	case openOutcome, openOption:
		return "L" + outcomeClass + ";"
	default:
		return "L" + self + ";"
	}
}

func (m openArrayMethod) descriptor(elem valType, self string) string {
	desc := "("
	for _, param := range m.params {
		desc += param.descriptor(elem, self)
	}
	return desc + ")" + m.ret.descriptor(elem, self)
}

// forwardDescriptor is the OpenArrays forwarder's: the view's concrete array
// first, then the view-side parameters.
func (m openArrayMethod) forwardDescriptor(openClass string) string {
	desc := m.descriptor(fieldValueType(), openClass)
	return "(Ljava/lang/Object;" + desc[1:]
}

// viewDescriptor is the one that ArrayView declares.
func (m openArrayMethod) viewDescriptor() string {
	return m.descriptor(fieldValueType(), "java/lang/Object")
}

func (v openArrayValue) vinfo(elem valType, self string) vinfo {
	switch v {
	case openLong:
		return vinfo{kind: vtLong}
	case openBool:
		return vinfo{kind: vtInt}
	case openElem:
		return elem.vinfo()
	case openOutcome, openOption:
		return vinfo{kind: vtObject, class: outcomeClass}
	default:
		return vinfo{kind: vtObject, class: self}
	}
}

// noteParams records the parameters from slot first on; it returns the next
// free slot.
func (m openArrayMethod) noteParams(a *assembler, first int, elem valType, self string) int {
	slot := first
	for _, param := range m.params {
		a.noteLocal(slot, param.vinfo(elem, self))
		slot++
		if param == openLong {
			slot++
		}
	}
	return slot
}

func (m openArrayMethod) loadParams(a *assembler, first int) {
	slot := first
	for _, param := range m.params {
		param.load(a, slot)
		slot += param.slots()
	}
}

func (v openArrayValue) load(a *assembler, slot int) {
	if v == openLong {
		a.lload(slot)
		return
	}
	a.aload(slot)
}

func (v openArrayValue) slots() int {
	if v == openLong {
		return 2
	}
	return 1
}

func (v openArrayValue) emitReturn(a *assembler) {
	switch v {
	case openVoid:
		a.retV()
	case openLong:
		a.lreturn()
	case openBool:
		a.ireturn()
	default:
		a.areturn()
	}
}

// openArrayWrapped lists the Array_FieldValue methods a view forwards.
func openArrayWrapped(name string) (openArrayMethod, bool) {
	for _, method := range openArrayMethods {
		if method.name == name {
			return method, true
		}
	}
	return openArrayMethod{}, false
}

// wrapOpenArrayMethods gives Array_FieldValue its view and $snapshot. When
// the program makes views, each forwarded method keeps its body under
// `$own$name` and becomes a wrapper that asks the view when the array has one.
func wrapOpenArrayMethods(pool *constPool, className string, methods []methodInfo, forwarding bool) ([]methodInfo, error) {
	var result []methodInfo
	for _, method := range methods {
		forward, wrapped := openArrayWrapped(method.name)
		if !wrapped || !forwarding {
			result = append(result, method)
			continue
		}
		own := method
		own.name = "$own$" + method.name
		wrapper, err := emitOpenArrayWrapper(pool, className, forward, own)
		if err != nil {
			return nil, err
		}
		result = append(result, own, wrapper)
	}
	snapshot, err := emitOpenArraySnapshotMethod(pool, className, forwarding)
	if err != nil {
		return nil, err
	}
	return append(result, snapshot), nil
}

// emitOpenArrayForward returns what the view answers; without a view control
// goes on at the label own.
func emitOpenArrayForward(a *assembler, className string, method openArrayMethod) {
	a.aload(0)
	a.getfield(className, "view", "L"+arrayViewClass+";")
	a.ifNull("own")
	a.aload(0)
	a.getfield(className, "view", "L"+arrayViewClass+";")
	method.loadParams(a, 1)
	a.invoke(0xb6, arrayViewClass, method.name, method.viewDescriptor(), true)
	if method.ret == openSelf {
		a.checkcast(className)
	}
	method.ret.emitReturn(a)
}

func emitOpenArrayWrapper(pool *constPool, className string, forward openArrayMethod, own methodInfo) (methodInfo, error) {
	a := newAssembler(pool)
	open := fieldValueType()
	a.noteLocal(0, vinfo{kind: vtObject, class: className})
	forward.noteParams(a, 1, open, className)
	emitOpenArrayForward(a, className, forward)
	a.label("own")
	a.aload(0)
	forward.loadParams(a, 1)
	a.invoke(0xb6, className, own.name, own.desc, true)
	forward.ret.emitReturn(a)
	return a.finish(own.access, forward.name, own.desc)
}

// emitOpenArraySnapshotMethod writes $snapshot(): itself, or for a view a
// copy of its concrete array's elements.
func emitOpenArraySnapshotMethod(pool *constPool, className string, forwarding bool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: className})
	if forwarding {
		emitOpenArrayForward(a, className, openArraySnapshot)
	}
	a.label("own")
	a.aload(0)
	a.areturn()
	return a.finish(0x0001, "$snapshot", "()L"+className+";")
}

// emitOpenArraysForward writes the OpenArrays forwarder of method: it finds
// the view's concrete array class, converts elements in and out, and calls
// the concrete array's method.
func (g *gen) emitOpenArraysForward(pool *constPool, arrays map[string]valType, concrete []string, openClass string, method openArrayMethod) (methodInfo, error) {
	a := newAssembler(pool)
	open := fieldValueType()
	a.noteLocal(0, vinfo{kind: vtObject, class: "java/lang/Object"})
	slots := method.noteParams(a, 1, open, openClass)
	context := g.openArrayContext(a, arrays, slots)
	entry := append([]vinfo(nil), a.locals...)
	for _, className := range concrete {
		elem := arrays[className]
		next := context.fresh("open_forward_next")
		a.aload(0)
		a.instanceof(className)
		a.ifBranch(0x99, next)
		a.aload(0)
		a.checkcast(className)
		slot := 1
		for _, param := range method.params {
			switch param {
			case openLong:
				a.lload(slot)
				slot += 2
				continue
			case openElem:
				a.aload(slot)
				if err := context.projectSemanticValue(elem, nil); err != nil {
					return methodInfo{}, err
				}
			default:
				a.aload(slot)
			}
			slot++
		}
		a.invoke(0xb6, className, method.name, method.descriptor(elem, className), true)
		switch method.ret {
		case openElem:
			packer, err := context.ensureSemanticPacker(elem)
			if err != nil {
				return methodInfo{}, err
			}
			a.invoke(0xb8, packer, "pack", methodDesc([]valType{elem}, open), false)
		case openOption:
			if err := context.repackOpenArrayOption(elem); err != nil {
				return methodInfo{}, err
			}
		case openSelf:
			a.astore(context.scratchRef, className)
			emitOpenArrayView(a, openClass, func() { a.aload(context.scratchRef) })
		}
		method.ret.emitReturn(a)
		a.setStack(nil)
		a.locals = append([]vinfo(nil), entry...)
		a.label(next)
	}
	a.newObject("java/lang/IllegalStateException")
	a.dup()
	a.ldcString("array view over an unknown array class")
	a.invoke(0xb7, "java/lang/IllegalStateException", "<init>", "(Ljava/lang/String;)V", true)
	a.athrow()
	return a.finish(0x0009, method.name, method.forwardDescriptor(openClass))
}

// repackOpenArrayOption packs the element an Outcome on the stack carries.
func (g *gen) repackOpenArrayOption(elem valType) error {
	a := g.a
	done := g.fresh("open_option_done")
	a.dup()
	a.getfield(outcomeClass, "ok", "Z")
	a.ifBranch(0x99, done)
	a.dup()
	a.dup()
	a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
	g.unbox(elem)
	packer, err := g.ensureSemanticPacker(elem)
	if err != nil {
		return err
	}
	a.invoke(0xb8, packer, "pack", methodDesc([]valType{elem}, fieldValueType()), false)
	a.putfield(outcomeClass, "value", "Ljava/lang/Object;")
	a.label(done)
	return nil
}
