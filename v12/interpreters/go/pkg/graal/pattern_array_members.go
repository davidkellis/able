package graal

import "able/interpreter-go/pkg/ast"

// arrayMemberPlan is an array pattern of a declaration or assignment whose
// subject's union has several array members (`Array i32 | Array String`). The
// member the subject holds fills lead, an array of the matched elements as the
// join of the element types, which the element patterns then read; the rest
// keeps its member's type.
type arrayMemberPlan struct {
	members []binding
	lead    binding
	rest    binding
}

// planArrayMembers returns nil unless subject has several array members.
func (g *gen) planArrayMembers(pattern *ast.ArrayPattern, subject valType) (*arrayMemberPlan, error) {
	switch subject.kind {
	case kindUnion, kindOption, kindResult:
	default:
		return nil, nil
	}
	plan := &arrayMemberPlan{}
	var arrays, elements []valType
	for _, alternative := range patternAlternatives(subject) {
		if alternative.kind == kindArray && alternative.elem != nil {
			arrays, elements = append(arrays, alternative), append(elements, *alternative.elem)
			plan.members = append(plan.members, binding{typ: alternative})
		}
	}
	if len(arrays) < 2 {
		return nil, nil
	}
	element, err := g.joinFlowTypes(elements)
	if err != nil {
		return nil, err
	}
	whole, err := g.joinFlowTypes(arrays)
	if err != nil {
		return nil, err
	}
	plan.lead, plan.rest = binding{typ: g.trackArray(arrayType(element))}, binding{typ: whole}
	return plan, nil
}

func (g *gen) arrayMemberFacts(pattern *ast.ArrayPattern, plan *arrayMemberPlan) (impossible, refutable bool, err error) {
	for _, child := range pattern.Elements {
		bad, _, err := g.assignmentPatternFacts(child, *plan.lead.typ.elem)
		if bad || err != nil {
			return bad, true, err
		}
	}
	return false, true, nil
}

func (g *gen) declareArrayMembers(pattern *ast.ArrayPattern, plan *arrayMemberPlan, seen map[string]bool) (int, error) {
	if g.arrayMembers == nil {
		g.arrayMembers = map[*ast.ArrayPattern]*arrayMemberPlan{}
	}
	g.arrayMembers[pattern] = plan
	for i := range plan.members {
		plan.members[i] = g.allocSlot(g.trackArray(plan.members[i].typ))
	}
	plan.lead = g.allocSlot(plan.lead.typ)
	if namedRest(pattern) != nil {
		plan.rest = g.allocSlot(plan.rest.typ)
	}
	return g.declareArrayParts(pattern, plan.lead.typ, plan.rest.typ, seen)
}

// namedRest is the identifier that binds the pattern's rest, if any.
func namedRest(pattern *ast.ArrayPattern) *ast.Identifier {
	rest, ok := pattern.RestPattern.(*ast.Identifier)
	if !ok || rest == nil || rest.Name == "_" {
		return nil
	}
	return rest
}

// stageArrayMembers fills the plan's slots from the member src holds, else
// jumps to miss, then tests the element patterns.
func (g *gen) stageArrayMembers(pattern *ast.ArrayPattern, plan *arrayMemberPlan, src binding, miss string) error {
	base := append([]vinfo(nil), g.a.stack...)
	done := g.fresh("elements_loaded")
	lead, element := plan.lead.typ, *plan.lead.typ.elem
	for _, member := range plan.members {
		next := g.fresh("elements_member")
		if err := g.stageMember(src, member, next); err != nil {
			return err
		}
		g.testArrayLength(pattern, member, miss)
		g.a.newObject(lead.class)
		g.a.dup()
		g.a.iconst(len(pattern.Elements))
		g.a.invoke(0xb7, lead.class, "<init>", "(I)V", true)
		for i := range pattern.Elements {
			g.a.dup()
			g.a.lconst(int64(i))
			g.load(member.slot, member.typ)
			g.a.lconst(int64(i))
			g.a.invoke(0xb6, member.typ.class, "get", "(J)"+member.typ.elem.descriptor(), true)
			if err := g.coerce(*member.typ.elem, element, pattern); err != nil {
				return err
			}
			g.a.invoke(0xb6, lead.class, "set", "(J"+element.descriptor()+")V", true)
		}
		g.store(plan.lead.slot, lead)
		if namedRest(pattern) != nil {
			if err := g.copyArrayTail(member, plan.rest, len(pattern.Elements), pattern); err != nil {
				return err
			}
		}
		g.a.gotoLabel(done)
		g.a.setStack(base)
		g.a.label(next)
	}
	g.a.gotoLabel(miss)
	g.a.setStack(base)
	g.a.label(done)
	return g.stageArrayElements(pattern, plan.lead, miss)
}

func (g *gen) commitArrayMembers(pattern *ast.ArrayPattern, plan *arrayMemberPlan) error {
	if err := g.commitArrayElements(pattern, plan.lead); err != nil {
		return err
	}
	rest := namedRest(pattern)
	if rest == nil {
		return nil
	}
	bound, ok := g.lookupBinding(rest.Name)
	if !ok {
		return g.fail(rest, "%s", unknownName("unknown name "+rest.Name, rest.Name))
	}
	g.load(plan.rest.slot, plan.rest.typ)
	return g.storePatternBinding(plan.rest.typ, bound, rest)
}
