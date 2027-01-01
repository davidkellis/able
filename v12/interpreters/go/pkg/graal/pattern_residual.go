package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

func patternAlternatives(subject valType) []valType {
	var alternatives []valType
	var add func(valType)
	add = func(typ valType) {
		switch typ.kind {
		case kindUnion:
			if union := unionValueLayout(typ); union != nil {
				for _, variant := range union.variants {
					add(variant)
				}
				return
			}
		case kindOption, kindResult:
			if typ.elem != nil {
				failure := nilType()
				if typ.kind == kindResult {
					failure = errorType()
				}
				add(failure)
				add(*typ.elem)
				return
			}
		}
		for i, known := range alternatives {
			if known.same(typ) {
				alternatives[i] = commonTypeEvidence(known, typ)
				return
			}
		}
		alternatives = append(alternatives, typ)
	}
	add(subject)
	return alternatives
}

func (g *gen) catchallPattern(pattern ast.Pattern) bool {
	switch p := pattern.(type) {
	case *ast.Identifier:
		_, singleton := g.singletonByName(p.Name)
		return !singleton
	case *ast.WildcardPattern:
		return true
	}
	return false
}

// Exclude only whole alternatives proven covered by an unguarded pattern.
// A value literal or a field test does not cover an entire primitive/nominal
// type. Incomplete facts therefore keep the original, wider binding type.
func (g *gen) patternCovers(pattern ast.Pattern, variant valType) bool {
	if g.catchallPattern(pattern) {
		return true
	}
	switch p := pattern.(type) {
	case *ast.LiteralPattern:
		_, nilLiteral := p.Literal.(*ast.NilLiteral)
		return nilLiteral && variant.kind == kindNil
	case *ast.Identifier:
		layout, ok := g.singletonByName(p.Name)
		return ok && variant.same(layout)
	case *ast.TypedPattern:
		typ, err := g.testedType(p.TypeAnnotation)
		typ = valueType(typ)
		return err == nil && (typ.same(variant) || !p.Tests && numericPatternWidening(variant, typ)) && g.catchallPattern(p.Pattern)
	case *ast.StructPattern:
		bound, ok := g.patBind[p]
		if !ok || !bound.typ.same(variant) {
			return false
		}
		for _, field := range p.Fields {
			if field == nil || !g.catchallPattern(field.Pattern) {
				return false
			}
		}
		return true
	}
	return false
}

func (g *gen) residualPatternTypes(pattern ast.Pattern, alternatives []valType) []valType {
	remaining := make([]valType, 0, len(alternatives))
	for _, variant := range alternatives {
		if !g.patternCovers(pattern, variant) {
			remaining = append(remaining, variant)
		}
	}
	return remaining
}

// closedByEarlierClauses reports a struct pattern without a type name whose
// subject had an open alternative that earlier clauses took: `case { at }`
// after `case e: Error` on a `!Token` reads the fields of a Token.
func (g *gen) closedByEarlierClauses(pattern ast.Pattern, subject valType, remaining []valType) bool {
	p, ok := pattern.(*ast.StructPattern)
	return ok && (p.StructType == nil || p.StructType.Name == "") && len(remaining) != 0 &&
		slices.ContainsFunc(patternAlternatives(subject), openAlternative) && !slices.ContainsFunc(remaining, openAlternative)
}

func openAlternative(typ valType) bool {
	return typ.kind == kindInterface || typ.kind == kindFieldValue
}

func (g *gen) emitResidualBinding(expect, narrowed valType) error {
	if expect.same(narrowed) {
		return nil
	}
	if narrowed.kind == kindNil {
		g.discard(expect)
		g.a.aconstNull()
		g.a.checkcast("java/lang/Object")
		return nil
	}
	if expect.kind == kindUnion {
		return g.emitUnionResidual(expect, narrowed)
	}
	if expect.kind == kindOption || expect.kind == kindResult {
		return g.emitOutcomeResidual(expect, narrowed)
	}
	if expect.kind == kindResult && narrowed.same(errorType()) {
		g.a.getfield(outcomeClass, "error", "Ljava/lang/Object;")
		g.a.checkcast(errorClass)
		return nil
	}
	return g.emitNarrowValue(expect, narrowed)
}
