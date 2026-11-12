package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitPrint(call *ast.FunctionCall) error {
	if len(call.Arguments) != 1 {
		return g.fail(call, "print expects one argument")
	}
	typ, err := g.emitPrintArgument(call.Arguments[0])
	if err != nil {
		return err
	}
	if typ.kind == kindArray || typ.kind == kindHostHandle || typ.kind == kindFieldValue || typ.kind == kindStruct || typ.kind == kindInterface || typ.kind == kindWide || typ.kind == kindUnion || typ.kind == kindOption || typ.kind == kindResult || typ.kind == kindUnit || typ.kind == kindNil || typ.floating() || (typ.kind == kindLong && (typ.unsigned || typ.character)) {
		if err := g.stringify(call, typ); err != nil {
			return err
		}
		typ = stringType()
	}
	switch typ.kind {
	case kindLong:
		g.a.lstore(g.tempBase)
		g.a.getstatic("java/lang/System", "out", "Ljava/io/PrintStream;")
		g.a.lload(g.tempBase)
		g.a.invoke(0xb6, "java/io/PrintStream", "println", "(J)V", true)
	case kindBool:
		g.a.istore(g.scratchInt)
		g.a.getstatic("java/lang/System", "out", "Ljava/io/PrintStream;")
		g.a.iload(g.scratchInt)
		g.a.invoke(0xb6, "java/io/PrintStream", "println", "(Z)V", true)
	case kindString:
		g.a.astore(g.scratchRef, "java/lang/String")
		g.a.getstatic("java/lang/System", "out", "Ljava/io/PrintStream;")
		g.a.aload(g.scratchRef)
		g.a.invoke(0xb6, "java/io/PrintStream", "println", "(Ljava/lang/String;)V", true)
	case kindPolyFunc, kindFunc, kindFuture:
		g.a.popCat1()
		if typ.kind == kindFuture {
			g.a.ldcString("[future]")
		} else {
			g.a.ldcString("<function>")
		}
		g.a.astore(g.scratchRef, "java/lang/String")
		g.a.getstatic("java/lang/System", "out", "Ljava/io/PrintStream;")
		g.a.aload(g.scratchRef)
		g.a.invoke(0xb6, "java/io/PrintStream", "println", "(Ljava/lang/String;)V", true)
	default:
		return g.fail(call, "print does not accept this value yet")
	}
	return nil
}
