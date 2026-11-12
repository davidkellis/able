package graal

const indexRangesClass = "able/prog/IndexRanges"

func (g *gen) semanticIndexRange(pool *constPool, typ valType) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, nilType().vinfo())
	a.noteLocal(1, fieldValueType().vinfo())
	a.aload(1)
	a.invoke(0xb6, fieldValueClass, "capturedView", "()Ljava/lang/Object;", true)
	a.checkcast(typ.class)
	a.astore(2, typ.class)
	a.newObject(indexRangesClass)
	a.dup()
	a.aload(2)
	a.getfield(typ.class, "data", "[J")
	a.aload(2)
	a.getfield(typ.class, "size", "I")
	a.invoke(0xb7, indexRangesClass, "<init>", "([JI)V", true)
	a.areturn()
	return a.finish(0x0001, "longArray", "("+fieldValueType().descriptor()+")L"+indexRangesClass+";")
}
