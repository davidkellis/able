package graal

import "strconv"

// A producer-owned semantic view retains field type arguments and dictionaries
// that are intentionally absent from a shared nominal storage class.
func (g *gen) semanticFieldRead(pool *constPool, class string, typ valType) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, fieldValueType().vinfo())
	a.noteLocal(2, stringType().vinfo())
	context := g.callableConversionContext(a, 3)
	context.bindings, context.overlay, context.localVersions = nil, nil, nil
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	layout := g.layoutByClass(typ.class)
	if layout == nil {
		return methodInfo{}, g.fail(nil, "semantic fields require a nominal layout: %s", typ.class)
	}
	layout, err := g.valueStructLayout(typ, layout)
	if err != nil {
		return methodInfo{}, err
	}
	locals := append([]vinfo(nil), a.locals...)
	for index, field := range layout.fields {
		next := context.fresh("semantic_field_next")
		name := field.name
		if layout.positional {
			name = strconv.Itoa(index)
		}
		a.aload(2)
		a.ldcString(name)
		a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
		a.ifBranch(0x99, next)
		a.aload(1)
		a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
		context.unbox(typ)
		context.getStructField(typ.class, field.name, field.typ)
		if err := context.emitSemanticValue(field.typ); err != nil {
			return methodInfo{}, err
		}
		a.areturn()
		a.setStack(nil)
		a.locals = append([]vinfo(nil), locals...)
		a.label(next)
	}
	a.aconstNull()
	a.checkcast(fieldValueClass)
	a.areturn()
	return a.finish(0x0001, "field", methodDesc([]valType{fieldValueType(), stringType()}, fieldValueType()))
}
