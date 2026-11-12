package graal

import "able/interpreter-go/pkg/ast"

// A helper owns the exceptional conversion edge. Both returned alternatives
// preserve the caller's existing JVM operand prefix without spilling it.
func (g *gen) emitCheckedAssignment(rhs ast.Expression, storage valType, keep bool, commit func(binding) error) error {
	return g.emitCheckedAssignmentResult(rhs, storage, keep, func(converted binding) error {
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
func (g *gen) emitCheckedAssignmentResult(rhs ast.Expression, storage valType, keep bool, commit func(binding) error) error {
	prefix := append([]vinfo(nil), g.a.stack...)
	if err := g.emitBoundaryValue(rhs); err != nil {
		return err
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
	if keep {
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
	g.a.label(done)
	if keep {
		// This operation returns a value or its assignment failure. Inspecting
		// that union must not observe a Future carried by a successful write.
		g.a.invoke(0xb6, fieldValueClass, "asOutcome", "()"+fieldValueType().descriptor(), true)
	}
	return nil
}
