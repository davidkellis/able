package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitUnionLiteralPattern(pattern *ast.LiteralPattern, subject valType, miss string, load func()) error {
	union := unionValueLayout(subject)
	if union == nil {
		return g.fail(pattern, "union pattern has no layout")
	}
	base := append([]vinfo(nil), g.a.stack...)
	done := g.fresh("literal_match")
	for tag, variant := range union.variants {
		if !literalMatches(pattern.Literal, variant) {
			continue
		}
		next := g.fresh("literal_variant")
		load()
		g.a.getfield(subject.class, "tag", "I")
		g.a.iconst(tag)
		g.a.ifIcmp(0xa0, next)
		if err := g.emitPatternOn(pattern, variant, miss, func() {
			load()
			g.loadUnionPayload(subject, tag)
		}); err != nil {
			return err
		}
		g.a.gotoLabel(done)
		g.a.setStack(base)
		g.a.label(next)
	}
	g.a.gotoLabel(miss)
	g.a.setStack(base)
	g.a.label(done)
	return nil
}
