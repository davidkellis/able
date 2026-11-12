package graal

import "able/interpreter-go/pkg/ast"

type structPatternVariant struct {
	subject binding
	fields  []structField
}

type structPatternPlan struct {
	variants []structPatternVariant
	patterns []ast.Pattern
	wholes   []ast.Pattern
	open     bool
	receiver binding
	semantic binding
	fields   []binding
}

// Closed unions can have several nominal alternatives with the requested
// shape. Join the field types, rather than choosing one nominal layout.
func (g *gen) scanUnionStructPattern(p *ast.StructPattern, expect valType) (bool, error) {
	if p.StructType != nil || expect.kind == kindStruct {
		return false, nil
	}
	if g.structPatterns[p] != nil {
		return true, nil
	}
	for _, typ := range patternAlternatives(expect) {
		if typ.kind == kindInterface || typ.kind == kindFieldValue {
			return true, g.scanOpenStructPattern(p)
		}
	}
	plan := &structPatternPlan{}
	for _, typ := range patternAlternatives(expect) {
		// An open interface needs a structural ABI, not a closed-world list of
		// currently known implementations. Keep that surface unsupported.
		if typ.kind == kindInterface {
			return false, nil
		}
		if typ.kind != kindStruct {
			continue
		}
		layout := g.layoutByClass(typ.class)
		if layout == nil || layout.positional && len(layout.fields) != len(p.Fields) {
			continue
		}
		layout, err := g.valueStructLayout(typ, layout)
		if err != nil {
			return true, err
		}
		fields := make([]structField, len(p.Fields))
		matches := true
		for i, field := range p.Fields {
			var found bool
			fields[i], found = assignmentPatternField(layout, field, i, layout.positional)
			matches = matches && found
		}
		if matches {
			plan.variants = append(plan.variants, structPatternVariant{subject: binding{typ: typ}, fields: fields})
		}
	}
	if len(plan.variants) < 2 {
		return false, nil
	}
	seen := map[string]bool{}
	for i, field := range p.Fields {
		if field == nil || field.Pattern == nil || !p.IsPositional && field.FieldName == nil {
			return true, g.fail(p, "struct pattern field is missing a name or pattern")
		}
		if !p.IsPositional {
			name := field.FieldName.Name
			if seen[name] {
				return true, g.fail(field, "field %s is matched twice", name)
			}
			seen[name] = true
		}
		var types []valType
		for _, variant := range plan.variants {
			types = append(types, variant.fields[i].typ)
		}
		typ, err := g.joinFlowTypes(types)
		if err != nil {
			return true, err
		}
		pattern := field.Pattern
		if field.TypeAnnotation != nil {
			pattern = ast.NewTypedPattern(pattern, field.TypeAnnotation)
		}
		plan.patterns = append(plan.patterns, pattern)
		if err := g.scanPattern(pattern, typ); err != nil {
			return true, err
		}
		var whole ast.Pattern
		if field.Binding != nil {
			whole = field.Binding
			if field.TypeAnnotation != nil {
				whole = ast.NewTypedPattern(whole, field.TypeAnnotation)
			}
			if err := g.scanPattern(whole, typ); err != nil {
				return true, err
			}
		}
		plan.wholes = append(plan.wholes, whole)
	}
	for i := range plan.variants {
		plan.variants[i].subject = g.allocSlot(plan.variants[i].subject.typ)
	}
	if g.structPatterns == nil {
		g.structPatterns = map[*ast.StructPattern]*structPatternPlan{}
	}
	g.structPatterns[p] = plan
	return true, nil
}

func (g *gen) emitUnionStructPattern(p *ast.StructPattern, plan *structPatternPlan, expect valType, miss string, load func()) error {
	if expect.kind == kindUnion {
		base := append([]vinfo(nil), g.a.stack...)
		done := g.fresh("shape_matched")
		for tag, variant := range unionValueLayout(expect).variants {
			next := g.fresh("shape_variant")
			load()
			g.a.getfield(expect.class, "tag", "I")
			g.a.iconst(tag)
			g.a.ifIcmp(0xa0, next)
			if err := g.emitPatternOn(p, variant, miss, func() { load(); g.loadUnionPayload(expect, tag) }); err != nil {
				return err
			}
			g.a.setStack(base)
			g.a.label(g.fresh("shape_checked"))
			g.a.gotoLabel(done)
			g.a.setStack(base)
			g.a.label(next)
		}
		g.a.gotoLabel(miss)
		g.a.setStack(base)
		g.a.label(done)
		return nil
	}
	if plan.open {
		return g.emitOpenStructPattern(p, plan, expect, miss, load)
	}
	for _, variant := range plan.variants {
		if !expect.same(variant.subject.typ) {
			continue
		}
		load()
		g.store(variant.subject.slot, expect)
		for i, field := range variant.fields {
			loadField := func() {
				g.load(variant.subject.slot, expect)
				g.getStructField(expect.class, field.name, field.typ)
			}
			if err := g.emitPatternOn(plan.patterns[i], field.typ, miss, loadField); err != nil {
				return err
			}
			if whole := plan.wholes[i]; whole != nil {
				if err := g.emitPatternOn(whole, field.typ, miss, loadField); err != nil {
					return err
				}
			}
		}
		return nil
	}
	g.skipArm(miss)
	return nil
}
