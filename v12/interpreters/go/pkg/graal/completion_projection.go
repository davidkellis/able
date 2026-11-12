package graal

import "able/interpreter-go/pkg/ast"

// Match the resolved transparent union, rather than its source spelling. Wider
// unions containing void retain their existing, still-unsettled coercion rules.
func voidCompletionType(value valType) bool {
	alternatives := patternAlternatives(value)
	if len(alternatives) != 2 {
		return false
	}
	unit, failure := false, false
	for _, alternative := range alternatives {
		if alternative.kind == kindUnit {
			unit = true
		} else if alternative.kind == kindInterface && alternative.class == errorClass {
			failure = true
		} else {
			return false
		}
	}
	return unit && failure
}

func (g *gen) coerceOpenVoidCompletion(want valType, at ast.Node) error {
	notError, done := g.fresh("completion_value"), g.fresh("completion_converted")
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	locals := append([]vinfo(nil), g.a.locals...)
	g.a.dup()
	g.a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
	g.a.instanceof(errorClass)
	g.a.ifBranch(0x99, notError)
	g.a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
	g.a.checkcast(errorClass)
	if err := g.coerce(errorType(), want, at); err != nil {
		return err
	}
	g.a.gotoLabel(done)
	g.a.setStack(append(append([]vinfo(nil), prefix...), fieldValueType().vinfo()))
	g.a.locals = append([]vinfo(nil), locals...)
	g.a.label(notError)
	// Preserve the pre-existing non-Error discard conversion; this correction
	// does not decide which other values a union containing void may accept.
	g.a.popCat1()
	g.emitUnit()
	if err := g.coerce(unitType(), want, at); err != nil {
		return err
	}
	g.a.gotoLabel(done)
	g.a.setStack(append(prefix, want.vinfo()))
	g.a.locals = locals
	g.a.label(done)
	return nil
}
