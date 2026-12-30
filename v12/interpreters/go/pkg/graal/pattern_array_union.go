package graal

import "able/interpreter-go/pkg/ast"

// arrayUnionPattern is an array pattern whose subject may hold arrays of
// several element types (`Array i32 | Array String`): each array kind has a
// slot of its own, and the elements bind as the union of the element types.
type arrayUnionPattern struct {
	arrays  []binding
	element valType
}

// scanArrayUnionPattern plans p when expect has several array members.
func (g *gen) scanArrayUnionPattern(p *ast.ArrayPattern, expect valType) (bool, error) {
	var arrays, elements []valType
	for _, alternative := range patternAlternatives(expect) {
		if alternative.kind != kindArray || alternative.elem == nil {
			continue
		}
		known := false
		for _, other := range arrays {
			known = known || other.same(alternative)
		}
		if !known {
			arrays, elements = append(arrays, alternative), append(elements, *alternative.elem)
		}
	}
	if len(arrays) < 2 {
		return false, nil
	}
	element, err := g.joinFlowTypes(elements)
	if err != nil {
		return false, err
	}
	whole, err := g.joinFlowTypes(arrays)
	if err != nil {
		return false, err
	}
	plan := &arrayUnionPattern{element: element}
	for _, array := range arrays {
		plan.arrays = append(plan.arrays, g.allocSlot(g.trackArray(array)))
	}
	if g.arrayUnionPatterns == nil {
		g.arrayUnionPatterns = map[*ast.ArrayPattern]*arrayUnionPattern{}
	}
	g.arrayUnionPatterns[p] = plan
	for _, pattern := range p.Elements {
		if err := g.scanPattern(pattern, element); err != nil {
			return false, err
		}
	}
	return true, g.scanArrayRest(p, whole)
}

func (g *gen) emitArrayUnionPattern(p *ast.ArrayPattern, plan *arrayUnionPattern, subject valType, miss string, load func()) error {
	base := append([]vinfo(nil), g.a.stack...)
	done := g.fresh("array_pattern_match")
	for tag, variant := range unionValueLayout(subject).variants {
		for _, array := range plan.arrays {
			if !array.typ.same(variant) {
				continue
			}
			next := g.fresh("array_pattern_variant")
			load()
			g.a.getfield(subject.class, "tag", "I")
			g.a.iconst(tag)
			g.a.ifIcmp(0xa0, next)
			load()
			g.loadUnionPayload(subject, tag)
			g.store(array.slot, array.typ)
			if err := g.emitArrayPatternParts(p, array, plan.element, miss); err != nil {
				return err
			}
			// An element that cannot match may have jumped to miss already.
			g.a.setStack(base)
			g.a.label(g.fresh("array_pattern_checked"))
			g.a.gotoLabel(done)
			g.a.setStack(base)
			g.a.label(next)
		}
	}
	g.a.gotoLabel(miss)
	g.a.setStack(base)
	g.a.label(done)
	return nil
}

// emitArrayPatternParts tests the length of the array in src and matches its
// elements, read as type element.
func (g *gen) emitArrayPatternParts(p *ast.ArrayPattern, src binding, element valType, miss string) error {
	g.load(src.slot, src.typ)
	g.a.invoke(0xb6, src.typ.class, "size", "()J", true)
	g.a.lconst(int64(len(p.Elements)))
	g.a.lcmp()
	fail := byte(0x9a)
	if p.RestPattern != nil {
		fail = 0x9b
	}
	g.a.ifBranch(fail, miss)
	for i, pattern := range p.Elements {
		var failure error
		err := g.emitPatternOn(pattern, element, miss, func() {
			g.load(src.slot, src.typ)
			g.a.lconst(int64(i))
			g.a.invoke(0xb6, src.typ.class, "get", "(J)"+src.typ.elem.descriptor(), true)
			if !element.same(*src.typ.elem) && failure == nil {
				failure = g.coerce(*src.typ.elem, element, pattern)
			}
		})
		if err == nil {
			err = failure
		}
		if err != nil {
			return err
		}
	}
	return g.emitArrayRest(p, src)
}
