package graal

import "strconv"

const nominalFieldsClass = "able/prog/NominalFields"
const fieldValueClass = "able/prog/FieldValue"

func fieldValueType() valType { return valType{kind: kindFieldValue, class: fieldValueClass} }

func fieldValueKind(typ valType) int {
	if typ.character {
		return 8
	}
	switch typ.kind {
	case kindLong:
		return 1
	case kindFloat:
		return 2
	case kindDouble:
		return 3
	case kindBool:
		return 4
	case kindString:
		return 5
	case kindNil:
		return 6
	case kindUnit:
		return 7
	case kindWide:
		return 9
	case kindHostHandle:
		return 10

	}
	return 0
}

func emitNominalFields(pool *constPool, layout *structLayout) ([]methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	a.noteLocal(1, stringType().vinfo())
	baseLocals := append([]vinfo(nil), a.locals...)
	g := nominalCodecContext(layout, a, 2)
	for i, field := range layout.fields {
		next := g.fresh("field_next")
		a.aload(1)
		name := field.name
		if layout.positional {
			name = strconv.Itoa(i)
		}
		a.ldcString(name)
		a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
		a.ifBranch(0x99, next)
		a.aload(0)
		g.getStructField(layout.className, field.name, field.typ)
		if err := g.emitFieldValue(field.typ); err != nil {
			return nil, err
		}
		a.areturn()
		a.setStack(nil)
		a.locals = append([]vinfo(nil), baseLocals...)
		a.label(next)
	}
	a.aconstNull()
	a.checkcast(fieldValueClass)
	a.areturn()
	field, err := a.finish(0x0001, "$field", "(Ljava/lang/String;)L"+fieldValueClass+";")
	if err != nil {
		return nil, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	arity := -1
	if layout.positional {
		arity = len(layout.fields)
	}
	a.iconst(arity)
	a.ireturn()
	shape, err := a.finish(0x0001, "$arity", "()I")
	if err != nil {
		return nil, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	a.noteLocal(1, vinfo{kind: vtObject, class: "java/lang/Object"})
	a.aload(1)
	a.instanceof(errorClass)
	a.ifBranch(0x99, "unsupported")
	a.aload(1)
	a.checkcast(errorClass)
	a.invokeInterface(errorClass, "message", "()Ljava/lang/String;")
	a.areturn()
	a.setStack(nil)
	a.label("unsupported")
	a.ldcString("open field value requires a typed pattern before non-primitive Display")
	(&gen{a: a, scratchRef: 2}).emitStringRaise()
	text, err := a.finish(0x0001, "$fieldText", "(Ljava/lang/Object;)Ljava/lang/String;")
	if err != nil {
		return nil, err
	}
	write, err := emitNominalFieldAssignment(pool, layout)
	return []methodInfo{field, shape, text, write}, err
}

// Flatten only language sum carriers. The leaf's actual primitive width and
// nominal object identity survive; no possible-implementation list is needed.
func (g *gen) emitFieldValue(typ valType, formatters ...binding) error {
	return g.emitFieldValueOwned(typ, false, formatters...)
}

func (g *gen) emitFieldValueOwned(typ valType, standalone bool, formatters ...binding) error {
	if generatorFamilyFor(typ) != nil {
		// Open code iterates a generator and calls its methods as an `Iterator T`.
		view, err := g.generatorInterface(typ)
		if err != nil {
			return err
		}
		if view.kind == kindInterface {
			if err := g.coerce(typ, view, nil); err != nil {
				return err
			}
			typ = view
		}
	}
	recordDynamicSemanticType(typ)
	if semanticCompositeText(typ) && len(formatters) == 0 && !g.preserveRuntimeCodec {
		if standalone {
			return g.emitSemanticValue(typ)
		}
		formatter, err := g.semanticTextConstant(typ, false)
		if err != nil {
			return err
		}
		formatters = append(formatters, formatter)
	}

	if typ.kind == kindFieldValue {
		return nil
	}
	if typ.kind == kindUnion || typ.kind == kindOption || typ.kind == kindResult {
		slot := g.fieldTransportSlot(typ, standalone)
		g.store(slot.slot, typ)
		base := append([]vinfo(nil), g.a.stack...)
		baseLocals := append([]vinfo(nil), g.a.locals...)
		done := g.fresh("field_leaf")
		if typ.kind == kindUnion {
			for tag, variant := range unionValueLayout(typ).variants {
				next := g.fresh("field_tag")
				g.load(slot.slot, typ)
				g.a.getfield(typ.class, "tag", "I")
				g.a.iconst(tag)
				g.a.ifIcmp(0xa0, next)
				g.load(slot.slot, typ)
				g.loadUnionPayload(typ, tag)
				if err := g.emitFieldValueOwned(variant, standalone); err != nil {
					return err
				}
				g.a.gotoLabel(done)
				g.a.setStack(base)
				g.a.locals = append([]vinfo(nil), baseLocals...)
				g.a.label(next)
			}
			emitStateThrow(g.a, "invalid nominal field union tag")
		} else {
			present := g.fresh("field_present")
			g.load(slot.slot, typ)
			g.a.getfield(outcomeClass, "ok", "Z")
			g.a.ifBranch(0x9a, present)
			failed := nilType()
			if typ.kind == kindResult {
				failed = errorType()
				g.load(slot.slot, typ)
				g.a.getfield(outcomeClass, "error", "Ljava/lang/Object;")
				g.unbox(failed)
			} else {
				g.a.aconstNull()
			}
			if err := g.emitFieldValueOwned(failed, standalone); err != nil {
				return err
			}
			g.a.gotoLabel(done)
			g.a.setStack(base)
			g.a.locals = append([]vinfo(nil), baseLocals...)
			g.a.label(present)
			g.load(slot.slot, typ)
			g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
			g.unbox(*typ.elem)
			if err := g.emitFieldValueOwned(*typ.elem, standalone); err != nil {
				return err
			}
			g.a.gotoLabel(done)
		}
		g.a.setStack(append(base, fieldValueType().vinfo()))
		g.a.locals = append([]vinfo(nil), baseLocals...)
		g.a.label(done)
		g.declareUnion(typ)
		g.a.invoke(0xb6, fieldValueClass, "asOutcome", "()"+fieldValueType().descriptor(), true)
		return nil
	}
	if typ.kind == kindNil {
		g.a.checkcast("java/lang/Object")
	}
	g.box(typ)
	object := g.fieldTransportSlot(nilType(), standalone)
	g.a.astore(object.slot, "java/lang/Object")
	var done string
	var base, baseLocals []vinfo
	if typ.kind == kindFunc {
		done = g.fresh("field_function_leaf")
		base = append([]vinfo(nil), g.a.stack...)
		baseLocals = append([]vinfo(nil), g.a.locals...)
		ordinary, different := g.fresh("field_function_native"), g.fresh("field_function_other_contract")
		g.a.aload(object.slot)
		g.a.instanceof("able/prog/OpenCalls$Adapted")
		g.a.ifBranch(0x99, ordinary)
		g.a.aload(object.slot)
		g.a.checkcast("able/prog/OpenCalls$Adapted")
		g.a.invokeInterface("able/prog/OpenCalls$Adapted", "source", "()"+fieldValueType().descriptor())
		g.a.dup()
		g.a.getfield(fieldValueClass, "identity", "Ljava/lang/String;")
		g.a.ldcString(typeIdentity(typ))
		g.a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
		g.a.ifBranch(0x99, different)
		g.a.gotoLabel(done)
		g.a.setStack(append(append([]vinfo(nil), base...), fieldValueType().vinfo()))
		g.a.label(different)
		g.a.popCat1()
		g.a.setStack(base)
		g.a.label(ordinary)
	}
	if typ.kind == kindInterface && typ.class != errorClass {
		done = g.fresh("field_interface_leaf")
		base = append([]vinfo(nil), g.a.stack...)
		baseLocals = append([]vinfo(nil), g.a.locals...)
		for _, primitive := range fieldPatternPrimitives() {
			next := g.fresh("field_interface_type")
			g.a.aload(object.slot)
			g.a.checkcast(interfaceViewClass)
			g.a.invokeInterface(interfaceViewClass, "$typeIdentity", "()Ljava/lang/String;")
			g.a.ldcString(typeIdentity(primitive))
			g.a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
			g.a.ifBranch(0x99, next)
			g.a.aload(object.slot)
			g.a.checkcast(interfaceViewClass)
			g.a.invokeInterface(interfaceViewClass, "$payload", "()Ljava/lang/Object;")
			g.unbox(primitive)
			if err := g.emitFieldValueOwned(primitive, standalone, object); err != nil {
				return err
			}
			g.a.gotoLabel(done)
			g.a.setStack(base)
			g.a.locals = append([]vinfo(nil), baseLocals...)
			g.a.label(next)
		}
	}
	g.a.newObject(fieldValueClass)
	g.a.dup()
	g.a.aload(object.slot)
	if typ.kind == kindInterface && typ.class != errorClass {
		g.a.checkcast(interfaceViewClass)
		g.a.invokeInterface(interfaceViewClass, "$payload", "()Ljava/lang/Object;")
	}
	if typ.kind == kindInterface && typ.class != errorClass {
		g.a.aload(object.slot)
		g.a.checkcast(interfaceViewClass)
		g.a.invokeInterface(interfaceViewClass, "$typeIdentity", "()Ljava/lang/String;")
	} else {
		g.a.ldcString(typeIdentity(typ))
	}
	g.a.iconst(fieldValueKind(typ))
	g.a.iconst(boolInt(typ.unsigned))
	g.a.aload(object.slot)
	if typ.kind == kindInterface && typ.class != errorClass {
		g.a.checkcast(interfaceViewClass)
		g.a.invokeInterface(interfaceViewClass, "$payload", "()Ljava/lang/Object;")
	}
	g.a.invoke(0xb8, truthClass, "of", "(Ljava/lang/Object;)Z", false)
	if standalone {
		g.a.getstatic(semanticOwnerClass, "INSTANCE", "L"+semanticOwnerClass+";")
	} else {
		g.a.aload(0)
	}
	if len(formatters) != 0 {
		g.a.aload(formatters[0].slot)
	} else if typ.kind == kindFunc || typ.kind == kindPolyFunc {
		g.a.getstatic(fieldValueClass+"$FunctionText", "VALUE", "L"+fieldValueClass+"$FunctionText;")
	} else {
		g.a.aload(object.slot)
	}
	if standalone {
		g.a.ldcClass(g.semanticTypeOwner)
	} else {
		g.a.aload(0)
		g.a.invoke(0xb6, "java/lang/Object", "getClass", "()Ljava/lang/Class;", true)
	}
	g.a.invoke(0xb7, fieldValueClass, "<init>", "(Ljava/lang/Object;Ljava/lang/String;IZZL"+nominalFieldsClass+";Ljava/lang/Object;Ljava/lang/Class;)V", true)
	if err := g.attachSemanticView(typ, standalone); err != nil {
		return err
	}
	if done != "" {
		g.a.gotoLabel(done)
		g.a.setStack(append(base, fieldValueType().vinfo()))
		g.a.locals = append([]vinfo(nil), baseLocals...)
		g.a.label(done)
	}
	return nil
}
