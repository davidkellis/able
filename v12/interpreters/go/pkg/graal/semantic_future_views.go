package graal

func emitSemanticViewInit(pool *constPool, class string, publish ...func(*assembler)) ([]methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.retV()
	init, err := a.finish(0x0002, "<init>", "()V")
	if err != nil {
		return nil, err
	}
	a = newAssembler(pool)
	a.newObject(class)
	a.dup()
	a.invoke(0xb7, class, "<init>", "()V", true)
	a.putstatic(class, "INSTANCE", "L"+class+";")
	for _, emit := range publish {
		emit(a)
	}
	a.retV()
	clinit, err := a.finish(0x0008, "<clinit>", "()V")
	if err != nil {
		return nil, err
	}
	return []methodInfo{init, clinit}, nil
}
