package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) scanArrayAssign(expr *ast.AssignmentExpression, pattern *ast.ArrayPattern) error {
	switch expr.Operator {
	case ast.AssignmentDeclare, ast.AssignmentAssign:
	default:
		return g.fail(expr, "assignment %s is outside this prototype", expr.Operator)
	}
	if pattern == nil {
		return g.fail(expr, "array pattern is missing")
	}
	defer g.emptyArrayTarget(expr, pattern)()
	if err := g.scanExpr(expr.Right); err != nil {
		return err
	}
	typ, err := g.inferType(expr.Right)
	if err != nil {
		return err
	}
	return g.scanDestructure(expr, pattern, typ)
}

// emptyArrayTarget supplies the element type `[] := []` leaves open: the
// pattern binds nothing, so any type does (spec 5.2.5).
func (g *gen) emptyArrayTarget(expr *ast.AssignmentExpression, target ast.Pattern) func() {
	pattern, ok := target.(*ast.ArrayPattern)
	literal, empty := expr.Right.(*ast.ArrayLiteral)
	if !ok || !empty || len(literal.Elements) != 0 || len(pattern.Elements) != 0 {
		return func() {}
	}
	if id, named := pattern.RestPattern.(*ast.Identifier); named && id.Name != "_" {
		return func() {}
	}
	previous, hinted := g.hint, g.hinted
	g.hint, g.hinted = arrayType(integerType(32, false)), true
	return func() { g.hint, g.hinted = previous, hinted }
}

func (g *gen) stageArray(pattern *ast.ArrayPattern, src binding, miss string) error {
	if pattern == nil || src.typ.kind != kindArray || src.typ.elem == nil {
		return g.fail(pattern, "array pattern requires an array")
	}
	g.testArrayLength(pattern, src, miss)
	return g.stageArrayElements(pattern, src, miss)
}

// testArrayLength jumps to miss unless the array in src has as many elements
// as the pattern asks for.
func (g *gen) testArrayLength(pattern *ast.ArrayPattern, src binding, miss string) {
	g.load(src.slot, src.typ)
	g.a.invoke(0xb6, src.typ.class, "size", "()J", true)
	g.a.lconst(int64(len(pattern.Elements)))
	g.a.lcmp()
	fail := byte(0x9a)
	if pattern.RestPattern != nil {
		fail = 0x9b
	}
	g.a.ifBranch(fail, miss)
}

func (g *gen) stageArrayElements(pattern *ast.ArrayPattern, src binding, miss string) error {
	for i, element := range pattern.Elements {
		view, err := g.acceptTyped(element, *src.typ.elem)
		if err != nil {
			return err
		}
		if view.kind == typedFail {
			g.patternDoomed = true
			g.a.gotoLabel(miss)
			return nil
		}
		if view.kind == typedConvert {
			slot, ok := g.nestedSlots[element]
			if !ok {
				return g.fail(element, "missing pattern subject")
			}
			g.load(src.slot, src.typ)
			g.a.lconst(int64(i))
			g.a.invoke(0xb6, src.typ.class, "get", "(J)"+src.typ.elem.descriptor(), true)
			g.store(slot.slot, slot.typ)
			if err := g.stagePattern(element, slot, miss); err != nil {
				return err
			}
			continue
		}
		if view.kind == typedNarrow {
			g.load(src.slot, src.typ)
			g.a.lconst(int64(i))
			g.a.invoke(0xb6, src.typ.class, "get", "(J)"+src.typ.elem.descriptor(), true)
			if err := g.emitNarrowTest(*src.typ.elem, view.typ, miss); err != nil {
				return err
			}
		}
		element = view.inner
		if g.patternDoomed {
			return nil
		}
		if lit, ok := element.(*ast.LiteralPattern); ok {
			if err := g.stageArrayLiteral(lit, src, i, miss); err != nil {
				return err
			}
			if g.patternDoomed {
				return nil
			}
			continue
		}
		if !compositePattern(element) {
			continue
		}
		slot, ok := g.nestedSlots[element]
		if !ok {
			return g.fail(element, "missing pattern subject")
		}
		g.load(src.slot, src.typ)
		g.a.lconst(int64(i))
		g.a.invoke(0xb6, src.typ.class, "get", "(J)"+src.typ.elem.descriptor(), true)
		if view.kind == typedNarrow {
			if err := g.emitNarrowValue(*src.typ.elem, view.typ); err != nil {
				return err
			}
		}
		g.store(slot.slot, slot.typ)
		if err := g.stagePattern(element, slot, miss); err != nil {
			return err
		}
		if g.patternDoomed {
			return nil
		}
	}
	return nil
}

func (g *gen) commitArray(pattern *ast.ArrayPattern, src binding) error {
	if err := g.commitArrayElements(pattern, src); err != nil {
		return err
	}
	return g.bindArrayRest(pattern, src)
}

func (g *gen) commitArrayElements(pattern *ast.ArrayPattern, src binding) error {
	for i, element := range pattern.Elements {
		if inner, _, ok := g.compositeElement(element, *src.typ.elem); ok {
			slot, ok := g.nestedSlots[inner]
			if !ok {
				return g.fail(element, "missing pattern subject")
			}
			if err := g.commitPattern(inner, slot); err != nil {
				return err
			}
			continue
		}
		if err := g.bindArrayElement(element, src, i); err != nil {
			return err
		}
	}
	return nil
}

func (g *gen) bindArrayElement(element ast.Pattern, subject binding, index int) error {
	view, err := g.acceptTyped(element, *subject.typ.elem)
	if err != nil {
		return err
	}
	if view.kind == typedFail {
		return nil
	}
	if view.kind == typedNarrow {
		return g.bindNarrowedElement(view, subject, index)
	}
	element = view.inner
	switch p := element.(type) {
	case *ast.WildcardPattern, *ast.LiteralPattern:
		return nil
	case *ast.Identifier:
		if p.Name == "_" {
			return nil
		}
		b, ok := g.lookupBinding(p.Name)
		if !ok {
			return g.fail(p, "unknown name %s", p.Name)
		}
		g.load(subject.slot, subject.typ)
		g.a.lconst(int64(index))
		g.a.invoke(0xb6, subject.typ.class, "get", "(J)"+subject.typ.elem.descriptor(), true)
		return g.storePatternBinding(*subject.typ.elem, b, p)
	default:
		return g.fail(element, "this pattern is not lowered yet")
	}
}

func (g *gen) bindNarrowedElement(view typedDecision, subject binding, index int) error {
	switch p := view.inner.(type) {
	case *ast.WildcardPattern:
		return nil
	case *ast.Identifier:
		if p == nil || p.Name == "_" {
			return nil
		}
		b, ok := g.lookupBinding(p.Name)
		if !ok {
			return g.fail(p, "unknown name %s", p.Name)
		}
		g.load(subject.slot, subject.typ)
		g.a.lconst(int64(index))
		g.a.invoke(0xb6, subject.typ.class, "get", "(J)"+subject.typ.elem.descriptor(), true)
		if err := g.emitNarrowValue(*subject.typ.elem, view.typ); err != nil {
			return err
		}
		return g.storePatternBinding(view.typ, b, p)
	default:
		return g.fail(view.inner, "this pattern is not lowered yet")
	}
}

// stageLiteral tests a value of a pattern declaration. No value of a type
// argument need have the literal's type: that is a miss (spec 5.2.8).
func (g *gen) stageLiteral(lit *ast.LiteralPattern, typ valType, miss string, load func()) error {
	if !literalMayMatch(lit.Literal, typ) {
		g.patternDoomed = true
		g.a.gotoLabel(miss)
		return nil
	}
	return g.emitPatternOn(lit, typ, miss, load)
}

func (g *gen) stageArrayLiteral(lit *ast.LiteralPattern, subject binding, index int, miss string) error {
	if lit == nil || subject.typ.elem == nil {
		return g.fail(lit, "array pattern element is missing")
	}
	return g.stageLiteral(lit, *subject.typ.elem, miss, func() {
		g.load(subject.slot, subject.typ)
		g.a.lconst(int64(index))
		g.a.invoke(0xb6, subject.typ.class, "get", "(J)"+subject.typ.elem.descriptor(), true)
	})
}

func (g *gen) bindArrayRest(pattern *ast.ArrayPattern, subject binding) error {
	if pattern.RestPattern == nil {
		return nil
	}
	switch rest := pattern.RestPattern.(type) {
	case *ast.WildcardPattern:
		return nil
	case *ast.Identifier:
		if rest.Name == "_" {
			return nil
		}
		b, ok := g.lookupBinding(rest.Name)
		if !ok || subject.typ.elem == nil {
			return g.fail(pattern, "missing rest binding")
		}
		return g.copyArrayTail(subject, b, len(pattern.Elements), rest)
	default:
		return g.fail(pattern, "unsupported rest pattern type")
	}
}

func (g *gen) copyArrayTail(src, rest binding, prefix int, at ast.Node) error {
	layout := layoutArray(src.typ.class, *src.typ.elem)
	g.load(src.slot, src.typ)
	g.a.invoke(0xb6, src.typ.class, "size", "()J", true)
	g.a.l2i()
	g.a.iconst(prefix)
	g.a.isub()
	g.a.istore(g.scratchInt)
	g.load(src.slot, src.typ)
	g.emitOpenArraySnapshot(src.typ.class)
	g.a.getfield(src.typ.class, "data", layout.dataDesc)
	g.a.iconst(prefix)
	g.a.newObject(src.typ.class)
	g.a.dup()
	g.a.iload(g.scratchInt)
	g.a.invoke(0xb7, src.typ.class, "<init>", "(I)V", true)
	// Retain the new array under arraycopy's arguments, then publish its value
	// through the normal binding conversion after the tail has been populated.
	g.a.dupX2Cat1()
	g.a.getfield(src.typ.class, "data", layout.dataDesc)
	g.a.iconst(0)
	g.a.iload(g.scratchInt)
	g.a.invoke(0xb8, "java/lang/System", "arraycopy", "(Ljava/lang/Object;ILjava/lang/Object;II)V", false)
	return g.storePatternBinding(src.typ, rest, at)
}

// compositeElement reports an element pattern that destructures further,
// looking through a type annotation (`[P { x, y }: P]`), with the type the
// element has once the annotation applies. A converting annotation is itself
// staged from the element's slot.
func (g *gen) compositeElement(element ast.Pattern, elem valType) (ast.Pattern, valType, bool) {
	view, err := g.acceptTyped(element, elem)
	if err == nil && view.kind == typedConvert {
		return element, elem, true
	}
	if err != nil || view.kind == typedFail || !compositePattern(view.inner) {
		return nil, valType{}, false
	}
	return view.inner, view.typ, true
}
