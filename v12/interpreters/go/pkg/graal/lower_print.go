package graal

import "able/interpreter-go/pkg/ast"

const consoleClass = "able/prog/Console"

func (g *gen) emitPrint(call *ast.FunctionCall) error {
	if len(call.Arguments) != 1 {
		return g.fail(call, "print expects one argument")
	}
	typ, err := g.emitPrintArgument(call.Arguments[0])
	if err != nil {
		return err
	}
	if typ.kind == kindArray || typ.kind == kindHostHandle || typ.kind == kindFieldValue || typ.kind == kindStruct || typ.kind == kindInterface || typ.kind == kindWide || typ.kind == kindUnion || typ.kind == kindOption || typ.kind == kindResult || typ.kind == kindUnit || typ.kind == kindNil || (typ.kind == kindLong && (typ.unsigned || typ.character)) {
		if err := g.stringify(call, typ); err != nil {
			return err
		}
		typ = stringType()
	}
	// Console buffers standard output; see dynruntime/Console.java.
	switch typ.kind {
	case kindLong:
		g.a.invoke(0xb8, consoleClass, "println", "(J)V", false)
	case kindBool:
		g.a.invoke(0xb8, consoleClass, "println", "(Z)V", false)
	case kindFloat, kindDouble:
		// Formatted straight into the buffer (FloatDisplay), like Numerics.format.
		g.a.invoke(0xb8, consoleClass, "println", "("+typ.descriptor()+")V", false)
	case kindString:
		g.a.invoke(0xb8, consoleClass, "println", "(Ljava/lang/String;)V", false)
	case kindPolyFunc, kindFunc, kindFuture:
		g.a.popCat1()
		if typ.kind == kindFuture {
			g.a.ldcString("[future]")
		} else {
			g.a.ldcString("<function>")
		}
		g.a.invoke(0xb8, consoleClass, "println", "(Ljava/lang/String;)V", false)
	default:
		return g.fail(call, "print does not accept this value yet")
	}
	return nil
}
