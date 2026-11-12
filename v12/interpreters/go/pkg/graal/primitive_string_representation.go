package graal

import "fmt"

// Spec 4.2 gives literals and the canonical text declaration one primitive
// String identity. Other structs retain their ordinary nominal representation.
func declaredPrimitiveString(name string) bool {
	return name == "String" && activeGlobals != nil && activeGlobals.home != nil && activeGlobals.home.full == "able.text.string"
}

func primitiveStringLayout(layout *structLayout) bool {
	return layout != nil && layout.primitiveType != nil && layout.primitiveType.kind == kindString
}

func validatePrimitiveStringLayout(layout *structLayout) error {
	if !primitiveStringLayout(layout) {
		return nil
	}
	fields := map[string]valType{}
	for _, field := range layout.fields {
		fields[field.name] = field.typ
	}
	if layout.positional || len(layout.fields) != 2 || len(fields) != 2 || !fields["bytes"].same(arrayType(integerType(8, true))) || !fields["len_bytes"].same(integerType(32, false)) {
		return fmt.Errorf("primitive String representation requires bytes: Array u8 and len_bytes: i32")
	}
	return nil
}

func (g *gen) loadStringRepresentationField(value binding, typ valType) {
	g.load(value.slot, value.typ)
	if !value.typ.same(typ) {
		g.unbox(typ)
	}
}

func (g *gen) emitPrimitiveStringLiteral(staged map[string]binding) (valType, error) {
	array := g.trackArray(arrayType(integerType(8, true)))
	kernelUTF8DecodeNeeded = true
	return g.emitKernelOperation(func() (valType, error) {
		prefix := append([]vinfo(nil), g.a.stack...)
		g.loadStringRepresentationField(staged["bytes"], array)
		g.a.dup()
		g.a.getfield(array.class, "size", "I")
		g.a.i2l()
		g.loadStringRepresentationField(staged["len_bytes"], integerType(32, false))
		g.a.lcmp()
		valid := g.fresh("string_length_valid")
		g.a.ifBranch(0x99, valid)
		g.a.popCat1()
		g.a.newObject(kernelFailureClass)
		g.a.dup()
		g.a.ldcString("StringEncodingError")
		g.a.ldcString("String representation byte length mismatch")
		g.a.invoke(0xb7, kernelFailureClass, "<init>", "(Ljava/lang/String;Ljava/lang/String;)V", true)
		g.a.athrow()
		g.a.setStack(append(prefix, array.vinfo()))
		g.a.label(valid)
		g.a.invoke(0xb8, programClass, "kernel_decode_utf8", methodDesc([]valType{array}, stringType()), false)
		return stringType(), nil
	})
}
