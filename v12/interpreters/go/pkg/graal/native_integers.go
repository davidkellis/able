package graal

const nativeIntegersClass = "able/prog/NativeIntegers"

// checkedArithmetic is an operation of the runtime's Numerics on two integers
// of typ: "add", "subtract" or "multiply". Native executables get short code
// for the one width instead (NativeIntegers.java says why).
func (g *gen) checkedArithmetic(operation string, typ valType) {
	switch {
	case !nativeImage:
		g.integerShape(typ)
		g.a.invoke(0xb8, "able/prog/Numerics", operation, "(JJIZ)J", false)
		return
	case typ.bits() == 64 && typ.unsigned:
		g.a.invoke(0xb8, nativeIntegersClass, operation+"Unsigned", "(JJ)J", false)
		return
	case typ.bits() == 64:
		g.a.invoke(0xb8, "java/lang/Math", operation+"Exact", "(JJ)J", false)
		return
	}
	// The operands have at most 32 bits. No result wraps, except that the
	// largest products of two u32 look negative, which the check refuses.
	switch operation {
	case "add":
		g.a.ladd()
	case "subtract":
		g.a.lsub()
	default:
		g.a.lmul()
	}
	g.checkIntegerRange(typ)
}

// checkNativeInteger checks the integer on the stack against the range of typ,
// which has fewer than 64 bits.
func (g *gen) checkNativeInteger(typ valType) {
	switch bits := typ.bits(); {
	case typ.unsigned:
		g.a.lconst(0)
		g.a.lconst(1<<bits - 1)
	case bits == 32:
		g.a.invoke(0xb8, nativeIntegersClass, "int32", "(J)J", false)
		return
	default:
		g.a.lconst(-1 << (bits - 1))
		g.a.lconst(1<<(bits-1) - 1)
	}
	g.a.invoke(0xb8, nativeIntegersClass, "within", "(JJJ)J", false)
}

// wrapInteger is a cast between integers: the value modulo the width of typ.
func (g *gen) wrapInteger(typ valType) {
	switch bits := typ.bits(); {
	case !nativeImage:
		g.integerShape(typ)
		g.a.invoke(0xb8, "able/prog/Numerics", "castInteger", "(JIZ)J", false)
	case bits == 64:
	case typ.unsigned:
		g.a.lconst(1<<bits - 1)
		g.a.land()
	default:
		g.a.iconst(64 - bits)
		g.a.lshl()
		g.a.iconst(64 - bits)
		g.a.lshr()
	}
}
