package graal

func emitGeneratorDirectMethods(pool *constPool, family *generatorFamily) ([]methodInfo, error) {
	class, resume, elem := family.typ.class, family.resumeType, *family.typ.elem
	a := newAssembler(pool)
	a.noteLocal(0, family.typ.vinfo())
	a.noteLocal(1, resume.vinfo())
	a.aload(0)
	a.invoke(0xb7, generatorRuntimeClass, "<init>", "()V", true)
	a.aload(0)
	a.aload(1)
	a.putfield(class, "resume", resume.descriptor())
	a.retV()
	init, err := a.finish(0x0001, "<init>", "("+resume.descriptor()+")V")
	if err != nil {
		return nil, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, family.typ.vinfo())
	a.aload(0)
	a.getfield(class, "resume", resume.descriptor())
	a.ifNonNull("direct")
	a.iconst(0)
	a.ireturn()
	a.setStack(nil)
	a.label("direct")
	a.iconst(1)
	a.ireturn()
	direct, err := a.finish(0x0004, "direct", "()Z")
	if err != nil {
		return nil, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, family.typ.vinfo())
	a.aload(0)
	a.getfield(class, "resume", resume.descriptor())
	a.aload(0)
	a.invokeInterface(resume.class, "call", "("+family.typ.descriptor()+")Z")
	a.ireturn()
	step, err := a.finish(0x0004, "step", "()Z")
	if err != nil {
		return nil, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, family.typ.vinfo())
	a.noteLocal(1, elem.vinfo())
	a.aload(0)
	a.invoke(0xb6, generatorRuntimeClass, "requireActive", "()V", true)
	a.aload(0)
	loadPartialLocal(a, 1, elem)
	a.putfield(class, "value", elem.descriptor())
	a.retV()
	put, err := a.finish(0x0001, "$put", "("+elem.descriptor()+")V")
	if err != nil {
		return nil, err
	}
	return []methodInfo{init, direct, step, put}, nil
}
