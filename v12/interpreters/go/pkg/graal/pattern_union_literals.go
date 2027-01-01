package graal

import "able/interpreter-go/pkg/ast"

// literalMayMatch is literalMatches where the value held by an interface
// component is known only when the pattern runs (spec 5.2.8).
func literalMayMatch(lit ast.Literal, expect valType) bool {
	if expect.kind == kindInterface || literalMatches(lit, expect) {
		return true
	}
	for _, alternative := range patternAlternatives(expect) {
		if alternative.kind == kindInterface {
			return true
		}
	}
	return false
}

// emitInterfaceLiteralPattern compares a literal with the primitive value an
// interface view holds.
func (g *gen) emitInterfaceLiteralPattern(pattern *ast.LiteralPattern, subject valType, miss string, load func()) error {
	isError := subject.class == errorClass
	if isError && !g.errorsView() {
		g.skipArm(miss)
		return nil
	}
	base := append([]vinfo(nil), g.a.stack...)
	done := g.fresh("literal_match")
	for _, typ := range fieldPatternPrimitives() {
		if !literalMatches(pattern.Literal, typ) {
			continue
		}
		next := g.fresh("literal_type")
		load()
		if isError {
			g.testErrorHolds(typ)
		} else {
			g.a.invokeInterface(interfaceViewClass, "$typeIdentity", "()Ljava/lang/String;")
			g.a.ldcString(typeIdentity(typ))
			g.a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
		}
		g.a.ifBranch(0x99, next)
		if _, isNil := pattern.Literal.(*ast.NilLiteral); !isNil {
			if err := g.emitPatternOn(pattern, typ, miss, func() {
				load()
				if isError {
					g.takeFromError(typ)
					return
				}
				g.a.invokeInterface(interfaceViewClass, "$payload", "()Ljava/lang/Object;")
				g.unbox(typ)
			}); err != nil {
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
	return nil
}

func (g *gen) emitUnionLiteralPattern(pattern *ast.LiteralPattern, subject valType, miss string, load func()) error {
	union := unionValueLayout(subject)
	if union == nil {
		return g.fail(pattern, "union pattern has no layout")
	}
	base := append([]vinfo(nil), g.a.stack...)
	done := g.fresh("literal_match")
	for tag, variant := range union.variants {
		if !literalMayMatch(pattern.Literal, variant) {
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
