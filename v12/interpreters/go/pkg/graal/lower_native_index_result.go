package graal

import "able/interpreter-go/pkg/ast"

// Only the indexing operation creates an outcome. Receiver/key exceptions
// retain their ordinary raised control flow and execute before these checks.
func (g *gen) emitNativeArrayRead(array valType, at ast.Node, propagate bool) (valType, error) {
	ref, index, _, _ := g.holdSlots()
	g.a.lstore(index)
	g.a.astore(ref, "java/lang/Object")
	prefix := append([]vinfo(nil), g.a.stack...)
	bad, done := g.fresh("native_index_error"), g.fresh("native_index_value")
	g.itemOrJump(array, ref, index, bad)
	resultType := *array.elem
	var sink *outcomeSink
	if !propagate {
		resultType = outcomeType(kindResult, *array.elem)
		sink = g.arraySink(array, resultType)
	}
	if sink != nil {
		if err := g.deliver(sink, *array.elem, resultType, at); err != nil {
			return valType{}, err
		}
	} else if !propagate {
		if err := g.coerce(*array.elem, resultType, at); err != nil {
			return valType{}, err
		}
	}
	result := append([]vinfo(nil), g.a.stack...)
	if sink == nil {
		g.a.gotoLabel(done)
	}
	g.a.setStack(prefix)
	g.a.label(bad)
	g.a.newObject(indexErrorClass)
	g.a.dup()
	g.a.invoke(0xb7, indexErrorClass, "<init>", "()V", true)
	g.a.dup()
	g.a.lload(index)
	g.a.putfield(indexErrorClass, "index", "J")
	g.a.dup()
	g.a.aload(ref)
	g.a.checkcast(array.class)
	g.emitArrayCount(array.class)
	g.a.i2l()
	g.a.putfield(indexErrorClass, "length", "J")
	if sink != nil {
		return valType{kind: kindNever}, g.deliver(sink, errorType(), resultType, at)
	}
	if !propagate {
		g.makeFailure(resultType)
	} else if err := g.emitIndexFailure(*array.elem, at); err != nil {
		return valType{}, err
	}
	g.a.setStack(result)
	g.a.label(done)
	return resultType, nil
}

// loadNativeElement pushes the element at the index in slot index of the array
// in slot ref, or jumps to bad with nothing pushed.
func (g *gen) loadNativeElement(array valType, ref, index int, bad string) {
	layout := layoutArray(array.class, *array.elem)
	if layout.refClass == "" {
		g.loadArrayElement(layout, ref, index, bad)
	} else {
		g.a.lload(index)
		g.a.lconst(0)
		g.a.lcmp()
		g.a.ifBranch(0x9b, bad)
		g.a.lload(index)
		g.a.aload(ref)
		g.a.checkcast(array.class)
		g.emitArrayCount(array.class)
		g.a.i2l()
		g.a.lcmp()
		g.a.ifBranch(0x9c, bad)
		g.a.aload(ref)
		g.a.checkcast(array.class)
		if openArrayClass(array.class) {
			g.a.lload(index)
			g.a.invoke(0xb6, array.class, "read_slot", "(J)"+array.elem.descriptor(), true)
		} else {
			g.a.getfield(array.class, "data", layout.dataDesc)
			g.a.lload(index)
			g.a.l2i()
			layout.loadElem(g.a)
		}
	}
}

func (g *gen) indexCompoundShape(index *ast.IndexExpression) (valType, valType, bool, error) {
	if payload, native := g.nativeIndexPayload(index); native {
		key, err := g.inferType(index.Index)
		if err != nil {
			return valType{}, valType{}, false, err
		}
		return key, payload, true, nil
	}
	getter, _, found, err := g.indexReadMethod(index)
	if err != nil || !found {
		return valType{}, valType{}, found, err
	}
	return getter.params[1], *getter.ret.elem, true, nil
}

// The setter's success marker is internal. A single-location assignment yields
// its staged RHS after success, or the setter's original Error after failure.
func (g *gen) finishNativeIndexWrite(rhs binding, at ast.Node) error {
	done := g.fresh("native_index_assignment_result")
	g.a.dup()
	g.a.getfield(outcomeClass, "ok", "Z")
	g.a.ifBranch(0x99, done)
	g.a.popCat1()
	g.load(rhs.slot, rhs.typ)
	if err := g.coerce(rhs.typ, outcomeType(kindResult, rhs.typ), at); err != nil {
		return err
	}
	g.a.label(done)
	return nil
}

// finishWrite takes the setter's `!void` of a write whose value is unused: a
// failure is raised (spec 14.1.1).
func (g *gen) finishWrite() {
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	failed, done := g.fresh("index_write_failed"), g.fresh("index_write_done")
	g.a.dup()
	g.a.getfield(outcomeClass, "ok", "Z")
	g.a.ifBranch(0x99, failed)
	outcome := append([]vinfo(nil), g.a.stack...)
	g.a.popCat1()
	g.a.gotoLabel(done)
	g.a.setStack(outcome)
	g.a.label(failed)
	g.a.getfield(outcomeClass, "error", "Ljava/lang/Object;")
	g.wrapRaised()
	g.a.setStack(prefix)
	g.a.label(done)
}

// finishOpenWrite is finishWrite for the result of a run-time setter.
func (g *gen) finishOpenWrite() error {
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	failed, done := g.fresh("open_write_failed"), g.fresh("open_write_done")
	g.a.dup()
	g.a.invoke(0xb6, fieldValueClass, "writeFailed", "()Z", true)
	g.a.ifBranch(0x9a, failed)
	outcome := append([]vinfo(nil), g.a.stack...)
	g.a.popCat1()
	g.a.gotoLabel(done)
	g.a.setStack(outcome)
	g.a.label(failed)
	if err := g.coerce(fieldValueType(), errorType(), nil); err != nil {
		return err
	}
	g.wrapRaised()
	g.a.setStack(prefix)
	g.a.label(done)
	return nil
}
