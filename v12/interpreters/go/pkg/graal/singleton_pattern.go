package graal

import "able/interpreter-go/pkg/ast"

// scanSingletonPattern plans `case Name` for a singleton struct. Where the
// subject may hold the value behind an interface, an open value or a nested
// alternative, it is the typed discard `case _: Name` (spec 4.5.1, 4.6.1).
func (g *gen) scanSingletonPattern(p *ast.Identifier, typ, expect valType) error {
	if directSingletonSubject(expect) {
		return nil
	}
	typed := g.singletonPatterns[p]
	if typed == nil {
		annotation, ok := resolvedTypeExpression(typ)
		if !ok {
			return g.fail(p, "singleton pattern type is not available")
		}
		typed = ast.NewTypedPattern(ast.NewWildcardPattern(), annotation)
		ast.SetSpan(typed, p.Span())
		if g.singletonPatterns == nil {
			g.singletonPatterns = map[*ast.Identifier]*ast.TypedPattern{}
		}
		g.singletonPatterns[p] = typed
	}
	return g.scanPattern(typed, expect)
}

// directSingletonSubject reports a subject whose static type or union tag
// alone identifies a singleton.
func directSingletonSubject(expect valType) bool {
	if expect.kind == kindUnion {
		layout := unionValueLayout(expect)
		if layout == nil {
			return true
		}
		for _, variant := range layout.variants {
			switch variant.kind {
			case kindInterface, kindFieldValue, kindUnion, kindOption, kindResult:
				return false
			}
		}
		return true
	}
	return expect.kind != kindInterface && expect.kind != kindFieldValue && expect.kind != kindOption && expect.kind != kindResult
}

func (g *gen) emitSingletonPattern(id *ast.Identifier, expect valType, next string, load func()) error {
	typ, ok := g.singletonByName(id.Name)
	if !ok {
		return g.fail(id, "missing pattern binding")
	}
	if !directSingletonSubject(expect) {
		if typed := g.singletonPatterns[id]; typed != nil {
			return g.emitPatternOn(typed, expect, next, load)
		}
		return g.fail(id, "singleton pattern was not planned")
	}
	if expect.kind == kindUnion {
		tag := g.variantTag(expect, typ)
		if tag < 0 {
			g.skipArm(next)
			return nil
		}
		load()
		g.a.getfield(expect.class, "tag", "I")
		g.a.iconst(tag)
		g.a.ifIcmp(0xa0, next)
		return nil
	}
	if expect.kind == kindStruct && expect.class == typ.class {
		return nil
	}
	g.skipArm(next)
	return nil
}
