package graal

import "strconv"

const assignmentMismatchClass = "able/prog/AssignmentMismatch"

// Each nominal class owns the checked conversion and native store for its
// fields, including private/generic fields whose producer is a retired loader.
func emitNominalFieldAssignment(pool *constPool, layout *structLayout) (methodInfo, error) {
	previous := currentTypes()
	defer previous.activate()
	var home *pkgScope
	if activeGlobals != nil {
		home = activeGlobals.home
	}
	if layout.template != nil && layout.template.home != nil {
		home = layout.template.home
	}
	base := &gen{subst: layout.subst, preserveRuntimeCodec: runtimeNominalCodec(layout), nominalClass: layout.className}
	if home != nil {
		home.types.activate()
		base.file, base.structs, base.ifaces = home.full, home.structs, home.ifaces
		base.fn = &fnSig{home: home}
	}
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	a.noteLocal(1, stringType().vinfo())
	a.noteLocal(2, fieldValueType().vinfo())
	context := base.callableConversionContext(a, 3)
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	locals := append([]vinfo(nil), a.locals...)
	for index, field := range layout.fields {
		next := context.fresh("field_write_next")
		a.aload(1)
		name := field.name
		if layout.positional {
			name = strconv.Itoa(index)
		}
		a.ldcString(name)
		a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
		a.ifBranch(0x99, next)
		start, end, mismatch := context.fresh("field_write_conversion"), context.fresh("field_write_converted"), context.fresh("field_write_check")
		a.label(start)
		a.aload(2)
		context.adoptBoundaryIntegerWith(field.typ, "assign")
		if err := context.coerceFieldAssignment(field.typ); err != nil {
			return methodInfo{}, err
		}
		a.label(end)
		a.catchRange(start, end, mismatch, assignmentMismatchClass)
		value := context.allocDynamicCallStage(field.typ)
		context.store(value.slot, field.typ)
		a.aload(0)
		context.load(value.slot, field.typ)
		context.putStructField(layout.className, field.name, field.typ)
		context.load(value.slot, field.typ)
		if err := context.emitFieldValue(field.typ); err != nil {
			return methodInfo{}, err
		}
		a.areturn()
		a.setStack([]vinfo{{kind: vtObject, class: assignmentMismatchClass}})
		a.locals = append([]vinfo(nil), locals...)
		a.label(mismatch)
		a.popCat1()
		if err := context.emitTypedMatchError(field.typ, binding{slot: 2, typ: fieldValueType()}); err != nil {
			return methodInfo{}, err
		}
		a.setStack(nil)
		a.locals = append([]vinfo(nil), locals...)
		a.label(next)
	}
	a.aconstNull()
	a.checkcast(fieldValueClass)
	a.areturn()
	return a.finish(0x0001, "$assignField", methodDesc([]valType{stringType(), fieldValueType()}, fieldValueType()))
}

func (g *gen) coerceFieldAssignment(want valType) error {
	if want.kind == kindUnit || g.assignable(fieldValueType(), want) {
		return g.coerce(fieldValueType(), want, nil)
	}
	return g.projectSemantic(want, nil, true)
}
