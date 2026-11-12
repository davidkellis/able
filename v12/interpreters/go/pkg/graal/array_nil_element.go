package graal

// Examine the actual union leaves. Parameter-omission rules are a separate
// concern and must not distinguish !nil from other spellings of nil | Error.
func arrayElementHasNil(typ valType) bool {
	return typeHasNil(typ, true)
}

// Kernel gap filling must use the same representation as a source-level nil.
// A separate factory keeps conversion scratch locals out of the storage loops.
func emitArrayNilElement(pool *constPool, layout arrayLayout) (methodInfo, error) {
	a := newAssembler(pool)
	context := &gen{a: a, structs: allStructs, scratchObj: 0}
	a.aconstNull()
	a.checkcast("java/lang/Object")
	a.astore(0, "java/lang/Object")
	a.aconstNull()
	a.checkcast("java/lang/Object")
	if err := context.coerce(nilType(), layout.elem, nil); err != nil {
		return methodInfo{}, err
	}
	returnPartialValue(a, layout.elem)
	return a.finish(0x000a, "$nil_element", methodDesc(nil, layout.elem))
}
