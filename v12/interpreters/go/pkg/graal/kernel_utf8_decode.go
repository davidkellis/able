package graal

func emitKernelUTF8Decode(pool *constPool) (methodInfo, error) {
	array := arrayType(integerType(8, true))
	a := newAssembler(pool)
	a.noteLocal(0, array.vinfo())
	a.aload(0)
	a.getfield(array.class, "data", "[B")
	a.aload(0)
	a.getfield(array.class, "size", "I")
	a.invoke(0xb8, "able/prog/UnicodeFold", "decode", "([BI)Ljava/lang/String;", false)
	a.areturn()
	return a.finish(0x0009, "kernel_decode_utf8", "("+array.descriptor()+")Ljava/lang/String;")
}
