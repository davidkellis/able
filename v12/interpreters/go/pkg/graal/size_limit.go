package graal

const (
	sizesClass     = "able/prog/Sizes"
	limitsClass    = "able/prog/Limits"
	wideTextLimit  = 1<<30 - 1 // Sizes.WIDE_TEXT_LIMIT
	arraySizeLimit = 1<<31 - 8 // Sizes.LIMIT
	stringPairDesc = "(Ljava/lang/String;Ljava/lang/String;)Ljava/lang/String;"
)

// Sizes are i64 and storage is a Java array indexed by int. Everything that
// allocates for a requested size goes through these methods of Limits, so a
// size above the limit raises an Error instead of wrapping. Every
// array class names it, so it is in the runtime inventory (runtime_abi.go) and
// refers to nothing but the error it raises: dynamic code shares an array class
// only when it can share everything the class names.
func emitLimitsClass() ([]byte, error) {
	image := &classImage{name: limitsClass, super: "java/lang/Object", pool: newConstPool()}
	for _, emit := range []func(*constPool) (methodInfo, error){emitArrayRoom, emitArrayCapacityCheck, emitStringConcat} {
		method, err := emit(image.pool)
		if err != nil {
			return nil, err
		}
		image.methods = append(image.methods, method)
	}
	return image.bytes(), nil
}

// emitArrayRoom writes arrayRoom(needed, capacity): the capacity to grow to.
func emitArrayRoom(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtLong})
	a.noteLocal(2, vinfo{kind: vtInt})
	a.lload(0)
	a.iload(2)
	a.invoke(0xb8, sizesClass, "grown", "(JI)I", false)
	a.istore(2)
	a.iload(2)
	a.ifBranch(0x9b, "over")
	a.iload(2)
	a.ireturn()
	a.setStack(nil)
	a.label("over")
	emitArrayLimitError(a)
	return a.finish(0x0009, "arrayRoom", "(JI)I")
}

// emitArrayCapacityCheck writes arrayCapacity(asked): asked as an int.
func emitArrayCapacityCheck(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtLong})
	a.lload(0)
	a.lconst(0)
	a.lcmp()
	a.ifBranch(0x9c, "nonnegative")
	emitArrayBufferError(a, "capacity must be a non-negative integer")
	a.label("nonnegative")
	a.lload(0)
	a.lconst(arraySizeLimit)
	a.lcmp()
	a.ifBranch(0x9d, "over")
	a.lload(0)
	a.l2i()
	a.ireturn()
	a.setStack(nil)
	a.label("over")
	emitArrayLimitError(a)
	return a.finish(0x0009, "arrayCapacity", "(J)I")
}

func emitArrayLimitError(a *assembler) {
	a.lload(0)
	a.invoke(0xb8, sizesClass, "arrayMessage", "(J)Ljava/lang/String;", false)
	emitRaisedText(a)
}

// emitStringConcat writes concat(left, right).
func emitStringConcat(pool *constPool) (methodInfo, error) {
	text := vinfo{kind: vtObject, class: "java/lang/String"}
	a := newAssembler(pool)
	a.noteLocal(0, text)
	a.noteLocal(1, text)
	a.aload(0)
	a.invoke(0xb6, "java/lang/String", "length", "()I", true)
	a.i2l()
	a.aload(1)
	a.invoke(0xb6, "java/lang/String", "length", "()I", true)
	a.i2l()
	a.ladd()
	a.lconst(wideTextLimit)
	a.lcmp()
	a.ifBranch(0x9d, "long")
	a.label("fits")
	a.aload(0)
	a.aload(1)
	a.invoke(0xb6, "java/lang/String", "concat", "(Ljava/lang/String;)Ljava/lang/String;", true)
	a.areturn()
	a.setStack(nil)
	a.label("long")
	a.aload(0)
	a.aload(1)
	a.invoke(0xb8, sizesClass, "textFailure", stringPairDesc, false)
	a.dup()
	a.ifNonNull("over")
	a.popCat1()
	a.gotoLabel("fits")
	a.setStack([]vinfo{text})
	a.label("over")
	emitRaisedText(a)
	return a.finish(0x0009, "concat", stringPairDesc)
}

// emitRaisedText raises an Error whose message is the String on the stack.
func emitRaisedText(a *assembler) {
	a.newObject("able/prog/MessageError")
	a.dup()
	a.invoke(0xb7, "able/prog/MessageError", "<init>", "()V", true)
	a.dupX1()
	a.swap()
	a.putfield("able/prog/MessageError", "message", "Ljava/lang/String;")
	a.newObject(raisedClass)
	a.dupX1()
	a.swap()
	a.invoke(0xb7, raisedClass, "<init>", "(Ljava/lang/Object;)V", true)
	a.athrow()
}
