package graal

import "able/interpreter-go/pkg/ast"

func compoundOp(op ast.AssignmentOperator) (string, bool) {
	switch op {
	case ast.AssignmentAdd:
		return "+", true
	case ast.AssignmentSub:
		return "-", true
	case ast.AssignmentMul:
		return "*", true
	case ast.AssignmentDiv:
		return "/", true
	case ast.AssignmentMod:
		return "%", true
	case ast.AssignmentBitAnd:
		return ".&", true
	case ast.AssignmentBitOr:
		return ".|", true
	case ast.AssignmentBitXor:
		return ".^", true
	case ast.AssignmentShiftL:
		return ".<<", true
	case ast.AssignmentShiftR:
		return ".>>", true
	default:
		return "", false
	}
}

// The held slots, from holdBase: an object, two longs, an object, a long and,
// at holdData, the backing array of the element being read.
const holdData, holdSlotCount = 8, 9

func (g *gen) holdSlots() (ref, num, rhsNum, rhsRef int) {
	if !g.holdReady {
		g.holdBase = g.totalSlots
		g.totalSlots += holdSlotCount
		g.a.growLocals(g.totalSlots)
		g.holdReady = true
		g.a.newObject("java/lang/Object")
		g.a.dup()
		g.a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
		g.a.astore(g.holdBase, "java/lang/Object")
		g.a.lconst(0)
		g.a.lstore(g.holdBase + 1)
		g.a.lconst(0)
		g.a.lstore(g.holdBase + 3)
		g.a.newObject("java/lang/Object")
		g.a.dup()
		g.a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
		g.a.astore(g.holdBase+5, "java/lang/Object")
		g.a.lconst(0)
		g.a.lstore(g.holdBase + 6)
		g.a.aload(g.holdBase + 5)
		g.a.astore(g.holdBase+holdData, "java/lang/Object")
	}
	base := g.holdBase
	return base, base + 1, base + 3, base + 5
}

func (g *gen) holdExtra() int { return g.holdBase + 6 }

func (g *gen) emitCompoundAssign(expr *ast.AssignmentExpression, op string) error {
	return g.emitCompoundAssignValue(expr, op, false)
}

func (g *gen) emitCompoundAssignValue(expr *ast.AssignmentExpression, op string, wantValue bool) error {
	switch left := expr.Left.(type) {
	case *ast.Identifier:
		if err := g.emitLocalCompound(left.Name, expr.Right, op, expr); err != nil {
			return err
		}
		if wantValue {
			b, _ := g.lookupBinding(left.Name)
			g.load(b.slot, b.typ)
		}
		return nil
	case *ast.IndexExpression:
		return g.emitIndexCompound(left, expr.Right, op, expr, wantValue)
	case *ast.MemberAccessExpression:
		return g.emitFieldCompound(left, expr.Right, op, expr, wantValue)
	case *ast.ImplicitMemberExpression:
		if left.Member == nil {
			return g.fail(expr, "implicit member is missing a name")
		}
		mem := &ast.MemberAccessExpression{Object: &ast.Identifier{Name: "self"}, Member: left.Member}
		return g.emitFieldCompound(mem, expr.Right, op, expr, wantValue)
	default:
		return g.fail(expr, "assignment %s is outside this prototype", expr.Operator)
	}
}

func (g *gen) emitLocalCompound(name string, rhs ast.Expression, op string, at ast.Node) error {
	b, ok := g.lookupBinding(name)
	if !ok {
		return g.fail(at, "unknown name %s", name)
	}
	open := false
	if dynamicPrimitiveOperand(b.typ) {
		var err error
		open, err = g.possibleOpenValue(rhs)
		if err != nil {
			return err
		}
	}
	if b.typ.kind == kindFieldValue || open {
		operation := ast.Bin(op, ast.ID(name), rhs)
		inheritSyntaxSource(at, operation)
		got, err := g.emitBinary(operation)
		if err == nil {
			err = g.coerce(got, b.typ, at)
		}
		if err == nil {
			g.store(b.slot, b.typ)
		}
		return err
	}
	if b.typ.floating() {
		g.load(b.slot, b.typ)
		if err := g.emitFloatCompoundValue(b.typ, rhs, op); err != nil {
			return err
		}
		g.store(b.slot, b.typ)
		return nil
	}
	ref, num, rhsNum, rhsRef := g.holdSlots()
	switch b.typ.kind {
	case kindLong:
		g.load(b.slot, b.typ)
		g.a.lstore(num)
		got, err := g.emitExpected(rhs, b.typ)
		if err != nil {
			return err
		}
		if got.kind != kindLong {
			return g.fail(rhs, "%s expects an i64", op)
		}
		g.a.lstore(rhsNum)
		g.a.lload(num)
		g.a.lload(rhsNum)
		if err := g.emitCompoundOp(op, b.typ, rhs); err != nil {
			return err
		}
		g.store(b.slot, b.typ)
	case kindString:
		if op != "+" {
			return g.fail(at, "assignment %s is outside this prototype", op)
		}
		g.load(b.slot, b.typ)
		g.a.astore(ref, "java/lang/Object")
		got, err := g.emitExpected(rhs, b.typ)
		if err != nil {
			return err
		}
		if got.kind != kindString {
			return g.fail(rhs, "string concatenation expects a string")
		}
		g.a.astore(rhsRef, "java/lang/Object")
		g.a.aload(ref)
		g.a.checkcast("java/lang/String")
		g.a.aload(rhsRef)
		g.a.checkcast("java/lang/String")
		if err := g.emitCompoundOp(op, stringType(), rhs); err != nil {
			return err
		}
		g.store(b.slot, b.typ)
	default:
		return g.fail(at, "assignment %s is outside this prototype", op)
	}
	return nil
}

func (g *gen) emitIndexCompound(target *ast.IndexExpression, rhs ast.Expression, op string, at ast.Node, wantValue bool) error {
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
	ref, num, rhsNum, rhsRef := g.holdSlots()
	extra := g.holdExtra()
	g.a.lstore(num)
	g.a.astore(ref, "java/lang/Object")
	g.a.aload(ref)
	g.a.checkcast(obj.class)
	g.a.lload(num)
	g.a.invoke(0xb6, obj.class, "get", "(J)"+obj.elem.descriptor(), true)
	switch obj.elem.kind {
	case kindFloat, kindDouble:
		if err := g.emitFloatCompoundValue(*obj.elem, rhs, op); err != nil {
			return err
		}
		_, value := g.floatTemps(*obj.elem)
		g.a.floatStore(value, obj.elem.vinfo())
		g.a.aload(ref)
		g.a.checkcast(obj.class)
		g.a.lload(num)
		g.a.floatLoad(value, obj.elem.vinfo())
	case kindLong:
		g.a.lstore(extra)
		got, err := g.emitExpected(rhs, *obj.elem)
		if err != nil {
			return err
		}
		if got.kind != kindLong {
			return g.fail(rhs, "%s expects an i64", op)
		}
		g.a.lstore(rhsNum)
		g.a.lload(extra)
		g.a.lload(rhsNum)
		if err := g.emitCompoundOp(op, *obj.elem, rhs); err != nil {
			return err
		}
		g.a.lstore(extra)
		g.a.aload(ref)
		g.a.checkcast(obj.class)
		g.a.lload(num)
		g.a.lload(extra)
	case kindString:
		if op != "+" {
			return g.fail(at, "assignment %s is outside this prototype", op)
		}
		g.a.astore(rhsRef, "java/lang/Object")
		got, err := g.emitExpected(rhs, *obj.elem)
		if err != nil {
			return err
		}
		if got.kind != kindString {
			return g.fail(rhs, "string concatenation expects a string")
		}
		g.a.aload(rhsRef)
		g.a.checkcast("java/lang/String")
		g.a.swap()
		if err := g.emitCompoundOp(op, stringType(), rhs); err != nil {
			return err
		}
		g.a.astore(rhsRef, "java/lang/Object")
		g.a.aload(ref)
		g.a.checkcast(obj.class)
		g.a.lload(num)
		g.a.aload(rhsRef)
		g.a.checkcast("java/lang/String")
	default:
		return g.fail(at, "assignment %s is outside this prototype", op)
	}
	g.a.invoke(0xb6, obj.class, "set", "(J"+obj.elem.descriptor()+")V", true)
	if wantValue {
		switch obj.elem.kind {
		case kindLong:
			g.a.lload(extra)
		case kindFloat, kindDouble:
			_, value := g.floatTemps(*obj.elem)
			g.a.floatLoad(value, obj.elem.vinfo())
		case kindString:
			g.a.aload(rhsRef)
			g.a.checkcast("java/lang/String")
		}
	}
	return nil
}

func (g *gen) emitFieldCompound(mem *ast.MemberAccessExpression, rhs ast.Expression, op string, at ast.Node, wantValue bool) error {
	obj, err := g.emitExpr(mem.Object)
	if err != nil {
		return err
	}
	if obj.kind != kindStruct {
		return g.fail(mem, "field access requires a struct")
	}
	layout := g.layoutByClass(obj.class)
	if layout == nil {
		return g.fail(mem, "unknown struct value")
	}
	field, err := g.memberValueField(obj, layout, mem.Member)
	if err != nil {
		return err
	}
	if field.typ.floating() {
		ref, _, _, _ := g.holdSlots()
		g.a.astore(ref, "java/lang/Object")
		g.a.aload(ref)
		g.a.checkcast(obj.class)
		g.getStructField(obj.class, field.name, field.typ)
		if err := g.emitFloatCompoundValue(field.typ, rhs, op); err != nil {
			return err
		}
		_, value := g.floatTemps(field.typ)
		g.a.floatStore(value, field.typ.vinfo())
		g.a.aload(ref)
		g.a.checkcast(obj.class)
		g.a.floatLoad(value, field.typ.vinfo())
		g.putStructField(obj.class, field.name, field.typ)
		if wantValue {
			g.a.floatLoad(value, field.typ.vinfo())
		}
		return nil
	}
	if field.typ.kind != kindLong {
		return g.fail(at, "assignment %s is outside this prototype", op)
	}
	ref, num, rhsNum, _ := g.holdSlots()
	g.a.astore(ref, "java/lang/Object")
	g.a.aload(ref)
	g.a.checkcast(obj.class)
	g.getStructField(layout.className, field.name, field.typ)
	g.a.lstore(num)
	got, err := g.emitExpected(rhs, field.typ)
	if err != nil {
		return err
	}
	if got.kind != kindLong {
		return g.fail(rhs, "%s expects an i64", op)
	}
	g.a.lstore(rhsNum)
	g.a.lload(num)
	g.a.lload(rhsNum)
	if err := g.emitCompoundOp(op, field.typ, rhs); err != nil {
		return err
	}
	g.a.lstore(rhsNum)
	g.a.aload(ref)
	g.a.checkcast(obj.class)
	g.a.lload(rhsNum)
	g.putStructField(layout.className, field.name, field.typ)
	if wantValue {
		g.a.lload(rhsNum)
	}
	return nil
}

func (g *gen) emitCompoundOp(op string, typ valType, at ast.Node) error {
	if typ.kind == kindString && op == "+" {
		g.a.invoke(0xb6, "java/lang/String", "concat", "(Ljava/lang/String;)Ljava/lang/String;", true)
		return nil
	}
	if typ.kind == kindLong {
		if rhs, ok := at.(ast.Expression); ok {
			if untypedInteger(rhs) {
				value := integerLiteralValue(rhs)
				if value != nil && !integerFits(value, typ) {
					return g.fail(at, "literal %s does not fit in %s", value, typ.integerName())
				}
			} else {
				got, err := g.inferType(rhs)
				if err != nil {
					return err
				}
				if got.kind != kindLong || !numericPromotion(typ, got, op).same(typ) {
					return g.fail(at, "compound assignment requires an explicit narrowing conversion")
				}
			}
		}
		if op == "/" {
			return g.fail(at, "integer division with / produces f64; use an explicit conversion")
		}
		_, err := g.emitLoadedInteger(op, typ, at)
		return err
	}
	return g.fail(at, "assignment %s is not lowered for this type", op)
}
