package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitValueBlock(block *ast.BlockExpression) (valType, error) {
	return g.emitValueBlockTail(block, g.emitStatementValue)
}

func (g *gen) emitValueBlockTail(block *ast.BlockExpression, tail func(ast.Statement) (valType, error)) (valType, error) {
	if plan := g.openIndexCompound(block); plan != nil {
		value, err := g.emitOpenIndexCompound(plan)
		if err == nil && value.kind != kindNever {
			g.a.invoke(0xb6, fieldValueClass, "asOutcome", "()"+fieldValueType().descriptor(), true)
		}
		return value, err
	}
	block = g.plannedIndexBlock(block)
	if block == nil || len(block.Body) == 0 {
		g.emitUnit()
		return unitType(), nil
	}
	last := len(block.Body) - 1
	if last == 0 {
		g.initializeLocalFunctions(block.Body)
	}
	terminated, err := g.emitStmtList(block.Body[:last])
	if err != nil {
		return valType{}, err
	}
	if terminated {
		return valType{kind: kindNever}, nil
	}
	want, convert := g.designatedTail(block.Body[last], g.hint)
	got, err := tail(block.Body[last])
	if err != nil || !convert || got.kind == kindNever || got.same(want) {
		return got, err
	}
	return want, g.coerce(got, want, block.Body[last])
}

// designatedTail reports a block's value that converts to the interface its
// context expects only by a designation written inside the block: the
// conversion then belongs inside the block too (§10.3.5).
func (g *gen) designatedTail(tail ast.Statement, want valType) (valType, bool) {
	scope := designationRegionOf[tail]
	if !g.hinted || scope == nil || scope == g.region || !holdsInterface(want) {
		return valType{}, false
	}
	got, err := g.statementValueType(tail)
	if err != nil || got.kind == kindNever || g.assignable(got, want) {
		return valType{}, false
	}
	defer g.inRegion(tail)()
	return want, g.assignable(got, want)
}
