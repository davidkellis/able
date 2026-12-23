package graal

import "able/interpreter-go/pkg/ast"

func stringIterName(expr ast.Expression) (string, ast.Expression, bool) {
	call, ok := expr.(*ast.FunctionCall)
	if !ok || len(call.Arguments) != 0 || len(call.TypeArguments) != 0 {
		return "", nil, false
	}
	mem, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok || mem == nil || mem.Safe {
		return "", nil, false
	}
	id, ok := mem.Member.(*ast.Identifier)
	if !ok || (id.Name != "chars" && id.Name != "bytes" && id.Name != "graphemes") {
		return "", nil, false
	}
	return id.Name, mem.Object, true
}

func (g *gen) scanStringFor(loop *ast.ForLoop, walk string, obj ast.Expression) error {
	objType, err := g.inferType(obj)
	if err != nil {
		return err
	}
	if objType.kind != kindString {
		return g.fail(obj, "%s iterates a string", walk)
	}
	if err := g.scanExpr(obj); err != nil {
		return err
	}
	state := forState{
		iter: g.allocSlot(stringType()),
		idx:  g.allocSlot(boolType()),
		incl: g.allocSlot(boolType()),
		walk: walk,
	}
	elemType := longType()
	if walk == "graphemes" {
		elemType = graphemeValueType()
		state.current = g.allocSlot(valType{kind: kindInterface, class: graphemeMatcherClass})
	}
	return g.scanForBody(loop, state, elemType)
}

func (g *gen) emitStringFor(state forState, loop *ast.ForLoop) error {
	_, obj, ok := stringIterName(loop.Iterable)
	if !ok {
		return g.fail(loop.Iterable, "for iterates arrays and ranges")
	}
	got, err := g.emitExpr(obj)
	if err != nil {
		return err
	}
	if got.kind != kindString {
		return g.fail(obj, "%s iterates a string", state.walk)
	}
	g.store(state.iter.slot, stringType())
	g.a.iconst(0)
	g.a.istore(state.idx.slot)
	g.a.iconst(0)
	g.a.istore(state.incl.slot)
	if state.walk == "bytes" {
		return g.emitByteFor(state, loop.Body)
	}
	if state.walk == "graphemes" {
		g.load(state.iter.slot, stringType())
		g.a.invoke(0xb8, graphemeBoundaryClass, "matcher", "(Ljava/lang/String;)Ljava/util/regex/Matcher;", false)
		g.store(state.current.slot, state.current.typ)
		return g.emitGraphemeFor(state, loop.Body)
	}
	return g.emitCharFor(state, loop.Body)
}

func (g *gen) emitCharFor(state forState, body *ast.BlockExpression) error {
	head := g.fresh("chead")
	cont := g.fresh("cnext")
	end := g.fresh("cend")
	g.a.setStack(state.prefix)
	g.a.label(head)
	g.a.iload(state.idx.slot)
	g.load(state.iter.slot, stringType())
	g.a.invoke(0xb6, "java/lang/String", "length", "()I", true)
	g.a.ifIcmp(0xa2, end)
	g.load(state.iter.slot, stringType())
	g.a.iload(state.idx.slot)
	g.a.invoke(0xb6, "java/lang/String", "codePointAt", "(I)I", true)
	g.a.i2l()
	g.storeForElement(state, longType())
	g.beginForLoop(state, cont, end)
	_, err := g.emitForBody(state, body)
	g.endLoop()
	if err != nil {
		return err
	}
	g.a.setStack(state.prefix)
	g.a.label(cont)
	g.load(state.iter.slot, stringType())
	g.a.iload(state.idx.slot)
	g.a.iconst(1)
	g.a.invoke(0xb6, "java/lang/String", "offsetByCodePoints", "(II)I", true)
	g.a.istore(state.idx.slot)
	g.a.gotoLabel(head)
	g.a.setStack(state.prefix)
	g.a.label(end)
	return nil
}

func (g *gen) emitByteFor(state forState, body *ast.BlockExpression) error {
	head := g.fresh("bhead")
	stop := g.fresh("bstop")
	end := g.fresh("bend")
	g.a.setStack(state.prefix)
	g.a.label(head)
	g.load(state.iter.slot, stringType())
	g.a.iload(state.idx.slot)
	g.a.iload(state.incl.slot)
	g.a.invoke(0xb8, stringClass, "nextByte", "(Ljava/lang/String;II)J", false)
	g.a.dup2()
	g.a.lconst(-1)
	g.a.lcmp()
	g.a.ifBranch(0x99, stop)
	g.a.dup2()
	g.a.lconst(255)
	g.a.land()
	g.storeForElement(state, longType())
	g.a.dup2()
	g.a.iconst(8)
	g.a.lshr()
	g.a.lconst(255)
	g.a.land()
	g.a.l2i()
	g.a.istore(state.incl.slot)
	g.a.iconst(32)
	g.a.lshr()
	g.a.l2i()
	g.a.istore(state.idx.slot)
	g.beginForLoop(state, head, end)
	_, err := g.emitForBody(state, body)
	g.endLoop()
	if err != nil {
		return err
	}
	g.a.gotoLabel(head)
	g.a.setStack(append(append([]vinfo(nil), state.prefix...), vinfo{kind: vtLong}))
	g.a.label(stop)
	g.a.popLong()
	g.a.setStack(state.prefix)
	g.a.label(end)
	return nil
}

func emitNextByte(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "java/lang/String"})
	a.noteLocal(1, vinfo{kind: vtInt})
	a.noteLocal(2, vinfo{kind: vtInt})
	for _, slot := range []int{3, 4, 5, 6, 7, 8} {
		a.noteLocal(slot, vinfo{kind: vtInt})
		a.iconst(0)
		a.istore(slot)
	}
	a.iload(1)
	a.aload(0)
	a.invoke(0xb6, "java/lang/String", "length", "()I", true)
	a.ifIcmp(0xa2, "done")
	a.aload(0)
	a.iload(1)
	a.invoke(0xb6, "java/lang/String", "codePointAt", "(I)I", true)
	a.istore(3)
	a.aload(0)
	a.iload(1)
	a.iconst(1)
	a.invoke(0xb6, "java/lang/String", "offsetByCodePoints", "(II)I", true)
	a.istore(5)
	a.iload(3)
	a.iconst(128)
	a.ifIcmp(0xa1, "w1")
	a.iload(3)
	a.iconst(0x800)
	a.ifIcmp(0xa1, "w2")
	a.iload(3)
	a.iconstHigh(0x100)
	a.ifIcmp(0xa1, "w3")
	a.iconst(4)
	a.gotoLabel("wset")
	a.setStack(nil)
	a.label("w1")
	a.iconst(1)
	a.gotoLabel("wset")
	a.setStack(nil)
	a.label("w2")
	a.iconst(2)
	a.gotoLabel("wset")
	a.setStack(nil)
	a.label("w3")
	a.iconst(3)
	a.label("wset")
	a.istore(4)
	a.iload(2)
	a.ifBranch(0x99, "lead")
	a.iload(4)
	a.iload(2)
	a.isub()
	a.iconst(1)
	a.isub()
	a.iconst(6)
	a.imul()
	a.istore(8)
	a.iload(3)
	a.iload(8)
	a.ishr()
	a.iconst(0x3f)
	a.iand()
	a.iconst(0x80)
	a.ior()
	a.istore(6)
	a.gotoLabel("advance")
	a.setStack(nil)
	a.label("lead")
	a.iload(4)
	a.iconst(1)
	a.ifIcmp(0x9f, "one")
	a.iload(4)
	a.iconst(1)
	a.isub()
	a.iconst(6)
	a.imul()
	a.istore(8)
	a.iconst(0xff)
	a.iconst(8)
	a.iload(4)
	a.isub()
	a.ishl()
	a.iconst(0xff)
	a.iand()
	a.iload(3)
	a.iload(8)
	a.ishr()
	a.ior()
	a.istore(6)
	a.gotoLabel("advance")
	a.setStack(nil)
	a.label("one")
	a.iload(3)
	a.istore(6)
	a.setStack(nil)
	a.label("advance")
	a.iload(2)
	a.iconst(1)
	a.iadd()
	a.istore(7)
	a.iload(7)
	a.iload(4)
	a.ifIcmp(0x9f, "roll")
	a.iload(1)
	a.istore(5)
	a.gotoLabel("pack")
	a.setStack(nil)
	a.label("roll")
	a.iconst(0)
	a.istore(7)
	a.setStack(nil)
	a.label("pack")
	a.iload(5)
	a.i2l()
	a.iconst(32)
	a.lshl()
	a.iload(7)
	a.i2l()
	a.iconst(8)
	a.lshl()
	a.lor()
	a.iload(6)
	a.i2l()
	a.lor()
	a.lreturn()
	a.setStack(nil)
	a.label("done")
	a.lconst(-1)
	a.lreturn()
	return a.finish(0x0009, "nextByte", "(Ljava/lang/String;II)J")
}

func (a *assembler) ishr() {
	a.pop(vtInt)
	a.pop(vtInt)
	a.u8(0x7a)
	a.push(vinfo{kind: vtInt})
}

func (a *assembler) ior() {
	a.pop(vtInt)
	a.pop(vtInt)
	a.u8(0x80)
	a.push(vinfo{kind: vtInt})
}

func (a *assembler) iand() {
	a.pop(vtInt)
	a.pop(vtInt)
	a.u8(0x7e)
	a.push(vinfo{kind: vtInt})
}

const (
	graphemeBoundaryClass = "able/prog/Graphemes"
	graphemeMatcherClass  = "java/util/regex/Matcher"
	charsClass            = "able/prog/StrChars"
	bytesClass            = "able/prog/StrBytes"
	graphemesClass        = "able/prog/StrGraphemes"
	graphemeClass         = "able/prog/Grapheme"
	iterEndClass          = "able/prog/IteratorEnd"
	iterStepClass         = "able/prog/IterStep"
	grapStepClass         = "able/prog/GrapStep"
	iterStepName          = "IterStep"
	grapStepName          = "GrapStep"
)

var (
	iterEndEmitClass  = iterEndClass
	graphemeEmitClass = graphemeClass
)

func charsIterType() valType {
	elem := longType()
	return valType{kind: kindIter, class: charsClass, elem: &elem}
}

func bytesIterType() valType {
	elem := longType()
	return valType{kind: kindIter, class: bytesClass, elem: &elem}
}

func iterStepType() valType {
	return valType{kind: kindUnion, class: iterStepClass}
}

func (g *gen) strIterMethodType(obj valType, name string, call *ast.FunctionCall) (valType, error) {
	if obj.class == generatorInferenceClass && (name == "yield" || name == "stop") {
		return valType{kind: kindVoid}, nil
	}
	if obj.class == graphemeEmitClass {
		switch name {
		case "as_string":
			if len(call.Arguments) != 0 {
				return valType{}, g.fail(call, "as_string expects no arguments")
			}
			return stringType(), nil
		case "len_bytes":
			if len(call.Arguments) != 0 {
				return valType{}, g.fail(call, "len_bytes expects no arguments")
			}
			return longType(), nil
		case "bytes":
			if len(call.Arguments) != 0 {
				return valType{}, g.fail(call, "bytes expects no arguments")
			}
			return g.trackArray(arrayType(integerType(8, true))), nil
		default:
			return valType{}, g.fail(call, "grapheme method %s is not lowered yet", name)
		}
	}
	switch name {
	case "next":
		if len(call.Arguments) != 0 {
			return valType{}, g.fail(call, "next expects no arguments")
		}
		if obj.class == graphemesClass {
			return grapStepType(), nil
		}
		return iterStepType(), nil
	case "size":
		if len(call.Arguments) != 0 {
			return valType{}, g.fail(call, "size expects no arguments")
		}
		return longType(), nil
	case "close":
		if len(call.Arguments) != 0 {
			return valType{}, g.fail(call, "close expects no arguments")
		}
		return valType{kind: kindVoid}, nil
	default:
		return valType{}, g.fail(call, "iterator method %s is not lowered yet", name)
	}
}

func (g *gen) emitStrIterCall(obj valType, name string, args []ast.Expression, at ast.Node) (valType, error) {
	typ, err := g.strIterMethodType(obj, name, &ast.FunctionCall{Arguments: args})
	if err != nil {
		return valType{}, err
	}
	switch name {
	case "next":
		step := iterStepClass
		if obj.class == graphemesClass {
			step = grapStepClass
		}
		g.a.invoke(0xb6, obj.class, "next", "()L"+step+";", true)
	case "size":
		g.a.invoke(0xb6, obj.class, "size", "()J", true)
	case "close":
		g.a.invoke(0xb6, obj.class, "close", "()V", true)
	case "as_string":
		g.a.getfield(obj.class, "text", "Ljava/lang/String;")
	case "len_bytes":
		g.a.getfield(obj.class, "text", "Ljava/lang/String;")
		g.a.invoke(0xb8, stringClass, "lenBytes", "(Ljava/lang/String;)J", false)
	case "bytes":
		g.a.getfield(obj.class, "text", "Ljava/lang/String;")
		kernelUTF8EncodeNeeded = true
		g.a.invoke(0xb8, programClass, "kernel_encode_utf8", methodDesc([]valType{stringType()}, typ), false)
	}
	return typ, nil
}

func emitStrCharsClass() ([]byte, error) {
	pool := newConstPool()
	init, err := emitStrCursorInit(pool, charsClass, false)
	if err != nil {
		return nil, err
	}
	next, err := emitCharsNext(pool)
	if err != nil {
		return nil, err
	}
	size, err := emitCharsSize(pool)
	if err != nil {
		return nil, err
	}
	closer, err := emitIterClose(pool, charsClass)
	if err != nil {
		return nil, err
	}
	image := &classImage{
		name:    charsClass,
		super:   "java/lang/Object",
		fields:  []fieldInfo{{access: 0x0001, name: "s", desc: "Ljava/lang/String;"}, {access: 0x0001, name: "pos", desc: "I"}},
		methods: []methodInfo{init, next, size, closer},
		pool:    pool,
	}
	return image.bytes(), nil
}

func emitStrBytesClass() ([]byte, error) {
	pool := newConstPool()
	init, err := emitStrCursorInit(pool, bytesClass, true)
	if err != nil {
		return nil, err
	}
	next, err := emitBytesNext(pool)
	if err != nil {
		return nil, err
	}
	size, err := emitBytesSize(pool)
	if err != nil {
		return nil, err
	}
	count, err := emitCountBytes(pool)
	if err != nil {
		return nil, err
	}
	closer, err := emitIterClose(pool, bytesClass)
	if err != nil {
		return nil, err
	}
	image := &classImage{
		name:  bytesClass,
		super: "java/lang/Object",
		fields: []fieldInfo{
			{access: 0x0001, name: "s", desc: "Ljava/lang/String;"},
			{access: 0x0001, name: "pos", desc: "I"},
			{access: 0x0001, name: "phase", desc: "I"},
		},
		methods: []methodInfo{init, next, size, count, closer},
		pool:    pool,
	}
	return image.bytes(), nil
}

func emitStrCursorInit(pool *constPool, class string, phase bool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, vinfo{kind: vtObject, class: "java/lang/String"})
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.aload(0)
	a.aload(1)
	a.putfield(class, "s", "Ljava/lang/String;")
	a.aload(0)
	a.iconst(0)
	a.putfield(class, "pos", "I")
	if class == graphemesClass {
		a.aload(0)
		a.aload(1)
		a.invoke(0xb8, graphemeBoundaryClass, "matcher", "(Ljava/lang/String;)Ljava/util/regex/Matcher;", false)
		a.putfield(class, "cursor", "Ljava/util/regex/Matcher;")
	}
	if phase {
		a.aload(0)
		a.iconst(0)
		a.putfield(class, "phase", "I")
	}
	a.retV()
	return a.finish(0x0001, "<init>", "(Ljava/lang/String;)V")
}

func emitIterClose(pool *constPool, class string) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.retV()
	return a.finish(0x0001, "close", "()V")
}

func emitCharsSize(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: charsClass})
	a.aload(0)
	a.getfield(charsClass, "s", "Ljava/lang/String;")
	a.aload(0)
	a.getfield(charsClass, "pos", "I")
	a.aload(0)
	a.getfield(charsClass, "s", "Ljava/lang/String;")
	a.invoke(0xb6, "java/lang/String", "length", "()I", true)
	a.invoke(0xb6, "java/lang/String", "codePointCount", "(II)I", true)
	a.i2l()
	a.lreturn()
	return a.finish(0x0001, "size", "()J")
}

func emitCharsNext(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: charsClass})
	a.noteLocal(1, vinfo{kind: vtInt})
	a.noteLocal(2, vinfo{kind: vtObject, class: "java/lang/Object"})
	a.iconst(0)
	a.istore(1)
	a.aconstNull()
	a.checkcast("java/lang/Object")
	a.astore(2, "java/lang/Object")
	a.aload(0)
	a.getfield(charsClass, "pos", "I")
	a.aload(0)
	a.getfield(charsClass, "s", "Ljava/lang/String;")
	a.invoke(0xb6, "java/lang/String", "length", "()I", true)
	a.ifIcmp(0xa2, "end")
	a.aload(0)
	a.getfield(charsClass, "s", "Ljava/lang/String;")
	a.aload(0)
	a.getfield(charsClass, "pos", "I")
	a.invoke(0xb6, "java/lang/String", "codePointAt", "(I)I", true)
	a.istore(1)
	a.aload(0)
	a.aload(0)
	a.getfield(charsClass, "s", "Ljava/lang/String;")
	a.aload(0)
	a.getfield(charsClass, "pos", "I")
	a.iconst(1)
	a.invoke(0xb6, "java/lang/String", "offsetByCodePoints", "(II)I", true)
	a.putfield(charsClass, "pos", "I")
	a.iload(1)
	a.i2l()
	emitIterValue(a, 2)
	a.areturn()
	a.setStack(nil)
	a.label("end")
	emitIterEnd(a, 2)
	a.areturn()
	return a.finish(0x0001, "next", "()L"+iterStepClass+";")
}

func emitBytesNext(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: bytesClass})
	a.noteLocal(1, vinfo{kind: vtLong})
	a.noteLocal(3, vinfo{kind: vtObject, class: "java/lang/Object"})
	a.lconst(0)
	a.lstore(1)
	a.aconstNull()
	a.checkcast("java/lang/Object")
	a.astore(3, "java/lang/Object")
	a.aload(0)
	a.getfield(bytesClass, "s", "Ljava/lang/String;")
	a.aload(0)
	a.getfield(bytesClass, "pos", "I")
	a.aload(0)
	a.getfield(bytesClass, "phase", "I")
	a.invoke(0xb8, stringClass, "nextByte", "(Ljava/lang/String;II)J", false)
	a.dup2()
	a.lconst(-1)
	a.lcmp()
	a.ifBranch(0x99, "end")
	a.lstore(1)
	a.aload(0)
	a.lload(1)
	a.iconst(32)
	a.lshr()
	a.l2i()
	a.putfield(bytesClass, "pos", "I")
	a.aload(0)
	a.lload(1)
	a.iconst(8)
	a.lshr()
	a.lconst(255)
	a.land()
	a.l2i()
	a.putfield(bytesClass, "phase", "I")
	a.lload(1)
	a.lconst(255)
	a.land()
	emitIterValue(a, 3)
	a.areturn()
	a.setStack([]vinfo{{kind: vtLong}})
	a.label("end")
	a.popLong()
	emitIterEnd(a, 3)
	a.areturn()
	return a.finish(0x0001, "next", "()L"+iterStepClass+";")
}

func emitBytesSize(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: bytesClass})
	a.aload(0)
	a.getfield(bytesClass, "s", "Ljava/lang/String;")
	a.aload(0)
	a.getfield(bytesClass, "pos", "I")
	a.aload(0)
	a.getfield(bytesClass, "phase", "I")
	a.invoke(0xb8, bytesClass, "countBytes", "(Ljava/lang/String;II)I", false)
	a.i2l()
	a.lreturn()
	return a.finish(0x0001, "size", "()J")
}

func emitCountBytes(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "java/lang/String"})
	a.noteLocal(1, vinfo{kind: vtInt})
	a.noteLocal(2, vinfo{kind: vtInt})
	a.noteLocal(3, vinfo{kind: vtInt})
	a.iconst(0)
	a.istore(3)
	a.setStack(nil)
	a.label("loop")
	a.aload(0)
	a.iload(1)
	a.iload(2)
	a.invoke(0xb8, stringClass, "nextByte", "(Ljava/lang/String;II)J", false)
	a.dup2()
	a.lconst(-1)
	a.lcmp()
	a.ifBranch(0x99, "done")
	a.dup2()
	a.iconst(8)
	a.lshr()
	a.lconst(255)
	a.land()
	a.l2i()
	a.istore(2)
	a.iconst(32)
	a.lshr()
	a.l2i()
	a.istore(1)
	a.iload(3)
	a.iconst(1)
	a.iadd()
	a.istore(3)
	a.gotoLabel("loop")
	a.setStack([]vinfo{{kind: vtLong}})
	a.label("done")
	a.popLong()
	a.iload(3)
	a.ireturn()
	return a.finish(0x0009, "countBytes", "(Ljava/lang/String;II)I")
}

func emitIterValue(a *assembler, _ int) {
	a.invoke(0xb8, iterStepClass, unionFactory(0), "(J)L"+iterStepClass+";", false)
}

func emitIterEnd(a *assembler, _ int) {
	a.newObject(iterEndEmitClass)
	a.dup()
	a.invoke(0xb7, iterEndEmitClass, "<init>", "()V", true)
	a.invoke(0xb8, iterStepClass, unionFactory(1), "(L"+iterEndEmitClass+";)L"+iterStepClass+";", false)
}

func graphemeValueType() valType {
	return valType{kind: kindStruct, class: graphemeEmitClass}
}

func graphemesIterType() valType {
	elem := graphemeValueType()
	return valType{kind: kindIter, class: graphemesClass, elem: &elem}
}

func grapStepType() valType {
	return valType{kind: kindUnion, class: grapStepClass}
}

func (g *gen) emitGraphemeFor(state forState, body *ast.BlockExpression) error {
	head := g.fresh("ghead")
	end := g.fresh("gend")
	g.a.setStack(state.prefix)
	g.a.label(head)
	g.a.iload(state.idx.slot)
	g.load(state.iter.slot, stringType())
	g.a.invoke(0xb6, "java/lang/String", "length", "()I", true)
	g.a.ifIcmp(0xa2, end)
	g.a.iload(state.idx.slot)
	g.a.istore(state.incl.slot)
	g.load(state.current.slot, state.current.typ)
	g.a.iload(state.idx.slot)
	g.a.invoke(0xb8, graphemeBoundaryClass, "next", "(Ljava/util/regex/Matcher;I)I", false)
	g.a.istore(state.idx.slot)
	g.load(state.iter.slot, stringType())
	g.a.iload(state.incl.slot)
	g.a.iload(state.idx.slot)
	g.a.invoke(0xb6, "java/lang/String", "substring", "(II)Ljava/lang/String;", true)
	emitNewGrapheme(g.a)
	g.storeForElement(state, graphemeValueType())
	g.beginForLoop(state, head, end)
	_, err := g.emitForBody(state, body)
	g.endLoop()
	if err != nil {
		return err
	}
	g.a.gotoLabel(head)
	g.a.setStack(state.prefix)
	g.a.label(end)
	return nil
}

func emitNewGrapheme(a *assembler) {
	a.newObject(graphemeEmitClass)
	a.dupX1()
	a.swap()
	a.invoke(0xb7, graphemeEmitClass, "<init>", "(Ljava/lang/String;)V", true)
}

func emitGraphemeClass() ([]byte, error) {
	pool := newConstPool()
	empty, err := emitGraphemeInit(pool, false)
	if err != nil {
		return nil, err
	}
	full, err := emitGraphemeInit(pool, true)
	if err != nil {
		return nil, err
	}
	image := &classImage{
		name:    graphemeClass,
		super:   "java/lang/Object",
		fields:  []fieldInfo{{access: 0x0001, name: "text", desc: "Ljava/lang/String;"}},
		methods: []methodInfo{empty, full},
		pool:    pool,
	}
	return image.bytes(), nil
}

func emitGraphemeInit(pool *constPool, withText bool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: graphemeClass})
	desc := "()V"
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.aload(0)
	if withText {
		a.noteLocal(1, vinfo{kind: vtObject, class: "java/lang/String"})
		a.aload(1)
		desc = "(Ljava/lang/String;)V"
	} else {
		a.ldcString("")
	}
	a.putfield(graphemeClass, "text", "Ljava/lang/String;")
	a.retV()
	return a.finish(0x0001, "<init>", desc)
}

func emitStrGraphemesClass() ([]byte, error) {
	pool := newConstPool()
	init, err := emitStrCursorInit(pool, graphemesClass, false)
	if err != nil {
		return nil, err
	}
	next, err := emitGraphemesNext(pool)
	if err != nil {
		return nil, err
	}
	size, err := emitCursorSize(pool, graphemesClass)
	if err != nil {
		return nil, err
	}
	closer, err := emitIterClose(pool, graphemesClass)
	if err != nil {
		return nil, err
	}
	image := &classImage{
		name:    graphemesClass,
		super:   "java/lang/Object",
		fields:  []fieldInfo{{access: 0x0001, name: "s", desc: "Ljava/lang/String;"}, {access: 0x0001, name: "pos", desc: "I"}, {access: 0x0001, name: "cursor", desc: "Ljava/util/regex/Matcher;"}},
		methods: []methodInfo{init, next, size, closer},
		pool:    pool,
	}
	return image.bytes(), nil
}

func emitCursorSize(pool *constPool, class string) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.aload(0)
	a.getfield(class, "s", "Ljava/lang/String;")
	a.aload(0)
	a.getfield(class, "pos", "I")
	if class == graphemesClass {
		a.invoke(0xb8, graphemeBoundaryClass, "size", "(Ljava/lang/String;I)J", false)
	} else {
		a.aload(0)
		a.getfield(class, "s", "Ljava/lang/String;")
		a.invoke(0xb6, "java/lang/String", "length", "()I", true)
		a.invoke(0xb6, "java/lang/String", "codePointCount", "(II)I", true)
		a.i2l()
	}
	a.lreturn()
	return a.finish(0x0001, "size", "()J")
}

func emitGraphemesNext(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: graphemesClass})
	a.noteLocal(1, vinfo{kind: vtInt})
	a.noteLocal(2, vinfo{kind: vtObject, class: "java/lang/Object"})
	a.iconst(0)
	a.istore(1)
	a.aconstNull()
	a.checkcast("java/lang/Object")
	a.astore(2, "java/lang/Object")
	a.aload(0)
	a.getfield(graphemesClass, "pos", "I")
	a.aload(0)
	a.getfield(graphemesClass, "s", "Ljava/lang/String;")
	a.invoke(0xb6, "java/lang/String", "length", "()I", true)
	a.ifIcmp(0xa2, "end")
	a.aload(0)
	a.getfield(graphemesClass, "pos", "I")
	a.istore(1)
	a.aload(0)
	a.aload(0)
	a.getfield(graphemesClass, "cursor", "Ljava/util/regex/Matcher;")
	a.aload(0)
	a.getfield(graphemesClass, "pos", "I")
	a.invoke(0xb8, graphemeBoundaryClass, "next", "(Ljava/util/regex/Matcher;I)I", false)
	a.putfield(graphemesClass, "pos", "I")
	a.aload(0)
	a.getfield(graphemesClass, "s", "Ljava/lang/String;")
	a.iload(1)
	a.aload(0)
	a.getfield(graphemesClass, "pos", "I")
	a.invoke(0xb6, "java/lang/String", "substring", "(II)Ljava/lang/String;", true)
	emitNewGrapheme(a)
	a.invoke(0xb8, grapStepClass, unionFactory(0), "(L"+graphemeEmitClass+";)L"+grapStepClass+";", false)
	a.areturn()
	a.setStack(nil)
	a.label("end")
	a.newObject(iterEndEmitClass)
	a.dup()
	a.invoke(0xb7, iterEndEmitClass, "<init>", "()V", true)
	a.invoke(0xb8, grapStepClass, unionFactory(1), "(L"+iterEndEmitClass+";)L"+grapStepClass+";", false)
	a.areturn()
	return a.finish(0x0001, "next", "()L"+grapStepClass+";")
}
