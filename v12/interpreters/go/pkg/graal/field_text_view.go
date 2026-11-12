package graal

const fieldTextClass = "able/prog/FieldText"

func emitFieldTextView(pool *constPool, class string, slots []ifaceMethod) (methodInfo, bool, error) {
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
	if selected == nil {
		return methodInfo{}, false, nil
	}
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	if ambiguous {
		a.ldcString("ambiguous captured to_string for open field")
		(&gen{a: a, scratchRef: 1}).emitStringRaise()
	} else {
		a.aload(0)
		a.invoke(0xb6, class, interfaceMethodJVM(*selected), "()Ljava/lang/String;", true)
		a.areturn()
	}
	method, err := a.finish(0x0001, "$fieldText", "()Ljava/lang/String;")
	return method, true, err
}
