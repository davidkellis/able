package graal

import "able/interpreter-go/pkg/ast"

// Forwarded payloads assume a failed access terminates the current flow. An
// ordinary outcome can continue after Error, so retain that assumption only
// for read-only arrays whose every access explicitly propagates.
func (g *gen) scalarProofOnlyPropagates(proof scalarArrayProof) bool {
	ordinary := map[*ast.IndexExpression]bool{}
	walkScalarArrayAST(g.fn.fn.Body, nil, false, func(node, parent ast.Node, _ bool) {
		if index, ok := node.(*ast.IndexExpression); ok {
			propagation, wrapped := parent.(*ast.PropagationExpression)
			if !wrapped || propagation.Expression != index {
				ordinary[index] = true
			}
		}
	})
	for _, index := range proof.indexes {
		if index.write || ordinary[index.expr] {
			return false
		}
	}
	return true
}

// Keep the logical Result type while storing the array itself in locals. The
// operation's bounds failure is a value; RHS/key exceptions still raise before
// reaching the selection branches. Explicit propagation uses the unboxed lane.
func (g *gen) emitScalarOutcomeIndex(expr *ast.IndexExpression, value ast.Expression, wantValue bool) (valType, bool, error) {
	return g.emitScalarOutcomeIndexValue(expr, value, wantValue, false)
}

func (g *gen) emitScalarOutcomeIndexValue(expr *ast.IndexExpression, value ast.Expression, wantValue, staged bool) (valType, bool, error) {
	if g.scalarArrays == nil {
		return valType{}, false, nil
	}
	site, ok := g.scalarArrays.indexes[expr]
	if !ok {
		return valType{}, false, nil
	}
	site.outcome = true
	result := outcomeType(kindResult, site.array.elem)
	if site.write {
		result = outcomeType(kindResult, g.indexRHS[expr].typ)
		if !wantValue {
			result = valType{kind: kindVoid}
		}
	}
	prefix := append([]vinfo(nil), g.a.stack...)
	if site.write && !staged {
		if err := g.stageIndexAssignmentValue(expr, value); err != nil {
			return valType{}, true, err
		}
		if err := g.stageScalarTextSize(site, value); err != nil {
			return valType{}, true, err
		}
	}
	key, err := g.emitExpected(expr.Index, longType())
	if err != nil {
		return valType{}, true, err
	}
	if key.kind != kindLong {
		return valType{}, true, g.fail(expr.Index, "an array index must be an integer")
	}
	g.store(site.index.slot, longType())
	finish := func() error {
		payload := site.array.elem
		if site.write {
			if !wantValue {
				return nil
			}
			raw := g.indexRHS[expr]
			g.load(raw.slot, raw.typ)
			payload = raw.typ
		}
		return g.coerce(payload, result, expr)
	}
	if literal := integerLiteralValue(expr.Index); site.array.affine == nil && literal != nil && literal.IsInt64() {
		at := literal.Int64()
		if at >= 0 && at < int64(len(site.array.elements)) && site.array.packed == nil {
			g.emitScalarElement(site, int(at))
			return result, true, finish()
		}
		if site.array.packed != nil && at >= 0 && at < int64(len(site.array.literal.Elements)) {
			index := int(at)
			g.emitPackedBoolElement(site, &index)
			return result, true, finish()
		}
	}
	bad, ready, done := g.fresh("scalar_outcome_bounds"), g.fresh("scalar_outcome_ready"), g.fresh("scalar_outcome_done")
	g.load(site.index.slot, longType())
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x9b, bad)
	g.load(site.index.slot, longType())
	g.a.lconst(int64(len(site.array.literal.Elements)))
	g.a.lcmp()
	g.a.ifBranch(0x9c, bad)
	if site.array.affine != nil {
		g.emitAffineScalarElement(site, prefix, ready)
		g.a.gotoLabel(ready)
	} else if site.array.packed != nil {
		g.emitPackedBoolElement(site, nil)
		g.a.gotoLabel(ready)
	} else if len(site.array.literal.Elements) >= 16 {
		labels := make([]string, len(site.array.literal.Elements))
		for i := range labels {
			labels[i] = g.fresh("scalar_outcome_element")
		}
		g.load(site.index.slot, longType())
		g.a.l2i()
		g.a.tableSwitch(labels, bad)
		for i, label := range labels {
			g.a.setStack(prefix)
			g.a.label(label)
			g.emitScalarElement(site, i)
			g.a.gotoLabel(ready)
		}
	} else {
		var choose func(int, int)
		choose = func(lo, hi int) {
			if hi-lo == 1 {
				g.emitScalarElement(site, lo)
				g.a.gotoLabel(ready)
				return
			}
			middle := (lo + hi) / 2
			right := g.fresh("scalar_outcome_right")
			g.load(site.index.slot, longType())
			g.a.lconst(int64(middle))
			g.a.lcmp()
			g.a.ifBranch(0x9c, right)
			choose(lo, middle)
			g.a.setStack(prefix)
			g.a.label(right)
			choose(middle, hi)
		}
		choose(0, len(site.array.literal.Elements))
	}
	g.a.setStack(prefix)
	g.a.label(bad)
	failure := site
	failure.outcome = !site.write || wantValue // an unused write raises
	if err := g.emitScalarIndexError(failure, result, expr); err != nil {
		return valType{}, true, err
	}
	if failure.outcome {
		g.a.gotoLabel(done)
	}
	success := append([]vinfo(nil), prefix...)
	if !site.write {
		success = append(success, site.array.elem.vinfo())
	}
	g.a.setStack(success)
	g.a.label(ready)
	if err := finish(); err != nil {
		return valType{}, true, err
	}
	stack := append([]vinfo(nil), prefix...)
	if result.kind != kindVoid {
		stack = append(stack, result.vinfo())
	}
	g.a.setStack(stack)
	g.a.label(done)
	return result, true, nil
}
