package graal

import "able/interpreter-go/pkg/ast"

// A proven non-escaping bool array needs one bit per element. The original
// literal and complete use proof still determine its length and lifetime.
func (g *gen) emitPackedBoolDeclaration(array *scalarArray) error {
	var bits uint64
	constant := true
	for i, expression := range array.literal.Elements {
		literal, ok := expression.(*ast.BooleanLiteral)
		if !ok {
			constant = false
			break
		}
		if literal.Value {
			bits |= uint64(1) << i
		}
	}
	if constant {
		g.a.lconst(int64(bits))
		g.store(array.packed.slot, longType())
		return nil
	}
	g.a.lconst(0)
	g.store(array.packed.slot, longType())
	for i, expression := range array.literal.Elements {
		typ, err := g.emitExpr(expression)
		if err != nil {
			return err
		}
		if typ.kind != kindBool {
			return g.fail(expression, "bool array element required")
		}
		g.a.i2l()
		if i != 0 {
			g.a.iconst(i)
			g.a.lshl()
		}
		g.load(array.packed.slot, longType())
		g.a.lor()
		g.store(array.packed.slot, longType())
	}
	return nil
}

func (g *gen) emitPackedBoolElement(site scalarArrayIndex, constant *int) {
	shift := func() {
		if constant != nil {
			g.a.iconst(*constant)
		} else {
			g.load(site.index.slot, longType())
			g.a.l2i()
		}
	}
	g.load(site.array.packed.slot, longType())
	if site.write {
		g.a.lconst(1)
		shift()
		g.a.lshl()
		g.a.lconst(-1)
		g.a.lxor()
		g.a.land()
		g.load(site.value.slot, boolType())
		g.a.i2l()
		shift()
		g.a.lshl()
		g.a.lor()
		g.store(site.array.packed.slot, longType())
	} else {
		shift()
		g.a.lushr()
		g.a.lconst(1)
		g.a.land()
		g.a.l2i()
	}
}

func (a *assembler) lushr() {
	a.pop(vtInt)
	a.pop(vtLong)
	a.u8(0x7d)
	a.push(vinfo{kind: vtLong})
}
