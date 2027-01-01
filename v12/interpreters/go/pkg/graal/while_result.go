package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) scanWhile(loop *ast.WhileLoop) error {
	if _, exists := g.whileResults[loop]; exists {
		return nil
	}
	if loop.Body == nil {
		return g.fail(loop, "while is missing a body")
	}
	if err := g.scanCondition(loop.Condition); err != nil {
		return err
	}
	g.noteBreakContext(loop.Body, "")
	if err := g.scanStmts(loop.Body.Body); err != nil {
		return err
	}
	g.scanWhileAdditions(loop)
	g.scanIndexRangeLoop(loop)
	g.scanPrimitiveChunks(loop)
	g.scanOpenBoundLoop(loop)
	var types []valType
	if !whileAlways(loop) {
		types = append(types, unitType())
	}
	types = append(types, g.sequenceBreakTypes(loop.Body)...)
	if g.statementTerminates(loop.Condition) {
		types = []valType{{kind: kindNever}}
	}
	typ, err := g.joinFlowTypes(types)
	if err != nil {
		return err
	}
	g.whileResults[loop] = g.allocSlot(typ)
	return nil
}

func (g *gen) emitWhileValue(loop *ast.WhileLoop, asValue bool) (valType, error) {
	defer g.enterWhileStepProof(loop)()
	result, exists := g.whileResults[loop]
	if !exists {
		return valType{}, g.fail(loop, "while was not scanned")
	}
	if g.statementTerminates(loop.Condition) {
		err := g.emitCondition(loop.Condition)
		if err == transferredOperand {
			return valType{kind: kindNever}, nil
		}
		return valType{}, err
	}
	defer g.enterPrivateArrayReserve(loop)()
	if asValue && !whileAlways(loop) {
		g.emitUnit()
		if err := g.coerce(unitType(), result.typ, loop); err != nil {
			return valType{}, err
		}
		g.store(result.slot, result.typ)
	}
	defer g.enterWhileAdditionGuards(loop)()
	appends, bulk := g.whileAppendProof(loop)
	if !bulk {
		if emitted, typ, err := g.emitWhileForms(loop, asValue, result); emitted || err != nil {
			return typ, err
		}
	}
	head, end := g.fresh("while"), g.fresh("wend")
	base := append([]vinfo(nil), g.a.stack...)
	release := func() {}
	if bulk {
		var chunk binding
		chunk, release = g.appendChunkSlot()
		g.a.label(head)
		g.emitPrimitiveAppend(appends, chunk, head)
	} else {
		g.a.label(head)
	}
	if !whileAlways(loop) {
		if err := g.emitCondition(loop.Condition); err != nil {
			return valType{}, err
		}
		g.a.ifBranch(0x99, end)
	}
	g.loopStack = append(g.loopStack, loopTarget{cont: head, brk: end, valued: asValue,
		result: result, depth: len(g.ensureStack), prefix: base})
	terminated, err := g.emitStmtList(loop.Body.Body)
	g.endLoop()
	if err != nil {
		return valType{}, err
	}
	if !terminated {
		g.a.gotoLabel(head)
	}
	if result.typ.kind == kindNever {
		return result.typ, nil
	}
	g.a.setStack(base)
	g.a.label(end)
	release()
	if asValue {
		g.load(result.slot, result.typ)
		return result.typ, nil
	}
	return valType{kind: kindVoid}, nil
}

// emitWhileForms tries the lowerings that replace the whole loop.
func (g *gen) emitWhileForms(loop *ast.WhileLoop, asValue bool, result binding) (bool, valType, error) {
	if emitted, typ, err := g.emitRemainderLoop(loop, asValue, result); emitted || err != nil {
		return true, typ, err
	}
	if emitted, typ, err := g.emitOpenBoundLoop(loop, asValue, result); emitted || err != nil {
		return true, typ, err
	}
	if emitted, typ, err := g.emitIndexRangeLoop(loop, asValue, result); emitted || err != nil {
		return true, typ, err
	}
	if emitted, typ, err := g.emitReductionChunks(loop, asValue, result); emitted || err != nil {
		return true, typ, err
	}
	if emitted, typ, err := g.emitPrimitiveChunks(loop, asValue, result); emitted || err != nil {
		return true, typ, err
	}
	return false, valType{}, nil
}

func whileAlways(loop *ast.WhileLoop) bool {
	literal, ok := loop.Condition.(*ast.BooleanLiteral)
	return ok && literal.Value
}
