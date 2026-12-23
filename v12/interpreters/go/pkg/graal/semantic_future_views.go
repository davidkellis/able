package graal

// Preserve the task as a handle in storage. Only a value consumer invokes this
// producer-owned decoder; it reads the same memoized task and payload ABI.
func emitSemanticFutureView(pool *constPool, class string, typ valType) ([]methodInfo, error) {
	methods, err := emitSemanticViewInit(pool, class)
	if err != nil {
		return nil, err
	}
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, nilType().vinfo())
	context := (&gen{}).callableConversionContext(a, 2)
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	a.aload(1)
	a.checkcast(typ.class)
	payload := valueType(typ.futureResult())
	if err := context.joinFuture(payload); err != nil {
		return nil, err
	}
	if err := context.emitSemanticValue(payload); err != nil {
		return nil, err
	}
	a.areturn()
	observe, err := a.finish(0x0001, "observe", "(Ljava/lang/Object;)"+fieldValueType().descriptor())
	if err != nil {
		return nil, err
	}
	members, err := emitSemanticFutureMembers(pool, class, typ)
	return append(append(methods, observe), members...), err
}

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
