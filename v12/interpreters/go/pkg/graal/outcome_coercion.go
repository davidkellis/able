package graal

import "able/interpreter-go/pkg/ast"

// Shorthand carriers and explicit unions use the same leaf values. Conversion
// preserves payload identity and the operand-stack prefix on both alternatives.
func (g *gen) mapOutcomeValue(got, want valType, at ast.Node) error {
	if !g.assignable(got, want) && !g.inDynamicRealm() {
		return g.fail(at, "outcome value does not match %s", want.String())
	}
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	success, done := g.fresh("outcome_convert_success"), g.fresh("outcome_converted")
	g.a.dup()
	g.a.getfield(outcomeClass, "ok", "Z")
	g.a.ifBranch(0x9a, success)
	failure := nilType()
	if got.kind == kindResult {
		failure = errorType()
		g.a.getfield(outcomeClass, "error", "Ljava/lang/Object;")
		g.unbox(failure)
	} else {
		g.a.popCat1()
		g.a.aconstNull()
		g.a.checkcast("java/lang/Object")
	}
	if err := g.coerce(failure, want, at); err != nil {
		return err
	}
	g.a.gotoLabel(done)
	g.a.setStack(append(append([]vinfo(nil), prefix...), got.vinfo()))
	g.a.label(success)
	g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
	g.unbox(*got.elem)
	if err := g.coerce(*got.elem, want, at); err != nil {
		return err
	}
	g.a.setStack(append(prefix, want.vinfo()))
	g.a.label(done)
	return nil
}
