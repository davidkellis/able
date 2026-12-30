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
	if !printsUnformatted(typ) {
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
	}
	return nil
}

// printsUnformatted reports a value that Console prints without a String.
func printsUnformatted(typ valType) bool {
	switch typ.kind {
	case kindLong:
		return !typ.unsigned && !typ.character
	case kindBool, kindFloat, kindDouble, kindString:
		return true
	}
	return false
}
