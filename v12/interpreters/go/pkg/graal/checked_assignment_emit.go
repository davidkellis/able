package graal

import "able/interpreter-go/pkg/ast"

// The converter owns the exceptional conversion edge. The caller preserves
// its JVM operand prefix while committing a write or handling a mismatch.
func (g *gen) emitCheckedAssignment(rhs ast.Expression, storage valType, keep, raiseMismatch bool, prepare func() error, commit func(binding) error) error {
	return g.emitCheckedAssignmentResult(rhs, storage, keep, raiseMismatch, prepare, func(converted binding) error {
		if err := commit(converted); err != nil {
			return err
		}
		if keep {
			g.load(converted.slot, converted.typ)
			return g.emitSemanticValue(converted.typ)
		}
		return nil
	})
}

// Indexed stores supply their own success result, retaining any setter Error.
func (g *gen) emitCheckedAssignmentResult(rhs ast.Expression, storage valType, keep, raiseMismatch bool, prepare func() error, commit func(binding) error) error {
	prefix := append([]vinfo(nil), g.a.stack...)
	if err := g.emitBoundaryValue(rhs); err != nil {
		return err
	}
	if prepare != nil {
		if err := prepare(); err != nil {
			return err
		}
	}
	// The mismatch subject is live only until the failure edge; after the
	// join it leaves the frame so enclosing loops see consistent locals.
	base := append([]vinfo(nil), g.a.locals...)
	var subject binding
	if raiseMismatch {
		subject = g.allocDynamicCallStage(fieldValueType())
		g.a.dup()
		g.store(subject.slot, subject.typ)
	}
	if err := g.emitAssignmentConversion(storage); err != nil {
		return err
	}
	entry := append([]vinfo(nil), g.a.locals...)
	failed, done := g.fresh("assignment_failed"), g.fresh("assignment_done")
	g.a.dup()
	g.a.getfield(outcomeClass, "ok", "Z")
	g.a.ifBranch(0x99, failed)
	g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
	g.unbox(storage)
	converted := g.allocDynamicCallStage(storage)
	g.store(converted.slot, converted.typ)
	if err := commit(converted); err != nil {
		return err
	}
	g.a.gotoLabel(done)
	g.a.setStack(append(append([]vinfo(nil), prefix...), outcomeType(kindResult, storage).vinfo()))
	g.a.locals = append([]vinfo(nil), entry...)
	g.a.label(failed)
	if raiseMismatch {
		g.a.popCat1()
		if err := g.emitPatternMatchError(patternTypeLabel(storage), subject); err != nil {
			return err
		}
	} else if keep {
		g.a.getfield(outcomeClass, "error", "Ljava/lang/Object;")
		g.unbox(errorType())
		if err := g.emitSemanticValue(errorType()); err != nil {
			return err
		}
	} else {
		g.a.popCat1()
	}
	if keep {
		prefix = append(prefix, fieldValueType().vinfo())
	}
	g.a.setStack(prefix)
	g.a.locals = entry
	if raiseMismatch {
		g.a.locals = base
	}
	g.a.label(done)
	if keep {
		// Preserve Future handles when inspecting the assignment result.
		g.a.invoke(0xb6, fieldValueClass, "asOutcome", "()"+fieldValueType().descriptor(), true)
	}
	return nil
}
