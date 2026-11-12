package graal

import "able/interpreter-go/pkg/ast"

// Result is the language union Error | T. Dynamic member selection on an
// inferred result must inspect its active value rather than its carrier class.
func (g *gen) emitResultErrorMethod(obj valType, name string, at ast.Node) (valType, error) {
	prefix := append([]vinfo(nil), g.a.stack...)
	failure := g.fresh("result_error_method")
	g.a.dup()
	g.a.getfield(outcomeClass, "ok", "Z")
	g.a.ifBranch(0x99, failure)
	g.a.popCat1()
	g.a.ldcString("method " + name + " requires an Error value")
	g.emitStringRaise()
	g.a.setStack(prefix)
	g.a.label(failure)
	g.a.getfield(outcomeClass, "error", "Ljava/lang/Object;")
	g.a.checkcast(errorClass)
	typ, _, err := g.emitIfaceMethod(errorType(), name, nil, nil, at)
	return typ, err
}
