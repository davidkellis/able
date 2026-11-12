package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) zeroScalarArraySlots() {
	if g.scalarArrays == nil {
		return
	}
	for _, slot := range g.scalarArrays.slots {
		switch slot.typ.kind {
		case kindFloat, kindDouble:
			g.a.floatConst(0, slot.typ.vinfo())
			g.a.floatStore(slot.slot, slot.typ.vinfo())
		case kindLong:
			g.a.lconst(0)
			g.a.lstore(slot.slot)
		case kindBool:
			g.a.iconst(0)
			g.a.istore(slot.slot)
		default:
			g.a.aconstNull()
			g.a.checkcast(slot.typ.class)
			g.a.astore(slot.slot, slot.typ.class)
		}
	}
}

func (g *gen) emitScalarDeclaration(expr *ast.AssignmentExpression) (bool, error) {
	if g.scalarArrays == nil {
		return false, nil
	}
	array := g.scalarArrays.decls[expr]
	if array == nil {
		return false, nil
	}
	if array.packed != nil {
		return true, g.emitPackedBoolDeclaration(array)
	}
	for i, element := range array.literal.Elements {
		typ, err := g.emitExpected(element, array.elem)
		if err != nil {
			return true, err
		}
		if err := g.coerce(typ, array.elem, element); err != nil {
			return true, err
		}
		g.store(array.elements[i].slot, array.elem)
		if len(array.byteSizes) != 0 {
			g.a.lconst(int64(len(element.(*ast.StringLiteral).Value)))
			g.store(array.byteSizes[i].slot, longType())
		}
	}
	return true, nil
}

func (g *gen) emitScalarArrayMetadata(call *ast.FunctionCall) (valType, bool) {
	if g.scalarArrays == nil {
		return valType{}, false
	}
	array := g.scalarArrays.methods[call]
	if array == nil {
		return valType{}, false
	}
	name := call.Callee.(*ast.MemberAccessExpression).Member.(*ast.Identifier).Name
	if name == "is_empty" {
		g.a.iconst(0)
		return boolType(), true
	}
	g.a.lconst(int64(len(array.literal.Elements)))
	return arrayCountType(name), true
}

func (g *gen) emitScalarIndex(expr *ast.IndexExpression, value ast.Expression) (valType, bool, error) {
	if g.scalarArrays == nil {
		return valType{}, false, nil
	}
	if value == nil && g.propagatingIndex != expr {
		return g.emitScalarOutcomeIndex(expr, nil, true)
	}
	if value == nil {
		if forwarded, ok := g.scalarArrays.forwards[expr]; ok {
			g.load(forwarded.slot, forwarded.typ)
			return forwarded.typ, true, nil
		}
	}
	site, ok := g.scalarArrays.indexes[expr]
	if !ok {
		return valType{}, false, nil
	}
	site.propagate = g.propagatingIndex == expr
	prefix := append([]vinfo(nil), g.a.stack...)
	if site.write {
		typ, err := g.emitExpected(value, site.array.elem)
		if err != nil {
			return valType{}, true, err
		}
		if err := g.coerce(typ, site.array.elem, value); err != nil {
			return valType{}, true, err
		}
		g.store(site.value.slot, site.array.elem)
		if err := g.stageScalarTextSize(site, value); err != nil {
			return valType{}, true, err
		}
	}
	index, err := g.emitExpected(expr.Index, longType())
	if err != nil {
		return valType{}, true, err
	}
	if index.kind != kindLong {
		return valType{}, true, g.fail(expr.Index, "an array index must be i64")
	}
	g.store(site.index.slot, longType())
	if site.array.affine != nil {
		if err := g.emitAffineScalarIndex(site, expr.Index, prefix); err != nil {
			return valType{}, true, err
		}
		if site.write {
			return valType{kind: kindVoid}, true, nil
		}
		return site.array.elem, true, nil
	}
	// Constant indexes become direct local loads/stores. Runtime indexes use
	// a JVM tableswitch after full-width bounds checks.
	if literal, ok := expr.Index.(*ast.IntegerLiteral); ok && literal.Value != nil && literal.Value.IsInt64() {
		at := literal.Value.Int64()
		if at >= 0 && at < int64(len(site.array.literal.Elements)) {
			g.emitScalarElement(site, int(at))
			if site.write {
				return valType{kind: kindVoid}, true, nil
			}
			return site.array.elem, true, nil
		}
	}
	bad, done := g.fresh("scalar_bounds"), g.fresh("scalar_done")
	g.load(site.index.slot, longType())
	g.a.lconst(0)
	g.a.lcmp()
	g.a.ifBranch(0x9b, bad)
	g.load(site.index.slot, longType())
	g.a.lconst(int64(len(site.array.literal.Elements)))
	g.a.lcmp()
	g.a.ifBranch(0x9c, bad)
	if site.array.packed != nil {
		g.emitPackedBoolElement(site, nil)
		g.a.gotoLabel(done)
	} else if len(site.array.literal.Elements) >= 16 {
		labels := make([]string, len(site.array.literal.Elements))
		for i := range labels {
			labels[i] = g.fresh("scalar_element")
		}
		g.load(site.index.slot, longType())
		g.a.l2i()
		g.a.tableSwitch(labels, bad)
		for i, label := range labels {
			g.a.setStack(prefix)
			g.a.label(label)
			g.emitScalarElement(site, i)
			g.a.gotoLabel(done)
		}
	} else {
		var choose func(int, int)
		choose = func(lo, hi int) {
			if hi-lo == 1 {
				g.emitScalarElement(site, lo)
				g.a.gotoLabel(done)
				return
			}
			mid := (lo + hi) / 2
			right := g.fresh("scalar_right")
			g.load(site.index.slot, longType())
			g.a.lconst(int64(mid))
			g.a.lcmp()
			g.a.ifBranch(0x9c, right)
			choose(lo, mid)
			g.a.setStack(prefix)
			g.a.label(right)
			choose(mid, hi)
		}
		choose(0, len(site.array.literal.Elements))
	}
	g.a.setStack(prefix)
	g.a.label(bad)
	if err := g.emitScalarIndexError(site, expr); err != nil {
		return valType{}, true, err
	}
	result := append([]vinfo(nil), prefix...)
	if !site.write {
		result = append(result, site.array.elem.vinfo())
	}
	g.a.setStack(result)
	g.a.label(done)
	if site.write {
		return valType{kind: kindVoid}, true, nil
	}
	return site.array.elem, true, nil
}

func (g *gen) emitScalarElement(site scalarArrayIndex, index int) {
	if site.array.packed != nil {
		g.emitPackedBoolElement(site, &index)
		return
	}
	if site.write {
		g.load(site.value.slot, site.array.elem)
		g.store(site.array.elements[index].slot, site.array.elem)
		if len(site.array.byteSizes) != 0 {
			g.load(site.byteSize.slot, longType())
			g.store(site.array.byteSizes[index].slot, longType())
		}
	} else {
		g.load(site.array.elements[index].slot, site.array.elem)
		if len(site.array.byteSizes) != 0 {
			g.load(site.array.byteSizes[index].slot, longType())
			g.store(site.byteSize.slot, longType())
		}
	}
}

func (g *gen) emitScalarIndexError(site scalarArrayIndex, at ast.Node) error {
	g.a.newObject(indexErrorClass)
	g.a.dup()
	g.a.invoke(0xb7, indexErrorClass, "<init>", "()V", true)
	g.a.dup()
	g.load(site.index.slot, longType())
	g.a.putfield(indexErrorClass, "index", "J")
	g.a.dup()
	g.a.lconst(int64(len(site.array.literal.Elements)))
	g.a.putfield(indexErrorClass, "length", "J")
	if site.outcome {
		g.packFailure()
		return nil
	}
	if site.propagate && g.fn.ret.kind != kindVoid && g.assignable(errorType(), g.fn.ret) {
		return g.adaptReturn(errorType(), at)
	}
	g.wrapRaised()
	return nil
}
