package graal

// A `?T` value is an Outcome that says whether it holds a T. In a struct field
// that wrapper would be a second object beside every present value: a tree node
// with two `?Node` fields would take three objects. Such a field therefore
// stores the T itself (a primitive boxed, as in Outcome.value) and null for nil.
// getStructField wraps it again. That Outcome has no identity (`same` compares
// what it holds) and does not outlive the expression that tests it, so the JIT
// removes it.

// optionalFieldCarrier returns the JVM class a field of type typ stores in
// place of an Outcome, or "" when it stores typ's own carrier.
func optionalFieldCarrier(typ valType) string {
	if typ.kind != kindOption || typ.elem == nil || netTarget { // a struct in the field
		return ""
	}
	switch elem := *typ.elem; elem.kind {
	case kindLong:
		return "java/lang/Long"
	case kindDouble:
		return "java/lang/Double"
	case kindFloat:
		return "java/lang/Float"
	case kindBool:
		return "java/lang/Boolean"
	case kindStruct, kindString, kindArray, kindWide:
		return elem.class // never null in a present Outcome
	}
	return ""
}

func fieldDescriptor(typ valType) string {
	if carrier := optionalFieldCarrier(typ); carrier != "" {
		return "L" + carrier + ";"
	}
	return typ.descriptor()
}

const (
	outcomeOptional = "optional" // (Object) Outcome: the ?T a field holds
	outcomePayload  = "payload"  // (Outcome) Object: what the field stores
)

// loadField pushes the value of a struct field whose owner is on the stack.
func (a *assembler) loadField(class, field string, typ valType) {
	a.getfield(class, field, fieldDescriptor(typ))
	if optionalFieldCarrier(typ) != "" {
		a.invoke(0xb8, outcomeClass, outcomeOptional, "(Ljava/lang/Object;)L"+outcomeClass+";", false)
	}
}

// storeField stores the value on the stack in a field of the object below it.
func (a *assembler) storeField(class, field string, typ valType) {
	if carrier := optionalFieldCarrier(typ); carrier != "" {
		a.invoke(0xb8, outcomeClass, outcomePayload, "(L"+outcomeClass+";)Ljava/lang/Object;", false)
		a.checkcast(carrier)
	}
	a.putfield(class, field, fieldDescriptor(typ))
}

// emitOptionalFieldMethods are the two conversions, as methods of Outcome.
func emitOptionalFieldMethods(pool *constPool) ([]methodInfo, error) {
	object := vinfo{kind: vtObject, class: "java/lang/Object"}
	a := newAssembler(pool)
	a.noteLocal(0, object)
	emitEmptyOutcome(a)
	a.dup()
	a.aload(0)
	a.putfield(outcomeClass, "value", "Ljava/lang/Object;")
	a.dup()
	a.aload(0)
	a.ifNull("nil")
	base := append([]vinfo(nil), a.stack...)
	a.iconst(1)
	a.gotoLabel("known")
	a.setStack(base)
	a.label("nil")
	a.iconst(0)
	a.label("known")
	a.putfield(outcomeClass, "ok", "Z")
	a.areturn()
	optional, err := a.finish(0x0009, outcomeOptional, "(Ljava/lang/Object;)L"+outcomeClass+";")
	if err != nil {
		return nil, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: outcomeClass})
	a.aload(0)
	a.getfield(outcomeClass, "value", "Ljava/lang/Object;") // null for nil
	a.areturn()
	payload, err := a.finish(0x0009, outcomePayload, "(L"+outcomeClass+";)Ljava/lang/Object;")
	return []methodInfo{optional, payload}, err
}
