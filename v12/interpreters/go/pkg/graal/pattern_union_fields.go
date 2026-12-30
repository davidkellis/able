package graal

import "able/interpreter-go/pkg/ast"

// A declaration's struct pattern may match several members of its subject's
// union: every instance of a generic struct it names, or, without a name, every
// struct with its fields (spec 5.2.3). Each field then has the join of the
// members' field types. unionFieldPlan holds one slot per pattern field, which
// the matching member fills before the field patterns run.
type unionFieldPlan struct {
	variants []structPatternVariant
	total    bool // every alternative of the subject is a variant
	slots    map[string]binding
	fields   []structBind
}

// planUnionFields returns nil unless pattern matches several members of subject.
func (g *gen) planUnionFields(pattern *ast.StructPattern, subject valType) (*unionFieldPlan, error) {
	switch subject.kind {
	case kindUnion, kindOption, kindResult:
	default:
		return nil, nil
	}
	plan := &unionFieldPlan{total: true}
	for _, alternative := range patternAlternatives(subject) {
		if alternative.kind != kindStruct || !g.structPatternFits(pattern, alternative) {
			plan.total = false
			continue
		}
		layout, err := g.valueStructLayout(alternative, g.layoutByClass(alternative.class))
		if err != nil {
			return nil, err
		}
		variant := structPatternVariant{subject: binding{typ: alternative}}
		for i, field := range pattern.Fields {
			resolved, ok := assignmentPatternField(layout, field, i, layout.positional)
			if !ok {
				return nil, nil // reported for the member it narrows to
			}
			variant.fields = append(variant.fields, resolved)
		}
		plan.variants = append(plan.variants, variant)
	}
	if len(plan.variants) < 2 {
		return nil, nil
	}
	plan.slots = map[string]binding{}
	for i, field := range pattern.Fields {
		local, ok := structFieldLocal(field)
		if !ok {
			return nil, g.fail(pattern, "struct pattern field is missing a name or pattern")
		}
		types := make([]valType, len(plan.variants))
		for j, variant := range plan.variants {
			types[j] = variant.fields[i].typ
		}
		joined, err := g.joinFlowTypes(types)
		if err != nil {
			return nil, err
		}
		decl := structField{name: plan.variants[0].fields[i].name, typ: joined}
		plan.slots[decl.name] = binding{typ: joined}
		for _, target := range []ast.Pattern{g.fieldWhole(field), local} {
			if target == nil {
				continue
			}
			bind, err := g.structAssignField(target, decl)
			if err != nil {
				return nil, err
			}
			plan.fields = append(plan.fields, bind)
		}
	}
	return plan, nil
}

func (g *gen) unionFieldFacts(plan *unionFieldPlan) (impossible, refutable bool, err error) {
	refutable = !plan.total
	for _, field := range plan.fields {
		if field.fail {
			return true, true, nil
		}
		refutable = refutable || field.check || field.lit != nil
		if field.nested != nil {
			bad, maybe, err := g.assignmentPatternFacts(field.nested, field.typ)
			if bad || err != nil {
				return bad, true, err
			}
			refutable = refutable || maybe
		}
	}
	return false, refutable, nil
}

func (g *gen) declareUnionFields(pattern *ast.StructPattern, plan *unionFieldPlan, seen map[string]bool) (int, error) {
	if g.unionFields == nil {
		g.unionFields = map[*ast.StructPattern]*unionFieldPlan{}
	}
	g.unionFields[pattern] = plan
	for i := range plan.variants {
		plan.variants[i].subject = g.allocSlot(plan.variants[i].subject.typ)
	}
	for _, field := range plan.variants[0].fields {
		plan.slots[field.name] = g.allocSlot(plan.slots[field.name].typ)
	}
	return g.declareFields(plan.fields, seen)
}

func (g *gen) unionFieldLoader(plan *unionFieldPlan) func(structBind) {
	return func(field structBind) {
		slot := plan.slots[field.jvm]
		g.load(slot.slot, slot.typ)
	}
}

// stageUnionFields fills the field slots from the member src holds, else jumps
// to miss, then tests the field patterns.
func (g *gen) stageUnionFields(pattern *ast.StructPattern, plan *unionFieldPlan, src binding, miss string) error {
	base := append([]vinfo(nil), g.a.stack...)
	done := g.fresh("fields_loaded")
	for _, variant := range plan.variants {
		next := g.fresh("fields_member")
		if err := g.stageMember(src, variant.subject, next); err != nil {
			return err
		}
		for i, field := range variant.fields {
			g.load(variant.subject.slot, variant.subject.typ)
			g.getStructField(variant.subject.typ.class, field.name, field.typ)
			slot := plan.slots[plan.variants[0].fields[i].name]
			if err := g.coerce(field.typ, slot.typ, pattern); err != nil {
				return err
			}
			g.store(slot.slot, slot.typ)
		}
		g.a.gotoLabel(done)
		g.a.setStack(base)
		g.a.label(next)
	}
	g.a.gotoLabel(miss)
	g.a.setStack(base)
	g.a.label(done)
	return g.stageFields(plan.fields, g.unionFieldLoader(plan), miss)
}

func (g *gen) commitUnionFields(plan *unionFieldPlan) error {
	return g.commitFields(plan.fields, g.unionFieldLoader(plan))
}
