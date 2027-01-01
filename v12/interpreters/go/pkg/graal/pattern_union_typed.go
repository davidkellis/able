package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitUnionTypedPattern(pattern *ast.TypedPattern, subject, annotation valType, miss string, load func()) error {
	layout := unionValueLayout(subject)
	base := append([]vinfo(nil), g.a.stack...)
	done := g.fresh("typed_pattern_match")
	for tag, variant := range layout.variants {
		group, grouped := g.servingGroup(layout, variant, annotation)
		if pattern.Tests && variant.numeric() && !numberAmong(variant, annotation) {
			continue
		}
		if !grouped && !variant.same(annotation) && !numericPatternWidening(variant, annotation) &&
			variant.kind != kindInterface && variant.kind != kindOption && variant.kind != kindResult && variant.kind != kindFieldValue &&
			!((annotation.kind == kindOption || annotation.kind == kindResult || annotation.kind == kindUnion) && g.assignable(variant, annotation)) &&
			!(annotation.kind == kindInterface && g.assignable(variant, annotation)) {
			continue
		}
		next := g.fresh("typed_pattern_variant")
		load()
		g.a.getfield(subject.class, "tag", "I")
		g.a.iconst(tag)
		g.a.ifIcmp(0xa0, next)
		value, failed := variant, error(nil)
		if grouped {
			value = group
		}
		if err := g.emitPatternOn(pattern, value, miss, func() {
			load()
			g.loadUnionPayload(subject, tag)
			if err := g.coerce(variant, value, pattern); err != nil && failed == nil {
				failed = err
			}
		}); err != nil {
			return err
		}
		if failed != nil {
			return failed
		}
		// A statically incompatible nested guard may already jump to miss.
		// Its unreachable continuation still needs a verifier frame.
		g.a.setStack(base)
		g.a.label(g.fresh("typed_pattern_checked"))
		g.a.gotoLabel(done)
		g.a.setStack(base)
		g.a.label(next)
	}
	g.a.gotoLabel(miss)
	g.a.setStack(base)
	g.a.label(done)
	return nil
}
