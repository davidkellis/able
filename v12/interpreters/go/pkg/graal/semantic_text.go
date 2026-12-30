package graal

import "sort"

const semanticTextClass = fieldValueClass + "$TextView"

func semanticCompositeText(typ valType) bool {
	return typ.kind == kindStruct || typ.kind == kindArray
}

// A singleton formatter captures type/scope/evidence in generated code, not a
// mutable nominal layout or a second per-value allocation. Formatting stays lazy.
func (g *gen) addSemanticText(image *classImage, typ valType) error {
	pool, class := image.pool, image.name
	init, err := emitSemanticViewInit(pool, class)
	if err != nil {
		return err
	}
	image.methods = append(image.methods, init...)
	image.interfaces = append(image.interfaces, semanticTextClass)
	image.fields = append(image.fields, fieldInfo{access: 0x0019, name: "INSTANCE", desc: "L" + class + ";"})
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, nilType().vinfo())
	a.aload(1)
	g2 := g.callableConversionContext(a, 3)
	g2.bindings, g2.overlay, g2.localVersions = nil, nil, nil
	g2.unbox(typ)
	g2.store(2, typ)
	a.ldcString("")
	a.astore(g2.scratchRef, "java/lang/String")
	a.iconst(0)
	a.istore(g2.scratchInt)
	g2.prepareSemanticTextMethod()
	a.invoke(0xb8, futuresClass, "poll", "()V", false)
	if typ.kind == kindArray {
		if err := g2.emitGuardedText(typ, 2, g2.repeatedText(typ), func() error { return g2.emitSemanticArrayText(typ, 2) }); err != nil {
			return err
		}
	} else if typ.class == iterEndEmitClass {
		a.ldcString("[iterator_end]")
	} else {
		g2.load(2, typ)
		ret, found, err := g2.emitMemberCallable(typ, "to_string", nil, nil, nil)
		if err != nil || found && ret.kind != kindString {
			message := "open value has no unambiguous String-returning to_string"
			if err != nil {
				message = err.Error()
			}
			return g2.semanticTextFailure(image, message)
		}
		if !found && implementsErrorType(typ, g2.structs) {
			if extendsError(typ) {
				g2.emitErrorOfView()
			}
			a.invokeInterface(errorClass, "message", "()Ljava/lang/String;")
		} else if !found {
			a.popCat1()
			if err := g2.emitForeignText(typ, 2, func() error {
				return g2.emitGuardedText(typ, 2, g2.repeatedText(typ), func() error { return g2.emitSemanticNominalText(typ, 2) })
			}); err != nil {
				return g2.semanticTextFailure(image, err.Error())
			}
		}
	}
	a.areturn()
	text, err := a.finish(0x0001, "text", "(Ljava/lang/Object;)Ljava/lang/String;")
	if err != nil {
		return err
	}
	image.methods = append(image.methods, text)
	return nil
}

func (g *gen) semanticTextFailure(image *classImage, message string) error {
	a := newAssembler(image.pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: image.name})
	a.noteLocal(1, nilType().vinfo())
	a.ldcString(message)
	(&gen{a: a, scratchRef: 2}).emitStringRaise()
	text, err := a.finish(0x0001, "text", "(Ljava/lang/Object;)Ljava/lang/String;")
	if err != nil {
		return err
	}
	image.methods = append(image.methods, text)
	return nil
}

func (g *gen) emitSemanticNominalText(typ valType, value int) error {
	layout := g.layoutByClass(typ.class)
	if layout == nil {
		return g.fail(nil, "runtime formatting requires its nominal field layout: %s", typ.class)
	}
	layout, err := g.valueStructLayout(typ, layout)
	if err != nil {
		return err
	}
	fields := append([]structField(nil), layout.fields...)
	if !layout.positional {
		sort.Slice(fields, func(i, j int) bool { return fields[i].name < fields[j].name })
	}
	builder := g.allocSlot(nilType())
	emitTextBuilder(g.a, lexicalSourceName(layout.name)+" {")
	g.a.astore(builder.slot, "java/lang/StringBuilder")
	for i, field := range fields {
		prefix := " "
		if i != 0 {
			prefix = ", "
		}
		if !layout.positional {
			prefix += field.name + ": "
		}
		g.a.aload(builder.slot)
		g.a.ldcString(prefix)
		emitTextAppend(g.a)
		g.a.aload(builder.slot)
		g.load(value, typ)
		g.getStructField(typ.class, field.name, field.typ)
		if err := g.emitSemanticValue(field.typ); err != nil {
			return err
		}
		g.a.invoke(0xb6, fieldValueClass, "text", "()Ljava/lang/String;", true)
		emitTextAppend(g.a)
	}
	g.a.aload(builder.slot)
	g.a.ldcString(" }")
	emitTextAppend(g.a)
	g.a.aload(builder.slot)
	g.a.invoke(0xb6, "java/lang/StringBuilder", "toString", "()Ljava/lang/String;", true)
	return nil
}

func emitTextBuilder(a *assembler, prefix string) {
	a.newObject("java/lang/StringBuilder")
	a.dup()
	a.ldcString(prefix)
	a.invoke(0xb7, "java/lang/StringBuilder", "<init>", "(Ljava/lang/String;)V", true)
}
