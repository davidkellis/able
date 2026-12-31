package graal

import "able/interpreter-go/pkg/ast"

// Keep the logical RHS separate from its converted setter argument. Both are
// staged before evaluating the address; success exposes the original value.
func (g *gen) planIndexAssignmentValue(target *ast.IndexExpression, value ast.Expression, storage valType) error {
	logical := storage
	if !g.checkedAssignmentNeeded(value, storage) && (storage.kind == kindUnion || storage.kind == kindOption || storage.kind == kindInterface) {
		previous, hinted := g.hint, g.hinted
		g.hint, g.hinted = storage, true
		got, err := g.inferType(value)
		g.hint, g.hinted = previous, hinted
		if err != nil {
			return err
		}
		logical = g.assignmentPayloadType(got, storage)
		if logical.kind == kindVoid {
			return g.fail(value, "indexed assignment needs a value")
		}
		if logical.kind == kindNever {
			logical = storage
		}
	}
	raw := g.allocSlot(logical)
	stored := raw
	if !logical.same(storage) {
		stored = g.allocSlot(storage)
	}
	g.indexRHS[target], g.indexStoredRHS[target] = raw, stored
	return nil
}

func (g *gen) stageIndexAssignmentValue(target *ast.IndexExpression, value ast.Expression) error {
	raw, stored := g.indexRHS[target], g.indexStoredRHS[target]
	got, err := g.emitExpected(value, stored.typ)
	if err != nil {
		return err
	}
	if err := g.coerce(got, raw.typ, value); err != nil {
		return err
	}
	g.store(raw.slot, raw.typ)
	if raw.slot != stored.slot {
		g.load(raw.slot, raw.typ)
		if err := g.coerce(raw.typ, stored.typ, value); err != nil {
			return err
		}
		g.store(stored.slot, stored.typ)
	}
	return nil
}
