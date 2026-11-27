package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) scanIndexAssignment(target *ast.IndexExpression, value ast.Expression) error {
	if g.openIndexAssignment(target) {
		for _, operand := range []ast.Expression{value, target.Object, target.Index} {
			if err := g.scanExpr(operand); err != nil {
				return err
			}
		}
		return nil
	}
	// A native receiver may be introduced by an assignment inside its RHS.
	// Preserve the existing RHS-first scan before requiring that binding.
	if receiver, err := g.inferType(target.Object); err == nil && receiver.kind != kindArray {
		if method, _, found, err := g.indexWriteMethod(target, value); found || err != nil {
			if err != nil {
				return err
			}
			return g.scanProtocolIndexWrite(target, value, method)
		}
	}
	previous, hinted := g.hint, g.hinted
	defer func() { g.hint, g.hinted = previous, hinted }()
	if receiver, err := g.inferType(target.Object); err == nil && receiver.kind == kindArray && receiver.elem != nil {
		if err := g.noteExpectedLambda(value, *receiver.elem); err != nil {
			return err
		}
		g.hint, g.hinted = *receiver.elem, true
	}
	for _, expr := range []ast.Expression{value, target.Object, target.Index} {
		if err := g.scanExpr(expr); err != nil {
			return err
		}
		g.hint, g.hinted = previous, hinted
	}
	obj, err := g.inferType(target.Object)
	if err != nil {
		return err
	}
	if obj.kind != kindArray || obj.elem == nil {
		method, _, _, err := g.indexWriteMethod(target, value)
		if err != nil {
			return err
		}
		return g.scanProtocolIndexWrite(target, value, method)
	}
	return g.planIndexAssignmentValue(target, value, *obj.elem)
}

func (g *gen) emitIndexAssign(target *ast.IndexExpression, value ast.Expression) error {
	return g.emitIndexAssignValue(target, value, false)
}

func (g *gen) emitIndexAssignValue(target *ast.IndexExpression, value ast.Expression, wantValue bool) error {
	if typ, err := g.inferType(value); err == nil && typ.kind == kindNever {
		_, err := g.emitTransferExpr(value)
		return err
	}
	if g.openIndexAssignment(target) {
		return g.emitOpenIndexAssignment(target, value, wantValue)
	}
	if stored, ok := g.indexStoredRHS[target]; ok && g.checkedAssignmentNeeded(value, stored.typ) {
		receiver, err := g.inferType(target.Object)
		if err != nil {
			return err
		}
		return g.emitCheckedAssignmentResult(value, stored.typ, wantValue, receiver.kind == kindArray || g.inDynamicRealm(), nil, func(converted binding) error {
			raw := g.indexRHS[target]
			g.load(converted.slot, converted.typ)
			g.store(raw.slot, raw.typ)
			if raw.slot != stored.slot {
				g.load(converted.slot, converted.typ)
				g.store(stored.slot, stored.typ)
			}
			if err := g.emitIndexAssignmentStore(target, value, wantValue, true); err != nil {
				return err
			}
			if wantValue {
				return g.emitSemanticValue(outcomeType(kindResult, raw.typ))
			}
			return nil
		})
	}
	return g.emitIndexAssignmentStore(target, value, wantValue, false)
}

func (g *gen) emitIndexAssignmentStore(target *ast.IndexExpression, value ast.Expression, wantValue, staged bool) error {
	if method, receiver, found, err := g.indexWriteMethod(target, value); found || err != nil {
		if err != nil {
			return err
		}
		if staged {
			return g.emitStagedProtocolIndexWrite(target, value, method, receiver, wantValue)
		}
		return g.emitProtocolIndexWrite(target, value, method, receiver, wantValue)
	}
	if _, handled, err := g.emitScalarOutcomeIndexValue(target, value, wantValue, staged); handled || err != nil {
		return err
	}
	// Assignment evaluates its RHS before resolving receiver/index (spec 5.3).
	rhs := g.indexRHS[target]
	if !staged {
		if err := g.stageIndexAssignmentValue(target, value); err != nil {
			return err
		}
	}

	obj, err := g.emitExpr(target.Object)
	if err != nil {
		return err
	}
	if obj.kind != kindArray || obj.elem == nil {
		return g.fail(target, "indexing requires an array")
	}
	index, err := g.emitExpr(target.Index)
	if err != nil {
		return err
	}
	if index.kind != kindLong {
		return g.fail(target.Index, "an array index must be i64")
	}
	stored := g.indexStoredRHS[target]
	g.load(stored.slot, stored.typ)
	g.a.invoke(0xb6, obj.class, "set_result", "(J"+obj.elem.descriptor()+")L"+outcomeClass+";", true)
	return g.finishNativeIndexWrite(rhs, target, wantValue)
}
