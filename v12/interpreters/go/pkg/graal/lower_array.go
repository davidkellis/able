package graal

import "able/interpreter-go/pkg/ast"

type arrayLayout struct {
	className string
	elem      valType
	dataDesc  string
	loadOp    byte
	storeOp   byte
	primType  byte
	refClass  string
}

func layoutArray(className string, elem valType) arrayLayout {
	layout := arrayLayout{className: className, elem: elem, loadOp: 0x32, storeOp: 0x53}
	switch elem.kind {
	case kindFloat:
		layout.dataDesc, layout.loadOp, layout.storeOp, layout.primType = "[F", 0x30, 0x51, 6
	case kindDouble:
		layout.dataDesc, layout.loadOp, layout.storeOp, layout.primType = "[D", 0x31, 0x52, 7
	case kindLong:
		switch elem.bits() {
		case 8:
			layout.dataDesc, layout.loadOp, layout.storeOp, layout.primType = "[B", 0x33, 0x54, 8
		case 16:
			layout.dataDesc, layout.loadOp, layout.storeOp, layout.primType = "[S", 0x35, 0x56, 9
		case 32:
			layout.dataDesc, layout.loadOp, layout.storeOp, layout.primType = "[I", 0x2e, 0x4f, 10
		default:
			layout.dataDesc, layout.loadOp, layout.storeOp, layout.primType = "[J", 0x2f, 0x50, 11
		}
	case kindBool:
		layout.dataDesc = "[Z"
		layout.loadOp = 0x33
		layout.storeOp = 0x54
		layout.primType = 4
	default:
		layout.dataDesc = "[L" + elem.class + ";"
		layout.refClass = elem.class
	}
	return layout
}

func noteArrayType(arrays map[string]valType, typ valType) {
	if typ.kind == kindUnion {
		// A shared union carrier names its member Array classes in its
		// factory descriptors; each artifact must supply their images too.
		// Anonymous kernel unions cannot be recursive.
		if layout := unionValueLayout(typ); kernelUnion(layout) {
			for _, variant := range layout.variants {
				noteArrayType(arrays, variant)
			}
		}
		return
	}
	if typ.kind == kindFunc {
		for _, param := range functionShape(typ).params {
			noteArrayType(arrays, param)
		}
	}
	if typ.elem == nil {
		return
	}
	if typ.kind == kindArray {
		arrays[typ.class] = *typ.elem
	}
	noteArrayType(arrays, *typ.elem)
}

func (g *gen) trackArray(typ valType) valType {
	if g.arrays != nil {
		noteArrayType(g.arrays, typ)
	}
	return typ
}

func emitArrayClass(className string, elem valType) ([]byte, error) {
	layout := layoutArray(className, elem)
	pool := newConstPool()
	fields := []fieldInfo{
		{access: 0x0001, name: "data", desc: layout.dataDesc},
		{access: 0x0001, name: "size", desc: "I"},
	}
	init, err := emitArrayInit(pool, layout)
	if err != nil {
		return nil, err
	}
	adopt, err := emitArrayBackingInit(pool, layout)
	if err != nil {
		return nil, err
	}
	get, err := emitArrayGet(pool, layout)
	if err != nil {
		return nil, err
	}
	set, err := emitArraySet(pool, layout)
	if err != nil {
		return nil, err
	}
	size, err := emitArraySize(pool, layout)
	if err != nil {
		return nil, err
	}
	length, err := emitArrayLen(pool, layout)
	if err != nil {
		return nil, err
	}
	capacity, err := emitArrayCapacity(pool, layout)
	if err != nil {
		return nil, err
	}
	push, err := emitArrayPush(pool, layout)
	if err != nil {
		return nil, err
	}
	grow, err := emitArrayGrow(pool, layout)
	if err != nil {
		return nil, err
	}
	pop, err := emitArrayPop(pool, layout)
	if err != nil {
		return nil, err
	}
	first, err := emitArrayEnd(pool, layout, false)
	if err != nil {
		return nil, err
	}
	last, err := emitArrayEnd(pool, layout, true)
	if err != nil {
		return nil, err
	}
	optional, err := emitArrayOptionalGet(pool, layout)
	if err != nil {
		return nil, err
	}
	empty, err := emitArrayIsEmpty(pool, layout)
	if err != nil {
		return nil, err
	}
	clear, err := emitArrayClear(pool, layout)
	if err != nil {
		return nil, err
	}
	pushAll, err := emitArrayPushAll(pool, layout)
	if err != nil {
		return nil, err
	}
	reserve, err := emitArrayReserve(pool, layout)
	if err != nil {
		return nil, err
	}
	clone, err := emitArrayClone(pool, layout)
	if err != nil {
		return nil, err
	}
	slice, err := emitArraySlice(pool, layout)
	if err != nil {
		return nil, err
	}
	readSlot, err := emitArrayReadSlot(pool, layout)
	if err != nil {
		return nil, err
	}
	writeSlot, err := emitArrayWriteSlot(pool, layout)
	if err != nil {
		return nil, err
	}
	setResult, err := emitArraySetResult(pool, layout)
	if err != nil {
		return nil, err
	}
	refresh, err := emitArrayRefresh(pool, layout)
	if err != nil {
		return nil, err
	}
	image := &classImage{
		name:    layout.className,
		super:   "java/lang/Object",
		fields:  fields,
		methods: []methodInfo{init, adopt, get, set, setResult, size, length, capacity, push, grow, pop, first, last, optional, empty, clear, pushAll, reserve, clone, slice, readSlot, writeSlot, refresh},
		pool:    pool,
	}
	for _, emit := range []func(*constPool, arrayLayout) (methodInfo, error){emitArrayMetadataCapacity, emitArrayMetadataLength} {
		method, err := emit(pool, layout)
		if err != nil {
			return nil, err
		}
		image.methods = append(image.methods, method)
	}
	if arrayElementHasNil(elem) {
		factory, err := emitArrayNilElement(pool, layout)
		if err != nil {
			return nil, err
		}
		image.methods = append(image.methods, factory)
	}
	if openArrayClass(className) {
		image.fields = append(image.fields, fieldInfo{access: 0x0001, name: "view", desc: "Ljava/lang/Object;"})
		if image.methods, err = wrapOpenArrayMethods(pool, className, image.methods, openArraysNeeded); err != nil {
			return nil, err
		}
	}
	return image.bytes(), nil
}

func emitArrayInit(pool *constPool, layout arrayLayout) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	a.noteLocal(1, vinfo{kind: vtInt})
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.aload(0)
	a.iload(1)
	layout.newBacking(a)
	a.putfield(layout.className, "data", layout.dataDesc)
	a.aload(0)
	a.iload(1)
	a.putfield(layout.className, "size", "I")
	a.retV()
	return a.finish(0x0001, "<init>", "(I)V")
}

func (layout arrayLayout) newBacking(a *assembler) {
	if layout.refClass == "" {
		a.newPrimArray(layout.primType, layout.dataDesc)
		return
	}
	a.anewarray(layout.refClass)
}

func emitArrayGet(pool *constPool, layout arrayLayout) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	a.noteLocal(1, vinfo{kind: vtLong})
	emitArrayBounds(a, layout.className)
	a.aload(0)
	a.getfield(layout.className, "data", layout.dataDesc)
	a.lload(1)
	a.l2i()
	layout.loadElem(a)
	switch layout.elem.kind {
	case kindFloat, kindDouble:
		a.floatReturn(layout.elem.vinfo())
	case kindLong:
		a.lreturn()
	case kindBool:
		a.ireturn()
	default:
		a.areturn()
	}
	a.label("bad")
	emitIndexError(a, layout.className)
	return a.finish(0x0001, "get", "(J)"+layout.elem.descriptor())
}

func emitArraySet(pool *constPool, layout arrayLayout) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	a.noteLocal(1, vinfo{kind: vtLong})
	a.noteLocal(3, layout.elem.vinfo())
	emitArrayBounds(a, layout.className)
	a.aload(0)
	a.getfield(layout.className, "data", layout.dataDesc)
	a.lload(1)
	a.l2i()
	switch layout.elem.kind {
	case kindFloat, kindDouble:
		a.floatLoad(3, layout.elem.vinfo())
	case kindLong:
		a.lload(3)
	case kindBool:
		a.iload(3)
	default:
		a.aload(3)
	}
	layout.storeElem(a)
	a.retV()
	a.label("bad")
	emitIndexError(a, layout.className)
	return a.finish(0x0001, "set", "(J"+layout.elem.descriptor()+")V")
}

func emitArraySize(pool *constPool, layout arrayLayout) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	a.aload(0)
	a.getfield(layout.className, "size", "I")
	a.i2l()
	a.lreturn()
	return a.finish(0x0001, "size", "()J")
}

func emitArrayLen(pool *constPool, layout arrayLayout) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	a.aload(0)
	a.getfield(layout.className, "size", "I")
	a.i2l()
	a.lreturn()
	return a.finish(0x0001, "len", "()J")
}

func emitArrayCapacity(pool *constPool, layout arrayLayout) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	a.aload(0)
	a.getfield(layout.className, "data", layout.dataDesc)
	a.arraylength()
	a.i2l()
	a.lreturn()
	return a.finish(0x0001, "capacity", "()J")
}

func emitArrayPush(pool *constPool, layout arrayLayout) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	valueSlot := 1
	if layout.elem.kind == kindLong {
		a.noteLocal(1, vinfo{kind: vtLong})
	} else {
		a.noteLocal(1, layout.elem.vinfo())
	}
	a.aload(0)
	a.getfield(layout.className, "size", "I")
	a.aload(0)
	a.getfield(layout.className, "data", layout.dataDesc)
	a.arraylength()
	a.ifIcmp(0xa1, "fit")
	a.aload(0)
	a.invoke(0xb7, layout.className, "$grow", "()V", true)
	a.label("fit")
	a.aload(0)
	a.getfield(layout.className, "data", layout.dataDesc)
	a.aload(0)
	a.getfield(layout.className, "size", "I")
	switch layout.elem.kind {
	case kindFloat, kindDouble:
		a.floatLoad(valueSlot, layout.elem.vinfo())
	case kindLong:
		a.lload(valueSlot)
	case kindBool:
		a.iload(valueSlot)
	default:
		a.aload(valueSlot)
	}
	layout.storeElem(a)
	a.aload(0)
	a.dup()
	a.getfield(layout.className, "size", "I")
	a.iconst(1)
	a.iadd()
	a.putfield(layout.className, "size", "I")
	a.retV()
	return a.finish(0x0001, "push", "("+layout.elem.descriptor()+")V")
}

// Keep backing allocation outside the frequent append path. The kernel Array
// layout and its growth/aliasing behavior are shared by all element types.
func emitArrayGrow(pool *constPool, layout arrayLayout) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	a.aload(0)
	a.getfield(layout.className, "data", layout.dataDesc)
	a.aload(0)
	a.getfield(layout.className, "data", layout.dataDesc)
	a.arraylength()
	a.iconst(1)
	a.ishl()
	a.dup()
	a.iconst(4)
	a.ifIcmp(0xa2, "wide")
	a.popInt()
	a.iconst(4)
	a.label("wide")
	layout.newBacking(a)
	a.dupX1()
	a.iconst(0)
	a.swap()
	a.iconst(0)
	a.aload(0)
	a.getfield(layout.className, "size", "I")
	a.invoke(0xb8, "java/lang/System", "arraycopy", "(Ljava/lang/Object;ILjava/lang/Object;II)V", false)
	a.aload(0)
	a.swap()
	a.putfield(layout.className, "data", layout.dataDesc)
	a.retV()
	return a.finish(0x0002, "$grow", "()V")
}

func emitArrayPop(pool *constPool, layout arrayLayout) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	a.aload(0)
	a.getfield(layout.className, "size", "I")
	a.ifBranch(0x99, "empty")
	a.aload(0)
	a.dup()
	a.getfield(layout.className, "size", "I")
	a.iconst(1)
	a.isub()
	a.dupX1Cat1()
	a.putfield(layout.className, "size", "I")
	if layout.refClass != "" {
		a.dup()
	}
	a.aload(0)
	a.getfield(layout.className, "data", layout.dataDesc)
	a.swap()
	layout.loadElem(a)
	if layout.refClass != "" {
		a.swap()
		a.aload(0)
		a.getfield(layout.className, "data", layout.dataDesc)
		a.swap()
		a.aconstNull()
		a.checkcast(layout.refClass)
		layout.storeElem(a)
	}
	emitBoxedOutcome(a, layout.elem)
	a.areturn()
	a.label("empty")
	emitEmptyOutcome(a)
	a.areturn()
	return a.finish(0x0001, "pop", "()L"+outcomeClass+";")
}

func emitArrayEnd(pool *constPool, layout arrayLayout, last bool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	a.aload(0)
	a.getfield(layout.className, "size", "I")
	a.ifBranch(0x99, "empty")
	a.aload(0)
	a.getfield(layout.className, "data", layout.dataDesc)
	if last {
		a.aload(0)
		a.getfield(layout.className, "size", "I")
		a.iconst(1)
		a.isub()
	} else {
		a.iconst(0)
	}
	layout.loadElem(a)
	emitBoxedOutcome(a, layout.elem)
	a.areturn()
	a.label("empty")
	emitEmptyOutcome(a)
	a.areturn()
	name := "first"
	if last {
		name = "last"
	}
	return a.finish(0x0001, name, "()L"+outcomeClass+";")
}

func emitBoxedOutcome(a *assembler, elem valType) {
	switch elem.kind {
	case kindFloat:
		a.invoke(0xb8, "java/lang/Float", "valueOf", "(F)Ljava/lang/Float;", false)
	case kindDouble:
		a.invoke(0xb8, "java/lang/Double", "valueOf", "(D)Ljava/lang/Double;", false)
	case kindLong:
		a.invoke(0xb8, "java/lang/Long", "valueOf", "(J)Ljava/lang/Long;", false)
	case kindBool:
		a.invoke(0xb8, "java/lang/Boolean", "valueOf", "(Z)Ljava/lang/Boolean;", false)
	}
	a.newObject(outcomeClass)
	a.dup()
	a.invoke(0xb7, outcomeClass, "<init>", "()V", true)
	a.dupX1()
	a.iconst(1)
	a.putfield(outcomeClass, "ok", "Z")
	a.swap()
	a.dupX1()
	a.swap()
	a.putfield(outcomeClass, "value", "Ljava/lang/Object;")
}

func emitEmptyOutcome(a *assembler) {
	a.newObject(outcomeClass)
	a.dup()
	a.invoke(0xb7, outcomeClass, "<init>", "()V", true)
}

func emitArrayOptionalGet(pool *constPool, layout arrayLayout) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	a.noteLocal(1, vinfo{kind: vtLong})
	a.lload(1)
	a.lconst(0)
	a.lcmp()
	a.ifBranch(0x9b, "miss")
	a.lload(1)
	a.aload(0)
	a.getfield(layout.className, "size", "I")
	a.i2l()
	a.lcmp()
	a.ifBranch(0x9c, "miss")
	a.aload(0)
	a.getfield(layout.className, "data", layout.dataDesc)
	a.lload(1)
	a.l2i()
	layout.loadElem(a)
	emitBoxedOutcome(a, layout.elem)
	a.areturn()
	a.label("miss")
	emitEmptyOutcome(a)
	a.areturn()
	return a.finish(0x0001, "get_option", "(J)L"+outcomeClass+";")
}

func emitArrayIsEmpty(pool *constPool, layout arrayLayout) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	a.aload(0)
	a.getfield(layout.className, "size", "I")
	a.ifBranch(0x99, "empty")
	a.iconst(0)
	a.ireturn()
	a.label("empty")
	a.iconst(1)
	a.ireturn()
	return a.finish(0x0001, "is_empty", "()Z")
}

func emitArrayClear(pool *constPool, layout arrayLayout) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	if layout.refClass != "" {
		a.iconst(0)
		a.istore(1)
		a.label("cnext")
		a.iload(1)
		a.aload(0)
		a.getfield(layout.className, "size", "I")
		a.ifIcmp(0xa2, "cdone")
		a.aload(0)
		a.getfield(layout.className, "data", layout.dataDesc)
		a.iload(1)
		a.aconstNull()
		a.checkcast(layout.refClass)
		layout.storeElem(a)
		a.iload(1)
		a.iconst(1)
		a.iadd()
		a.istore(1)
		a.gotoLabel("cnext")
		a.setStack(nil)
		a.label("cdone")
	}
	a.aload(0)
	a.iconst(0)
	a.putfield(layout.className, "size", "I")
	a.retV()
	return a.finish(0x0001, "clear", "()V")
}

func emitArrayPushAll(pool *constPool, layout arrayLayout) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	a.noteLocal(1, vinfo{kind: vtObject, class: layout.className})
	a.aload(1)
	a.getfield(layout.className, "data", layout.dataDesc)
	a.astore(2, layout.dataDesc)
	a.aload(1)
	a.getfield(layout.className, "size", "I")
	a.istore(3)
	a.iconst(0)
	a.istore(4)
	a.iconst(0)
	a.istore(5)
	a.iconst(0)
	a.istore(6)
	a.iload(3)
	a.ifBranch(0x99, "empty")
	a.aload(0)
	a.getfield(layout.className, "size", "I")
	a.iload(3)
	a.iadd()
	a.istore(4)
	a.aload(0)
	a.getfield(layout.className, "data", layout.dataDesc)
	a.arraylength()
	a.istore(5)
	a.iload(5)
	a.iload(4)
	a.ifIcmp(0xa2, "fit")
	a.iload(5)
	a.iconst(1)
	a.ishl()
	a.istore(6)
	a.iload(6)
	a.iconst(4)
	a.ifIcmp(0xa2, "wide")
	a.iconst(4)
	a.istore(6)
	a.label("wide")
	a.iload(6)
	a.iload(4)
	a.ifIcmp(0xa2, "copyold")
	a.iload(4)
	a.istore(6)
	a.label("copyold")
	a.iload(6)
	a.aload(0)
	a.getfield(layout.className, "data", layout.dataDesc)
	a.swap()
	layout.newBacking(a)
	a.dupX1()
	a.iconst(0)
	a.swap()
	a.iconst(0)
	a.aload(0)
	a.getfield(layout.className, "size", "I")
	a.invoke(0xb8, "java/lang/System", "arraycopy", "(Ljava/lang/Object;ILjava/lang/Object;II)V", false)
	a.aload(0)
	a.swap()
	a.putfield(layout.className, "data", layout.dataDesc)
	a.label("fit")
	a.aload(2)
	a.iconst(0)
	a.aload(0)
	a.getfield(layout.className, "data", layout.dataDesc)
	a.aload(0)
	a.getfield(layout.className, "size", "I")
	a.iload(3)
	a.invoke(0xb8, "java/lang/System", "arraycopy", "(Ljava/lang/Object;ILjava/lang/Object;II)V", false)
	a.aload(0)
	a.dup()
	a.getfield(layout.className, "size", "I")
	a.iload(3)
	a.iadd()
	a.putfield(layout.className, "size", "I")
	a.retV()
	a.label("empty")
	a.retV()
	return a.finish(0x0001, "push_all", "(L"+layout.className+";)V")
}

func emitArrayBounds(a *assembler, className string) {
	a.lload(1)
	a.lconst(0)
	a.lcmp()
	a.ifBranch(0x9b, "bad")
	a.lload(1)
	a.aload(0)
	a.getfield(className, "size", "I")
	a.i2l()
	a.lcmp()
	a.ifBranch(0x9c, "bad")
}

func emitIndexError(a *assembler, arrayClass string) {
	a.newObject(indexErrorClass)
	a.dup()
	a.invoke(0xb7, indexErrorClass, "<init>", "()V", true)
	a.dup()
	a.lload(1)
	a.putfield(indexErrorClass, "index", "J")
	a.dup()
	a.aload(0)
	a.getfield(arrayClass, "size", "I")
	a.i2l()
	a.putfield(indexErrorClass, "length", "J")
	a.newObject(raisedClass)
	a.dupX1()
	a.swap()
	a.invoke(0xb7, raisedClass, "<init>", "(Ljava/lang/Object;)V", true)
	a.athrow()
}

func emitIndexValue(a *assembler, arrayClass string) {
	a.newObject(indexErrorClass)
	a.dup()
	a.invoke(0xb7, indexErrorClass, "<init>", "()V", true)
	a.dup()
	a.lload(1)
	a.putfield(indexErrorClass, "index", "J")
	a.dup()
	a.aload(0)
	a.getfield(arrayClass, "size", "I")
	a.i2l()
	a.putfield(indexErrorClass, "length", "J")
}

func (g *gen) emitArrayLiteral(expr *ast.ArrayLiteral) (valType, error) {
	array, err := g.arrayLiteralType(expr)
	if err != nil {
		return valType{}, err
	}
	if array.kind == kindNever {
		return g.emitExpr(expr.Elements[0])
	}
	elem := *array.elem
	g.a.newObject(array.class)
	g.a.dup()
	g.a.iconst(len(expr.Elements))
	g.a.invoke(0xb7, array.class, "<init>", "(I)V", true)
	if chunked, err := g.emitChunkedArrayLiteral(expr, array); chunked || err != nil {
		return array, err
	}
	for i, element := range expr.Elements {
		g.a.dup()
		g.a.lconst(int64(i))
		got, err := g.emitExpected(element, elem)
		if err != nil {
			return valType{}, err
		}
		if err := g.coerce(got, elem, element); err != nil {
			return valType{}, err
		}
		g.a.invoke(0xb6, array.class, "set", "(J"+elem.descriptor()+")V", true)
	}
	return array, nil
}

func (g *gen) emitIndex(expr *ast.IndexExpression) (valType, error) {
	defer g.withoutValueContext()()
	if g.openIndexReceiver(expr) {
		return g.emitOpenIndexRead(expr)
	}
	if typ, handled, err := g.emitScalarIndex(expr, nil); handled || err != nil {
		return typ, err
	}
	if candidate, value, found, err := g.indexReadMethod(expr); found || err != nil {
		if err != nil {
			return valType{}, err
		}
		if _, err := g.emitExpr(expr.Object); err != nil {
			return valType{}, err
		}
		return g.emitProtocolMethod(candidate, value, expr)
	}
	obj, err := g.emitExpr(expr.Object)
	if err != nil {
		return valType{}, err
	}
	if obj.kind != kindArray || obj.elem == nil {
		return valType{}, g.fail(expr, "indexing requires an array")
	}
	index, err := g.emitExpected(expr.Index, longType())
	if err != nil {
		return valType{}, err
	}
	if index.kind != kindLong {
		return valType{}, g.fail(expr.Index, "an array index must be i64")
	}
	if g.propagatingIndex == expr {
		return g.emitPropagatingArrayRead(obj, expr)
	}
	return g.emitNativeArrayRead(obj, expr, false)
}

func (g *gen) emitArrayCall(mem *ast.MemberAccessExpression, call *ast.FunctionCall, asValue bool) (valType, error) {
	if typ, handled, err := g.emitTrimmedAffix(mem, call); handled {
		return typ, err
	}
	if typ, handled, err := g.emitPrivateArrayAppend(call); handled || err != nil {
		return typ, err
	}
	if typ, handled, err := g.emitScalarTextLength(mem, call); handled || err != nil {
		return typ, err
	}
	if typ, handled := g.emitScalarArrayMetadata(call); handled {
		return typ, nil
	}
	args := call.Arguments
	name, ok := mem.Member.(*ast.Identifier)
	if !ok {
		return valType{}, g.fail(mem, "method name must be an identifier")
	}
	if typ, ok, err := g.emitSyncCall(mem, name.Name, args); ok || err != nil {
		return typ, err
	}
	if typ, ok, err := g.emitDynStatic(mem, name.Name, args); ok || err != nil {
		return typ, err
	}
	if rewritten, member, ok := g.typeQualifiedSelfCall(mem, call); ok {
		return g.emitArrayCall(member, rewritten, asValue)
	}
	if typ, ok, err := g.emitStaticStructCall(mem, name.Name, args, call.TypeArguments); ok || err != nil {
		return typ, err
	}
	obj, err := g.emitMemberReceiver(mem, call)
	if err != nil {
		return valType{}, err
	}
	if _, ok := rangeStructType(obj); ok {
		if obj, err = g.emitRangeStruct(obj, mem); err != nil {
			return valType{}, err
		}
	}
	if typ, found, err := g.emitMemberCallable(obj, name.Name, args, call.TypeArguments, mem); found || err != nil {
		return typ, err
	}
	if obj.kind == kindLong || obj.kind == kindWide {
		return g.emitIntMethod(obj, name.Name, args, call.TypeArguments, mem)
	}
	if obj.kind == kindFuture {
		return g.emitFutureMethod(obj, name.Name, args, mem)
	}
	if obj.kind == kindChannel || obj.kind == kindMutex {
		return g.emitSyncMethod(obj, name.Name, args, call)
	}
	if obj.kind == kindDyn {
		return g.emitDynMethod(name.Name, args, mem)
	}
	if obj.kind == kindUnion {
		return g.emitUnionMethod(obj, name.Name, args, call.TypeArguments, mem)
	}
	if obj.kind == kindString {
		return g.emitStringMethod(obj, name.Name, args, call.TypeArguments, mem)
	}
	if obj.class == graphemeEmitClass || obj.kind == kindIter {
		return g.emitStrIterCall(obj, name.Name, args, mem)
	}
	if obj.kind != kindArray || obj.elem == nil {
		return g.emitValueMethod(obj, name.Name, args, call.TypeArguments, mem)
	}
	return g.emitArrayMethod(obj, name.Name, args, mem, asValue)
}

func (g *gen) emitArrayMethod(obj valType, name string, args []ast.Expression, mem *ast.MemberAccessExpression, asValue bool) (valType, error) {
	defer g.withoutValueContext()()
	switch name {
	case "size", "len":
		if len(args) != 0 {
			return valType{}, g.fail(mem, "%s expects no arguments", name)
		}
		g.a.invoke(0xb6, obj.class, name, "()J", true)
		return arrayCountType(name), nil
	case "capacity":
		if len(args) != 0 {
			return valType{}, g.fail(mem, "capacity expects no arguments")
		}
		g.a.invoke(0xb6, obj.class, "capacity", "()J", true)
		return arrayCountType(name), nil
	case "push":
		if len(args) != 1 {
			return valType{}, g.fail(mem, "push expects one argument")
		}
		got, err := g.emitExpected(args[0], *obj.elem)
		if err != nil {
			return valType{}, err
		}
		if err := g.coerce(got, *obj.elem, args[0]); err != nil {
			return valType{}, err
		}
		g.a.invoke(0xb6, obj.class, "push", "("+obj.elem.descriptor()+")V", true)
		return valType{kind: kindVoid}, nil
	case "pop", "first", "last":
		if len(args) != 0 {
			return valType{}, g.fail(mem, "%s expects no arguments", name)
		}
		g.a.invoke(0xb6, obj.class, name, "()L"+outcomeClass+";", true)
		return outcomeType(kindOption, *obj.elem), nil
	case "get":
		if len(args) != 1 {
			return valType{}, g.fail(mem, "get expects one argument")
		}
		index, err := g.emitExpr(args[0])
		if err != nil {
			return valType{}, err
		}
		if index.kind != kindLong {
			return valType{}, g.fail(args[0], "an array index must be i64")
		}
		g.a.invoke(0xb6, obj.class, "get_option", "(J)L"+outcomeClass+";", true)
		return outcomeType(kindOption, *obj.elem), nil
	case "is_empty":
		if len(args) != 0 {
			return valType{}, g.fail(mem, "is_empty expects no arguments")
		}
		g.a.invoke(0xb6, obj.class, "is_empty", "()Z", true)
		return boolType(), nil
	case "clear":
		if len(args) != 0 {
			return valType{}, g.fail(mem, "clear expects no arguments")
		}
		g.a.invoke(0xb6, obj.class, "clear", "()V", true)
		return valType{kind: kindVoid}, nil
	case "refresh_metadata":
		if len(args) != 0 {
			return valType{}, g.fail(mem, "refresh_metadata expects no arguments")
		}
		g.a.invoke(0xb6, obj.class, "refresh_metadata", "()V", true)
		return valType{kind: kindVoid}, nil
	case "push_all":
		if len(args) != 1 {
			return valType{}, g.fail(mem, "push_all expects one argument")
		}
		got, err := g.emitExpr(args[0])
		if err != nil {
			return valType{}, err
		}
		if !got.same(obj) {
			return valType{}, g.fail(args[0], "push_all expects the same array type")
		}
		g.a.invoke(0xb6, obj.class, "push_all", "(L"+obj.class+";)V", true)
		return valType{kind: kindVoid}, nil
	case "reserve":
		if len(args) != 1 {
			return valType{}, g.fail(mem, "reserve expects one argument")
		}
		if err := g.emitKernelArrayCount(args[0]); err != nil {
			return valType{}, err
		}
		g.a.invoke(0xb6, obj.class, "reserve", "(J)V", true)
		return valType{kind: kindVoid}, nil
	case "clone_shallow":
		if len(args) != 0 {
			return valType{}, g.fail(mem, "clone_shallow expects no arguments")
		}
		g.a.invoke(0xb6, obj.class, "clone_shallow", "()L"+obj.class+";", true)
		return obj, nil
	case "set":
		if len(args) != 2 {
			return valType{}, g.fail(mem, "set expects an index and a value")
		}
		index, err := g.emitExpected(args[0], integerType(32, false))
		if err != nil {
			return valType{}, err
		}
		if index.kind != kindLong {
			return valType{}, g.fail(args[0], "an array index must be i64")
		}
		got, err := g.emitExpected(args[1], *obj.elem)
		if err != nil {
			return valType{}, err
		}
		if err := g.coerce(got, *obj.elem, args[1]); err != nil {
			return valType{}, err
		}
		g.a.invoke(0xb6, obj.class, "set_result", "(J"+obj.elem.descriptor()+")L"+outcomeClass+";", true)
		return outcomeType(kindResult, unitType()), nil
	case "slice":
		if len(args) != 2 {
			return valType{}, g.fail(mem, "slice expects a start and an end")
		}
		start, err := g.emitExpr(args[0])
		if err != nil {
			return valType{}, err
		}
		if start.kind != kindLong {
			return valType{}, g.fail(args[0], "an array index must be i64")
		}
		end, err := g.emitExpr(args[1])
		if err != nil {
			return valType{}, err
		}
		if end.kind != kindLong {
			return valType{}, g.fail(args[1], "an array index must be i64")
		}
		g.a.invoke(0xb6, obj.class, "slice", "(JJ)L"+obj.class+";", true)
		return obj, nil
	case "read_slot", "write_slot":
		return g.emitArraySlotMethod(obj, name, args, mem)
	default:
		return valType{}, g.fail(mem, "array method %s is not lowered yet", name)
	}
}

func (a *assembler) isub() {
	a.pop(vtInt)
	a.pop(vtInt)
	a.u8(0x64)
	a.push(vinfo{kind: vtInt})
}

func (a *assembler) ishl() {
	a.pop(vtInt)
	a.pop(vtInt)
	a.u8(0x78)
	a.push(vinfo{kind: vtInt})
}

func (a *assembler) dupX1Cat1() {
	top := a.pop(-1)
	under := a.pop(-1)
	if a.slotWidth(top) == 2 || a.slotWidth(under) == 2 {
		panic("dup_x1 needs category-1 values")
	}
	a.push(top)
	a.push(under)
	a.push(top)
	a.u8(0x5a)
}

func (g *gen) emitArrayRest(p *ast.ArrayPattern, src binding) error {
	if p.RestPattern == nil {
		return nil
	}
	id, ok := p.RestPattern.(*ast.Identifier)
	if !ok || id.Name == "_" {
		return nil
	}
	rest, ok := g.patBind[id]
	if !ok || src.typ.elem == nil {
		return g.fail(p, "missing rest binding")
	}
	return g.copyArrayTail(src, rest, len(p.Elements), p)
}
