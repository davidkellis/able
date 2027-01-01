package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

const stringClass = "able/prog/Str"
const stringArrayClass = "able/prog/Array_String"
const stringArrayData = "[Ljava/lang/String;"

func (g *gen) stringFieldType(expr *ast.MemberAccessExpression) (valType, error) {
	id, ok := expr.Member.(*ast.Identifier)
	if ok && id.Name == "utf8" {
		return g.trackArray(arrayType(integerType(8, true))), nil
	}
	if !ok || id.Name != "utf8_len" {
		name := ""
		if ok {
			name = id.Name
		}
		return valType{}, g.fail(expr, "string has no field %s", name)
	}
	return sizeType(), nil
}

func (g *gen) emitStringField(expr *ast.MemberAccessExpression) (valType, error) {
	typ, err := g.stringFieldType(expr)
	if err != nil {
		return valType{}, err
	}
	if typ.kind == kindArray {
		kernelUTF8EncodeNeeded = true
		g.a.invoke(0xb8, programClass, "kernel_encode_utf8", methodDesc([]valType{stringType()}, typ), false)
		return typ, nil
	}
	g.a.invoke(0xb8, stringClass, "lenBytes", "(Ljava/lang/String;)J", false)
	return sizeType(), nil
}

// needsOwnImport reports a method that the package of the code does not see.
// Programs are refused by the checker; code loaded at run time comes here.
func (g *gen) needsOwnImport(at ast.Node, typ, name string) error {
	return g.fail(at, "%s", ownImportAdvice(typ, name))
}

func ownImportAdvice(typ, name string) string {
	return fmt.Sprintf("%s has no method '%s' here; import the package that defines it, such as `import able.std`: code loaded at run time needs its own imports", typ, name)
}

func (g *gen) stringMethodType(name string, call *ast.FunctionCall) (valType, error) {
	if g.inDynamicRealm() {
		if typ, found, err := g.methodTypeFor(stringType(), name, call.Arguments, call.TypeArguments); found || err != nil {
			return typ, err
		}
		return valType{}, g.needsOwnImport(call, "String", name)
	}
	switch name {
	case "len_bytes", "len_chars", "len_graphemes":
		if len(call.Arguments) != 0 {
			return valType{}, g.fail(call, "%s expects no arguments", name)
		}
		return longType(), nil
	case "is_empty":
		if len(call.Arguments) != 0 {
			return valType{}, g.fail(call, "is_empty expects no arguments")
		}
		return boolType(), nil
	case "starts_with", "ends_with", "contains":
		if len(call.Arguments) != 1 {
			return valType{}, g.fail(call, "%s expects one argument", name)
		}
		return boolType(), nil
	case "split":
		if len(call.Arguments) != 1 {
			return valType{}, g.fail(call, "split expects one argument")
		}
		return g.trackArray(arrayType(stringType())), nil
	case "replace":
		if len(call.Arguments) != 2 {
			return valType{}, g.fail(call, "replace expects two arguments")
		}
		return stringType(), nil
	case "substring_chars":
		if len(call.Arguments) != 1 && len(call.Arguments) != 2 {
			return valType{}, g.fail(call, "substring_chars expects a start and an optional length")
		}
		return outcomeType(kindResult, stringType()), nil
	case "chars", "bytes", "graphemes":
		if len(call.Arguments) != 0 {
			return valType{}, g.fail(call, "%s expects no arguments", name)
		}
		switch name {
		case "bytes":
			return bytesIterType(), nil
		case "graphemes":
			return graphemesIterType(), nil
		default:
			return charsIterType(), nil
		}
	default:
		if typ, found, err := g.methodTypeFor(stringType(), name, call.Arguments, call.TypeArguments); found || err != nil {
			return typ, err
		}
		return valType{}, g.fail(call, "string method %s is not lowered yet", name)
	}
}

func (g *gen) emitStringMethod(obj valType, name string, args []ast.Expression, typeArgs []ast.TypeExpression, at ast.Node) (valType, error) {
	if g.inDynamicRealm() {
		return valType{}, g.needsOwnImport(at, "String", name)
	}
	switch name {
	case "len_bytes":
		if len(args) != 0 {
			return valType{}, g.fail(at, "len_bytes expects no arguments")
		}
		g.a.invoke(0xb8, stringClass, "lenBytes", "(Ljava/lang/String;)J", false)
		return longType(), nil
	case "len_graphemes":
		if len(args) != 0 {
			return valType{}, g.fail(at, "%s expects no arguments", name)
		}
		g.a.iconst(0)
		g.a.invoke(0xb8, graphemeBoundaryClass, "size", "(Ljava/lang/String;I)J", false)
		return longType(), nil
	case "len_chars":
		if len(args) != 0 {
			return valType{}, g.fail(at, "%s expects no arguments", name)
		}
		g.a.dup()
		g.a.invoke(0xb6, "java/lang/String", "length", "()I", true)
		g.a.iconst(0)
		g.a.swap()
		g.a.invoke(0xb6, "java/lang/String", "codePointCount", "(II)I", true)
		g.a.i2l()
		return longType(), nil
	case "is_empty":
		if len(args) != 0 {
			return valType{}, g.fail(at, "is_empty expects no arguments")
		}
		g.a.invoke(0xb6, "java/lang/String", "isEmpty", "()Z", true)
		return boolType(), nil
	case "starts_with", "ends_with", "contains":
		if len(args) != 1 {
			return valType{}, g.fail(at, "%s expects one argument", name)
		}
		arg, err := g.emitExpr(args[0])
		if err != nil {
			return valType{}, err
		}
		if arg.kind != kindString {
			return valType{}, g.fail(args[0], "%s expects a string", name)
		}
		method := map[string]string{
			"starts_with": "startsWith",
			"ends_with":   "endsWith",
			"contains":    "contains",
		}[name]
		desc := "(Ljava/lang/String;)Z"
		if name == "contains" {
			desc = "(Ljava/lang/CharSequence;)Z"
		}
		g.a.invoke(0xb6, "java/lang/String", method, desc, true)
		return boolType(), nil
	case "split":
		if len(args) != 1 {
			return valType{}, g.fail(at, "split expects one argument")
		}
		arg, err := g.emitExpr(args[0])
		if err != nil {
			return valType{}, err
		}
		if arg.kind != kindString {
			return valType{}, g.fail(args[0], "split expects a string")
		}
		g.a.invoke(0xb8, stringClass, "split", "(Ljava/lang/String;Ljava/lang/String;)L"+stringArrayClass+";", false)
		return g.trackArray(arrayType(stringType())), nil
	case "replace":
		if len(args) != 2 {
			return valType{}, g.fail(at, "replace expects two arguments")
		}
		for _, arg := range args {
			got, err := g.emitExpr(arg)
			if err != nil {
				return valType{}, err
			}
			if got.kind != kindString {
				return valType{}, g.fail(arg, "replace expects a string")
			}
		}
		g.a.invoke(0xb8, stringClass, "replace", "(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)Ljava/lang/String;", false)
		return stringType(), nil
	case "substring_chars":
		return g.emitSubstring(args, at)
	case "chars", "bytes", "graphemes":
		if len(args) != 0 {
			return valType{}, g.fail(at, "%s expects no arguments", name)
		}
		class := charsClass
		switch name {
		case "bytes":
			class = bytesClass
		case "graphemes":
			class = graphemesClass
		}
		g.a.newObject(class)
		g.a.dupX1()
		g.a.swap()
		g.a.invoke(0xb7, class, "<init>", "(Ljava/lang/String;)V", true)
		switch name {
		case "bytes":
			return bytesIterType(), nil
		case "graphemes":
			return graphemesIterType(), nil
		default:
			return charsIterType(), nil
		}
	default:
		return g.emitValueMethod(obj, name, args, typeArgs, at)
	}
}

func (g *gen) emitSubstring(args []ast.Expression, at ast.Node) (valType, error) {
	result := outcomeType(kindResult, stringType())
	if len(args) != 1 && len(args) != 2 {
		return valType{}, g.fail(at, "substring_chars expects a start and an optional length")
	}
	start, err := g.emitExpr(args[0])
	if err != nil {
		return valType{}, err
	}
	if start.kind != kindLong {
		return valType{}, g.fail(args[0], "substring_chars start must be i64")
	}
	if len(args) == 1 {
		g.a.invoke(0xb8, stringClass, "substringEnd", "(Ljava/lang/String;J)L"+outcomeClass+";", false)
		return result, nil
	}
	length, err := g.emitExpr(args[1])
	if err != nil {
		return valType{}, err
	}
	switch length.kind {
	case kindLong:
		g.a.invoke(0xb8, stringClass, "substringLen", "(Ljava/lang/String;JJ)L"+outcomeClass+";", false)
		return result, nil
	case kindNil:
		g.a.popCat1()
		g.a.invoke(0xb8, stringClass, "substringEnd", "(Ljava/lang/String;J)L"+outcomeClass+";", false)
		return result, nil
	case kindOption:
		if length.elem == nil || length.elem.kind != kindLong {
			return valType{}, g.fail(args[1], "substring_chars length must be i64")
		}
		return g.emitOptionalSubstring(result)
	default:
		return valType{}, g.fail(args[1], "substring_chars length must be i64")
	}
}

func (g *gen) emitOptionalSubstring(result valType) (valType, error) {
	g.a.astore(g.scratchObj, "java/lang/Object")
	g.a.aload(g.scratchObj)
	g.a.checkcast(outcomeClass)
	g.a.getfield(outcomeClass, "ok", "Z")
	present := g.fresh("sublen")
	done := g.fresh("subdone")
	g.a.ifBranch(0x9a, present)
	g.a.invoke(0xb8, stringClass, "substringEnd", "(Ljava/lang/String;J)L"+outcomeClass+";", false)
	g.a.gotoLabel(done)
	g.a.setStack([]vinfo{{kind: vtObject, class: "java/lang/String"}, {kind: vtLong}})
	g.a.label(present)
	g.a.aload(g.scratchObj)
	g.a.checkcast(outcomeClass)
	g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
	g.unbox(longType())
	g.a.invoke(0xb8, stringClass, "substringLen", "(Ljava/lang/String;JJ)L"+outcomeClass+";", false)
	g.a.setStack([]vinfo{{kind: vtObject, class: outcomeClass}})
	g.a.label(done)
	return result, nil
}

func emitStringClass() ([]byte, error) {
	pool := newConstPool()
	lenBytes, err := emitLenBytes(pool)
	if err != nil {
		return nil, err
	}
	split, err := emitSplit(pool)
	if err != nil {
		return nil, err
	}
	splitDelim, err := emitSplitDelim(pool)
	if err != nil {
		return nil, err
	}
	splitChars, err := emitSplitChars(pool)
	if err != nil {
		return nil, err
	}
	replace, err := emitReplace(pool)
	if err != nil {
		return nil, err
	}
	replaceEmpty, err := emitReplaceEmpty(pool)
	if err != nil {
		return nil, err
	}
	end, err := emitSubstringEnd(pool)
	if err != nil {
		return nil, err
	}
	exact, err := emitSubstringLen(pool)
	if err != nil {
		return nil, err
	}
	okValue, err := emitSubstringOk(pool)
	if err != nil {
		return nil, err
	}
	rangeFail, err := emitSubstringFail(pool)
	if err != nil {
		return nil, err
	}
	nextByte, err := emitNextByte(pool)
	if err != nil {
		return nil, err
	}
	image := &classImage{
		name:    stringClass,
		super:   "java/lang/Object",
		methods: []methodInfo{lenBytes, split, splitDelim, splitChars, replace, replaceEmpty, end, exact, okValue, rangeFail, nextByte},
		pool:    pool,
	}
	return image.bytes(), nil
}

// The runtime counts a compact (Latin-1) String eight bytes at a time and
// any other String char by char; see StringStorage.java.
func emitLenBytes(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "java/lang/String"})
	a.aload(0)
	a.invoke(0xb8, "able/prog/StringStorage", "utf8Length", "(Ljava/lang/String;)J", false)
	a.lreturn()
	return a.finish(0x0009, "lenBytes", "(Ljava/lang/String;)J")
}

func emitSplit(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "java/lang/String"})
	a.noteLocal(1, vinfo{kind: vtObject, class: "java/lang/String"})
	a.aload(1)
	a.invoke(0xb6, "java/lang/String", "isEmpty", "()Z", true)
	a.ifBranch(0x9a, "chars")
	a.aload(0)
	a.aload(1)
	a.invoke(0xb8, stringClass, "splitDelim", "(Ljava/lang/String;Ljava/lang/String;)L"+stringArrayClass+";", false)
	a.areturn()
	a.setStack(nil)
	a.label("chars")
	a.aload(0)
	a.invoke(0xb8, stringClass, "splitChars", "(Ljava/lang/String;)L"+stringArrayClass+";", false)
	a.areturn()
	return a.finish(0x0009, "split", "(Ljava/lang/String;Ljava/lang/String;)L"+stringArrayClass+";")
}

func emitSplitDelim(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "java/lang/String"})
	a.noteLocal(1, vinfo{kind: vtObject, class: "java/lang/String"})
	a.noteLocal(2, vinfo{kind: vtInt})
	a.noteLocal(3, vinfo{kind: vtInt})
	a.noteLocal(4, vinfo{kind: vtInt})
	a.noteLocal(6, vinfo{kind: vtInt})
	a.noteLocal(7, vinfo{kind: vtInt})
	a.iconst(1)
	a.istore(2)
	a.iconst(0)
	a.istore(3)
	a.iconst(0)
	a.istore(4)
	a.iconst(0)
	a.istore(6)
	a.aload(1)
	a.invoke(0xb6, "java/lang/String", "length", "()I", true)
	a.istore(7)
	a.setStack(nil)
	a.label("scan")
	a.aload(0)
	a.aload(1)
	a.iload(3)
	a.invoke(0xb6, "java/lang/String", "indexOf", "(Ljava/lang/String;I)I", true)
	a.dup()
	a.istore(4)
	a.ifBranch(0x9b, "counted")
	a.iload(2)
	a.iconst(1)
	a.iadd()
	a.istore(2)
	a.iload(4)
	a.iload(7)
	a.iadd()
	a.istore(3)
	a.gotoLabel("scan")
	a.setStack(nil)
	a.label("counted")
	a.newObject(stringArrayClass)
	a.dup()
	a.iload(2)
	a.invoke(0xb7, stringArrayClass, "<init>", "(I)V", true)
	a.astore(5, stringArrayClass)
	a.iconst(0)
	a.istore(6)
	a.iconst(0)
	a.istore(3)
	a.setStack(nil)
	a.label("fill")
	a.aload(0)
	a.aload(1)
	a.iload(3)
	a.invoke(0xb6, "java/lang/String", "indexOf", "(Ljava/lang/String;I)I", true)
	a.dup()
	a.istore(4)
	a.ifBranch(0x9b, "tail")
	emitStringSlot(a, 6)
	a.aload(0)
	a.iload(3)
	a.iload(4)
	a.invoke(0xb6, "java/lang/String", "substring", "(II)Ljava/lang/String;", true)
	a.xastore(0x53, vinfo{kind: vtObject, class: "java/lang/String"})
	a.iinc(6, 1)
	a.iload(4)
	a.iload(7)
	a.iadd()
	a.istore(3)
	a.gotoLabel("fill")
	a.setStack(nil)
	a.label("tail")
	emitStringSlot(a, 6)
	a.aload(0)
	a.iload(3)
	a.invoke(0xb6, "java/lang/String", "substring", "(I)Ljava/lang/String;", true)
	a.xastore(0x53, vinfo{kind: vtObject, class: "java/lang/String"})
	a.aload(5)
	a.areturn()
	return a.finish(0x0009, "splitDelim", "(Ljava/lang/String;Ljava/lang/String;)L"+stringArrayClass+";")
}

func emitSplitChars(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "java/lang/String"})
	a.noteLocal(1, vinfo{kind: vtInt})
	a.noteLocal(2, vinfo{kind: vtInt})
	a.noteLocal(3, vinfo{kind: vtInt})
	a.noteLocal(5, vinfo{kind: vtInt})
	a.noteLocal(6, vinfo{kind: vtObject, class: graphemeMatcherClass})
	a.aload(0)
	a.iconst(0)
	a.invoke(0xb8, graphemeBoundaryClass, "size", "(Ljava/lang/String;I)J", false)
	a.l2i()
	a.istore(1)
	a.aload(0)
	a.invoke(0xb8, graphemeBoundaryClass, "matcher", "(Ljava/lang/String;)Ljava/util/regex/Matcher;", false)
	a.astore(6, graphemeMatcherClass)
	a.iconst(0)
	a.istore(2)
	a.iconst(0)
	a.istore(3)
	a.iconst(0)
	a.istore(5)
	a.newObject(stringArrayClass)
	a.dup()
	a.iload(1)
	a.invoke(0xb7, stringArrayClass, "<init>", "(I)V", true)
	a.astore(4, stringArrayClass)
	a.setStack(nil)
	a.label("cp")
	a.iload(2)
	a.aload(0)
	a.invoke(0xb6, "java/lang/String", "length", "()I", true)
	a.ifIcmp(0xa2, "done")
	a.aload(6)
	a.iload(2)
	a.invoke(0xb8, graphemeBoundaryClass, "next", "(Ljava/util/regex/Matcher;I)I", false)
	a.istore(3)
	a.aload(4)
	a.getfield(stringArrayClass, "data", stringArrayData)
	a.iload(5)
	a.aload(0)
	a.iload(2)
	a.iload(3)
	a.invoke(0xb6, "java/lang/String", "substring", "(II)Ljava/lang/String;", true)
	a.xastore(0x53, vinfo{kind: vtObject, class: "java/lang/String"})
	a.iinc(5, 1)
	a.iload(3)
	a.istore(2)
	a.gotoLabel("cp")
	a.setStack(nil)
	a.label("done")
	a.aload(4)
	a.areturn()
	return a.finish(0x0009, "splitChars", "(Ljava/lang/String;)L"+stringArrayClass+";")
}

func emitReplace(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "java/lang/String"})
	a.noteLocal(1, vinfo{kind: vtObject, class: "java/lang/String"})
	a.noteLocal(2, vinfo{kind: vtObject, class: "java/lang/String"})
	a.aload(1)
	a.invoke(0xb6, "java/lang/String", "isEmpty", "()Z", true)
	a.ifBranch(0x9a, "empty")
	a.label("replace")
	a.aload(0)
	a.aload(1)
	a.aload(2)
	a.invoke(0xb6, "java/lang/String", "replace", "(Ljava/lang/CharSequence;Ljava/lang/CharSequence;)Ljava/lang/String;", true)
	a.areturn()
	a.setStack([]vinfo{{kind: vtObject, class: outOfMemoryClass}})
	a.label("failed")
	a.catchRange("replace", "failed", "failed", outOfMemoryClass)
	for i := 0; i < 3; i++ {
		a.aload(i)
	}
	a.invoke(0xb8, sizesClass, "replaced", "(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)J", false)
	a.invoke(0xb8, limitsClass, "textFailure", textFailureDesc, false)
	a.athrow()
	a.setStack(nil)
	a.label("empty")
	a.aload(0)
	a.aload(2)
	a.invoke(0xb8, stringClass, "replaceEmpty", "(Ljava/lang/String;Ljava/lang/String;)Ljava/lang/String;", false)
	a.areturn()
	return a.finish(0x0009, "replace", "(Ljava/lang/String;Ljava/lang/String;Ljava/lang/String;)Ljava/lang/String;")
}

func emitReplaceEmpty(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "java/lang/String"})
	a.noteLocal(1, vinfo{kind: vtObject, class: "java/lang/String"})
	a.aload(0)
	a.aload(1)
	a.invoke(0xb8, sizesClass, "separatedFailure", stringPairDesc, false)
	a.dup()
	a.ifNull("fits")
	emitRaisedText(a)
	a.setStack([]vinfo{{kind: vtObject, class: "java/lang/String"}})
	a.label("fits")
	a.popCat1()
	a.noteLocal(3, vinfo{kind: vtInt})
	a.noteLocal(4, vinfo{kind: vtInt})
	a.newObject("java/lang/StringBuilder")
	a.dup()
	a.aload(0)
	a.invoke(0xb6, "java/lang/String", "length", "()I", true)
	a.aload(1)
	a.invoke(0xb6, "java/lang/String", "length", "()I", true)
	a.aload(0)
	a.iconst(0)
	a.aload(0)
	a.invoke(0xb6, "java/lang/String", "length", "()I", true)
	a.invoke(0xb6, "java/lang/String", "codePointCount", "(II)I", true)
	a.iconst(1)
	a.iadd()
	a.imul()
	a.iadd()
	a.invoke(0xb7, "java/lang/StringBuilder", "<init>", "(I)V", true)
	a.astore(2, "java/lang/StringBuilder")
	a.aload(2)
	a.aload(1)
	a.invoke(0xb6, "java/lang/StringBuilder", "append", "(Ljava/lang/String;)Ljava/lang/StringBuilder;", true)
	a.popCat1()
	a.iconst(0)
	a.istore(3)
	a.iconst(0)
	a.istore(4)
	a.setStack(nil)
	a.label("loop")
	a.iload(3)
	a.aload(0)
	a.invoke(0xb6, "java/lang/String", "length", "()I", true)
	a.ifIcmp(0xa2, "done")
	a.aload(0)
	a.iload(3)
	a.iconst(1)
	a.invoke(0xb6, "java/lang/String", "offsetByCodePoints", "(II)I", true)
	a.istore(4)
	a.aload(2)
	a.aload(0)
	a.iload(3)
	a.iload(4)
	a.invoke(0xb6, "java/lang/StringBuilder", "append", "(Ljava/lang/CharSequence;II)Ljava/lang/StringBuilder;", true)
	a.popCat1()
	a.aload(2)
	a.aload(1)
	a.invoke(0xb6, "java/lang/StringBuilder", "append", "(Ljava/lang/String;)Ljava/lang/StringBuilder;", true)
	a.popCat1()
	a.iload(4)
	a.istore(3)
	a.gotoLabel("loop")
	a.setStack(nil)
	a.label("done")
	a.aload(2)
	a.invoke(0xb6, "java/lang/StringBuilder", "toString", "()Ljava/lang/String;", true)
	a.areturn()
	return a.finish(0x0009, "replaceEmpty", "(Ljava/lang/String;Ljava/lang/String;)Ljava/lang/String;")
}

func emitStringSlot(a *assembler, index int) {
	a.aload(5)
	a.getfield(stringArrayClass, "data", stringArrayData)
	a.iload(index)
}

func emitSubstringEnd(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "java/lang/String"})
	a.noteLocal(1, vinfo{kind: vtLong})
	a.noteLocal(3, vinfo{kind: vtInt})
	a.noteLocal(4, vinfo{kind: vtInt})
	a.iconst(0)
	a.istore(3)
	a.iconst(0)
	a.istore(4)
	a.lload(1)
	a.lconst(0)
	a.lcmp()
	a.ifBranch(0x9b, "neg")
	a.aload(0)
	a.iconst(0)
	a.aload(0)
	a.invoke(0xb6, "java/lang/String", "length", "()I", true)
	a.invoke(0xb6, "java/lang/String", "codePointCount", "(II)I", true)
	a.istore(3)
	a.lload(1)
	a.iload(3)
	a.i2l()
	a.lcmp()
	a.ifBranch(0x9d, "wide")
	a.lload(1)
	a.l2i()
	a.istore(4)
	a.aload(0)
	a.iconst(0)
	a.iload(4)
	a.invoke(0xb6, "java/lang/String", "offsetByCodePoints", "(II)I", true)
	a.istore(4)
	a.aload(0)
	a.iload(4)
	a.invoke(0xb6, "java/lang/String", "substring", "(I)Ljava/lang/String;", true)
	a.invoke(0xb8, stringClass, "substringOk", "(Ljava/lang/Object;)L"+outcomeClass+";", false)
	a.areturn()
	a.setStack(nil)
	a.label("neg")
	a.ldcString("substring_chars start must be non-negative")
	a.invoke(0xb8, stringClass, "substringFail", "(Ljava/lang/String;)L"+outcomeClass+";", false)
	a.areturn()
	a.setStack(nil)
	a.label("wide")
	a.ldcString("substring_chars start out of range")
	a.invoke(0xb8, stringClass, "substringFail", "(Ljava/lang/String;)L"+outcomeClass+";", false)
	a.areturn()
	return a.finish(0x0009, "substringEnd", "(Ljava/lang/String;J)L"+outcomeClass+";")
}

func emitSubstringLen(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "java/lang/String"})
	a.noteLocal(1, vinfo{kind: vtLong})
	a.noteLocal(3, vinfo{kind: vtLong})
	a.noteLocal(5, vinfo{kind: vtInt})
	a.noteLocal(6, vinfo{kind: vtInt})
	a.noteLocal(7, vinfo{kind: vtInt})
	a.iconst(0)
	a.istore(5)
	a.iconst(0)
	a.istore(6)
	a.iconst(0)
	a.istore(7)
	a.lload(1)
	a.lconst(0)
	a.lcmp()
	a.ifBranch(0x9b, "neg")
	a.aload(0)
	a.iconst(0)
	a.aload(0)
	a.invoke(0xb6, "java/lang/String", "length", "()I", true)
	a.invoke(0xb6, "java/lang/String", "codePointCount", "(II)I", true)
	a.istore(5)
	a.lload(1)
	a.iload(5)
	a.i2l()
	a.lcmp()
	a.ifBranch(0x9d, "wide")
	a.lload(3)
	a.lconst(0)
	a.lcmp()
	a.ifBranch(0x9b, "neglen")
	a.iload(5)
	a.lload(1)
	a.l2i()
	a.isub()
	a.i2l()
	a.lload(3)
	a.lcmp()
	a.ifBranch(0x9b, "span")
	a.lload(1)
	a.l2i()
	a.istore(6)
	a.aload(0)
	a.iconst(0)
	a.iload(6)
	a.invoke(0xb6, "java/lang/String", "offsetByCodePoints", "(II)I", true)
	a.istore(6)
	a.lload(3)
	a.l2i()
	a.istore(7)
	a.aload(0)
	a.iload(6)
	a.iload(7)
	a.invoke(0xb6, "java/lang/String", "offsetByCodePoints", "(II)I", true)
	a.istore(7)
	a.aload(0)
	a.iload(6)
	a.iload(7)
	a.invoke(0xb6, "java/lang/String", "substring", "(II)Ljava/lang/String;", true)
	a.invoke(0xb8, stringClass, "substringOk", "(Ljava/lang/Object;)L"+outcomeClass+";", false)
	a.areturn()
	a.setStack(nil)
	a.label("neg")
	a.ldcString("substring_chars start must be non-negative")
	a.invoke(0xb8, stringClass, "substringFail", "(Ljava/lang/String;)L"+outcomeClass+";", false)
	a.areturn()
	a.setStack(nil)
	a.label("wide")
	a.ldcString("substring_chars start out of range")
	a.invoke(0xb8, stringClass, "substringFail", "(Ljava/lang/String;)L"+outcomeClass+";", false)
	a.areturn()
	a.setStack(nil)
	a.label("neglen")
	a.ldcString("substring_chars length must be non-negative")
	a.invoke(0xb8, stringClass, "substringFail", "(Ljava/lang/String;)L"+outcomeClass+";", false)
	a.areturn()
	a.setStack(nil)
	a.label("span")
	a.ldcString("substring_chars range out of bounds")
	a.invoke(0xb8, stringClass, "substringFail", "(Ljava/lang/String;)L"+outcomeClass+";", false)
	a.areturn()
	return a.finish(0x0009, "substringLen", "(Ljava/lang/String;JJ)L"+outcomeClass+";")
}

func emitSubstringOk(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "java/lang/Object"})
	a.newObject(outcomeClass)
	a.dup()
	a.invoke(0xb7, outcomeClass, "<init>", "()V", true)
	a.dup()
	a.iconst(1)
	a.putfield(outcomeClass, "ok", "Z")
	a.dup()
	a.aload(0)
	a.putfield(outcomeClass, "value", "Ljava/lang/Object;")
	a.areturn()
	return a.finish(0x0009, "substringOk", "(Ljava/lang/Object;)L"+outcomeClass+";")
}

func emitSubstringFail(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: "java/lang/String"})
	a.newObject(rangeErrorClass)
	a.dup()
	a.invoke(0xb7, rangeErrorClass, "<init>", "()V", true)
	a.dup()
	a.aload(0)
	a.putfield(rangeErrorClass, "message", "Ljava/lang/String;")
	a.astore(1, "java/lang/Object")
	a.newObject(outcomeClass)
	a.dup()
	a.invoke(0xb7, outcomeClass, "<init>", "()V", true)
	a.dup()
	a.aload(1)
	a.putfield(outcomeClass, "error", "Ljava/lang/Object;")
	a.areturn()
	return a.finish(0x0009, "substringFail", "(Ljava/lang/String;)L"+outcomeClass+";")
}

func (a *assembler) iconstHigh(hi int) {
	a.iconst(hi)
	a.iconst(8)
	a.ishl()
}

func (a *assembler) iinc(slot, delta int) {
	if slot > 255 || delta < -128 || delta > 127 {
		panic("iinc out of range")
	}
	a.u8(0x84)
	a.u8(byte(slot))
	a.u8(byte(int8(delta)))
}

func (a *assembler) imul() {
	a.pop(vtInt)
	a.pop(vtInt)
	a.u8(0x68)
	a.push(vinfo{kind: vtInt})
}
