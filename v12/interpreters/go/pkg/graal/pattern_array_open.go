package graal

import "able/interpreter-go/pkg/ast"

// openArrayPattern is an array pattern whose subject shows only when the code
// runs whether it is an array, and of what: an interface value, or one from
// code loaded at run time. The elements and the rest bind as open values.
type openArrayPattern struct {
	subject  binding
	elements []binding
}

// arrayViewsRead says that an array pattern of the program looks into interface
// values; their views then give the array as an open value (emitArrayOfView).
var arrayViewsRead bool

// scanOpenArrayPattern plans p when no alternative of expect is an array. An
// alternative that is no open value never matches: dynamic code and instances
// of generic code may have such a clause (spec 5.3, 6.10).
func (g *gen) scanOpenArrayPattern(p *ast.ArrayPattern, expect valType) (bool, error) {
	if g.openArrayPatterns[p] != nil {
		return true, nil
	}
	for _, alternative := range patternAlternatives(expect) {
		if alternative.kind == kindArray {
			return false, nil
		}
		arrayViewsRead = arrayViewsRead || alternative.kind == kindInterface && !alternative.same(errorType())
	}
	plan := &openArrayPattern{subject: g.allocSlot(fieldValueType())}
	if g.openArrayPatterns == nil {
		g.openArrayPatterns = map[*ast.ArrayPattern]*openArrayPattern{}
	}
	g.openArrayPatterns[p] = plan
	for _, element := range p.Elements {
		plan.elements = append(plan.elements, g.allocSlot(dynamicValueType()))
		if err := g.scanPattern(element, dynamicValueType()); err != nil {
			return true, err
		}
	}
	return true, g.scanArrayRest(p, dynamicValueType())
}

func (g *gen) emitOpenArrayPattern(p *ast.ArrayPattern, plan *openArrayPattern, expect valType, miss string, load func()) error {
	if expect.kind == kindUnion {
		base := append([]vinfo(nil), g.a.stack...)
		done := g.fresh("open_array_matched")
		for tag, variant := range unionValueLayout(expect).variants {
			if !openAlternative(variant) {
				continue
			}
			next := g.fresh("open_array_variant")
			load()
			g.a.getfield(expect.class, "tag", "I")
			g.a.iconst(tag)
			g.a.ifIcmp(0xa0, next)
			if err := g.emitOpenArrayPattern(p, plan, variant, miss, func() { load(); g.loadUnionPayload(expect, tag) }); err != nil {
				return err
			}
			g.a.setStack(base)
			g.a.label(g.fresh("open_array_checked"))
			g.a.gotoLabel(done)
			g.a.setStack(base)
			g.a.label(next)
		}
		g.a.gotoLabel(miss)
		g.a.setStack(base)
		g.a.label(done)
		return nil
	}
	if !openAlternative(expect) {
		g.skipArm(miss)
		return nil
	}
	value := fieldValueType().descriptor()
	load()
	switch {
	case expect.same(errorType()):
		g.a.invokeInterface(errorClass, errorPayloadMethod, "()"+value)
	case expect.kind == kindInterface:
		g.a.invoke(0xb8, fieldValueClass, "ofView", "(Ljava/lang/Object;)"+value, false)
	}
	g.store(plan.subject.slot, plan.subject.typ)
	g.load(plan.subject.slot, plan.subject.typ)
	g.a.iconst(len(p.Elements))
	g.a.iconst(boolInt(p.RestPattern != nil))
	g.a.invoke(0xb8, fieldValueClass, "matchesArray", "("+value+"IZ)Z", false)
	g.a.ifBranch(0x99, miss)
	for i, pattern := range p.Elements {
		element := plan.elements[i]
		g.load(plan.subject.slot, plan.subject.typ)
		g.a.lconst(int64(i))
		g.a.invoke(0xb6, fieldValueClass, "arrayElement", "(J)"+value, true)
		g.store(element.slot, element.typ)
		if err := g.emitPatternOn(pattern, element.typ, miss, func() { g.load(element.slot, element.typ) }); err != nil {
			return err
		}
	}
	id, named := p.RestPattern.(*ast.Identifier)
	if !named || id.Name == "_" {
		return nil
	}
	rest, ok := g.patBind[id]
	if !ok {
		return g.fail(p, "missing rest binding")
	}
	g.load(plan.subject.slot, plan.subject.typ)
	g.a.iconst(len(p.Elements))
	g.a.invoke(0xb6, fieldValueClass, "arrayTail", "(I)"+value, true)
	return g.storePatternBinding(dynamicValueType(), rest, p)
}

// readsArrayViews reports whether the views of arrays need emitArrayOfView.
// Code loaded at run time may have such a pattern too.
func readsArrayViews() bool {
	return arrayViewsRead || dynamicCode || activeDeadCode != nil && activeDeadCode.late != nil
}

// emitArrayOfView gives the array that an interface value views as an open
// value (FieldValue.ofView).
func emitArrayOfView(pool *constPool, name string, value valType) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: name})
	a.aload(0)
	a.getfield(name, "value", value.descriptor())
	if err := nominalCodecContext(&structLayout{name: name, className: name}, a, 1).emitFieldValue(value); err != nil {
		return methodInfo{}, err
	}
	a.areturn()
	return a.finish(0x0001, "call", "()Ljava/lang/Object;")
}
