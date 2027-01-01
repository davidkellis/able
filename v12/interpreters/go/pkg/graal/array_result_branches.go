package graal

import "able/interpreter-go/pkg/ast"

// The array operations with a nil or Error result, by branch where the
// consumer takes the alternatives apart (outcome_sink.go), else as an Outcome.

func (g *gen) arraySink(array, typ valType) *outcomeSink {
	if g.tail == nil || !typ.same(g.tail.want) || openArrayClass(array.class) {
		return nil
	}
	return g.tail
}

// emitArrayElement is `array.get(index)` with both on the stack.
func (g *gen) emitArrayElement(array valType, at ast.Node) (valType, error) {
	typ := outcomeType(kindOption, *array.elem)
	sink := g.arraySink(array, typ)
	if sink == nil {
		g.a.invoke(0xb6, array.class, "get_option", methodDesc([]valType{sizeType()}, typ), true)
		return typ, nil
	}
	ref, index, _, _ := g.holdSlots()
	g.a.lstore(index)
	g.a.astore(ref, "java/lang/Object")
	prefix := append([]vinfo(nil), g.a.stack...)
	missing := g.fresh("array_element_missing")
	g.itemOrJump(array, ref, index, missing)
	if err := g.deliver(sink, *array.elem, typ, at); err != nil {
		return valType{}, err
	}
	g.a.setStack(prefix)
	g.a.label(missing)
	g.a.aconstNull()
	g.a.checkcast("java/lang/Object")
	return valType{kind: kindNever}, g.deliver(sink, nilType(), typ, at)
}

// emitDiscardedCall lowers a call whose `?T` or `!T` nobody looks at, so that
// it need not be built either.
func (g *gen) emitDiscardedCall(call *ast.FunctionCall) (bool, error) {
	if g.tail != nil {
		return false, nil // lowering the call below
	}
	typ, err := g.inferType(call)
	if err != nil {
		return false, nil // the ordinary path reports it
	}
	sink := g.newSink(typ)
	if sink == nil {
		return false, nil
	}
	leave := g.offerSink(sink, call)
	_, err = g.emitStmt(call)
	leave()
	if err != nil || !sink.used {
		return true, err
	}
	done := g.fresh("discarded")
	drop := func(typ valType) error {
		g.discard(typ)
		g.a.gotoLabel(done)
		return nil
	}
	prefix, err := g.dispatchProduced(sink, typ, everyFailure, drop, drop)
	g.a.setStack(prefix)
	g.a.label(done)
	return true, err
}
