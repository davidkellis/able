package graal

import "able/interpreter-go/pkg/ast"

// Outcome tags encode the same logical nil/Error/payload alternatives as
// unions. Pattern guards inspect those values, including nested shorthand.
// Nominal unions remain intact and keep their ordinary pattern machinery.
func (g *gen) emitOutcomePattern(pat ast.Pattern, expect valType, next string, load func()) error {
	prefix := append([]vinfo(nil), g.a.stack...)
	present, matched := g.fresh("pattern_present"), g.fresh("pattern_matched")
	load()
	g.a.getfield(outcomeClass, "ok", "Z")
	g.a.ifBranch(0x9a, present)
	failure := nilType()
	failedLoad := func() {
		g.a.aconstNull()
		g.a.checkcast("java/lang/Object")
	}
	if expect.kind == kindResult {
		failure = errorType()
		failedLoad = func() {
			load()
			g.a.getfield(outcomeClass, "error", "Ljava/lang/Object;")
			g.unbox(failure)
		}
	}
	if err := g.emitPatternOn(pat, failure, next, failedLoad); err != nil {
		return err
	}
	g.a.gotoLabel(matched)
	g.a.setStack(prefix)
	g.a.label(present)
	if err := g.emitPatternOn(pat, *expect.elem, next, func() {
		load()
		g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
		g.unbox(*expect.elem)
	}); err != nil {
		return err
	}
	g.a.label(matched)
	return nil
}

func (g *gen) emitConvertedPattern(pat *ast.TypedPattern, from, to valType, next string, load func()) error {
	converted, planned := g.typedConversions[pat]
	if !planned {
		return g.fail(pat, "typed pattern conversion was not planned")
	}
	load()
	if err := g.coerce(from, to, pat); err != nil {
		return err
	}
	g.store(converted.slot, to)
	return g.emitPatternOn(pat.Pattern, to, next, func() { g.load(converted.slot, to) })
}

func (g *gen) patternNeedsOutcomeValue(pat ast.Pattern, expect valType) bool {
	if (expect.kind != kindOption && expect.kind != kindResult) || expect.elem == nil {
		return false
	}
	switch p := pat.(type) {
	case *ast.WildcardPattern:
		return false
	case *ast.Identifier:
		_, bound := g.patBind[p]
		return !bound
	case *ast.TypedPattern:
		typ, err := g.testedType(p.TypeAnnotation)
		return err != nil || !valueType(typ).same(expect)
	}
	return true
}

// An unguarded preceding clause has excluded every other logical alternative.
// Decode nested tags without claiming that excluded leaves are assignable.
func (g *gen) emitOutcomeResidual(expect, narrowed valType) error {
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	present, done := g.fresh("residual_present"), g.fresh("residual_unwrapped")
	g.a.dup()
	g.a.getfield(outcomeClass, "ok", "Z")
	g.a.ifBranch(0x9a, present)
	failure := nilType()
	if expect.kind == kindResult {
		failure = errorType()
		g.a.getfield(outcomeClass, "error", "Ljava/lang/Object;")
		g.unbox(failure)
	} else {
		g.a.popCat1()
		g.a.aconstNull()
		g.a.checkcast("java/lang/Object")
	}
	falls, err := g.emitResidualAlternative(failure, narrowed)
	if err != nil {
		return err
	}
	if falls {
		g.a.gotoLabel(done)
	}
	g.a.setStack(append(prefix, expect.vinfo()))
	g.a.label(present)
	g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
	elem := *expect.elem
	g.unbox(elem)
	if _, err := g.emitResidualAlternative(elem, narrowed); err != nil {
		return err
	}
	g.a.setStack(append(prefix, narrowed.vinfo()))
	g.a.label(done)
	return nil
}
