package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) indexWriteMethod(target *ast.IndexExpression, rhs ast.Expression) (*callableCandidate, valType, bool, error) {
	getter, value, found, err := g.indexReadMethod(target)
	if !found || err != nil {
		return nil, value, found, err
	}
	argument := rhs
	previous := g.overlay
	if g.checkedAssignmentNeeded(rhs, *getter.ret.elem) {
		name := g.fresh("$index_value_contract")
		g.overlay = g.withOverlay(name, binding{typ: *getter.ret.elem})
		argument = ast.ID(name)
	}
	setter, err := g.protocolMethod(value, "IndexMut", "set", []ast.Expression{target.Index, argument}, target)
	g.overlay = previous
	if err != nil {
		return nil, value, true, err
	}
	if setter == nil {
		return nil, value, true, g.fail(target, "indexed mutation requires an applicable IndexMut implementation")
	}
	if !getter.params[1].same(setter.params[1]) || !getter.ret.elem.same(setter.params[2]) {
		return nil, value, true, g.fail(target, "Index and IndexMut must agree on key and value types")
	}
	if setter.ret.kind != kindResult || setter.ret.elem == nil || setter.ret.elem.kind != kindUnit {
		return nil, value, true, g.fail(target, "IndexMut.set must return !void")
	}
	return setter, value, true, nil
}

func (g *gen) scanProtocolIndexWrite(target *ast.IndexExpression, rhs ast.Expression, method *callableCandidate) error {
	if err := g.planIndexAssignmentValue(target, rhs, method.params[2]); err != nil {
		return err
	}
	for i, expr := range []ast.Expression{rhs, target.Object, target.Index} {
		saved, hinted := g.hint, g.hinted
		if i != 1 {
			want := method.params[2]
			if i == 2 {
				want = method.params[1]
			}
			if err := g.noteExpectedLambda(expr, want); err != nil {
				return err
			}
			g.hint, g.hinted = want, true
		}
		err := g.scanExpr(expr)
		g.hint, g.hinted = saved, hinted
		if err != nil {
			return err
		}
	}
	return nil
}

func (g *gen) emitProtocolIndexWrite(target *ast.IndexExpression, rhs ast.Expression, method *callableCandidate, receiver valType, wantValue bool) error {
	if err := g.stageIndexAssignmentValue(target, rhs); err != nil {
		return err
	}
	return g.emitStagedProtocolIndexWrite(target, rhs, method, receiver, wantValue)
}

func (g *gen) emitStagedProtocolIndexWrite(target *ast.IndexExpression, rhs ast.Expression, method *callableCandidate, receiver valType, wantValue bool) error {
	slot := g.indexRHS[target]
	stored := g.indexStoredRHS[target]

	if _, err := g.emitExpr(target.Object); err != nil {
		return err
	}
	name := fmt.Sprintf("$index_rhs_%d", slot.slot)
	saved := g.overlay
	g.overlay = g.withOverlay(name, stored)
	defer func() { g.overlay = saved }()
	staged := ast.ID(name)
	ast.SetSpan(staged, rhs.Span())
	sourceOrigins[staged] = sourceFile(rhs, g.file)
	call := *method
	call.arguments = []ast.Expression{target.Index, staged}
	result, err := g.emitProtocolMethod(&call, receiver, target)
	if err != nil {
		return err
	}
	if wantValue {
		// Preserve the setter's Error; success carries the staged RHS, without
		// re-evaluating the address or calling get to read the location back.
		done := g.fresh("index_assignment_result")
		g.a.dup()
		g.a.getfield(outcomeClass, "ok", "Z")
		g.a.ifBranch(0x99, done)
		g.discard(result)
		g.load(slot.slot, slot.typ)
		if err := g.coerce(slot.typ, outcomeType(kindResult, slot.typ), rhs); err != nil {
			return err
		}
		g.a.label(done)
	} else {
		g.discard(result)
	}
	return nil
}
