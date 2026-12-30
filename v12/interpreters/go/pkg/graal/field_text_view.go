package graal

const fieldTextClass = "able/prog/FieldText"

// emitFieldTextView gives an interface value its text: that of its to_string,
// or the name of the interface (spec 6.6).
func emitFieldTextView(pool *constPool, class string, typ valType, slots []ifaceMethod) (methodInfo, error) {
	var selected *ifaceMethod
	ambiguous := false
	for i := range slots {
		method := &slots[i]
		if method.staticOnly || method.name != "to_string" || len(method.params) != 0 || method.ret.kind != kindString {
			continue
		}
		if selected != nil && interfaceMethodJVM(*selected) != interfaceMethodJVM(*method) {
			// Several unrelated captured slots do not authorize choosing one.
			ambiguous = true
		}
		selected = method
	}
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	if selected == nil {
		a.ldcString(opaqueInterfaceText(typ))
		a.areturn()
	} else if ambiguous {
		a.ldcString("ambiguous captured to_string for open field")
		(&gen{a: a, scratchRef: 1}).emitStringRaise()
	} else {
		a.aload(0)
		a.invoke(0xb6, class, interfaceMethodJVM(*selected), "()Ljava/lang/String;", true)
		a.areturn()
	}
	return a.finish(0x0001, "$fieldText", "()Ljava/lang/String;")
}
