package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) structAssignFields(pattern *ast.StructPattern, layout *structLayout, receiver valType) ([]structBind, error) {
	layout, err := g.valueStructLayout(receiver, layout)
	if err != nil {
		return nil, err
	}
	if pattern.StructType != nil && pattern.StructType.Name != "" && !g.sameStruct(pattern.StructType.Name, layout) {
		return nil, g.fail(pattern, "struct type mismatch in destructuring")
	}
	fields, err := g.structPatternFields(pattern, layout)
	if err != nil {
		return nil, err
	}
	out := make([]structBind, 0, len(fields))
	for _, field := range fields {
		for _, local := range []ast.Pattern{field.whole, field.pattern} {
			if local == nil {
				continue
			}
			bind, err := g.structAssignField(local, field.decl)
			if err != nil {
				return nil, err
			}
			out = append(out, bind)
		}
	}
	return out, nil
}

func (g *gen) structAssignField(local ast.Pattern, decl structField) (structBind, error) {
	bind := structBind{jvm: decl.name, typ: decl.typ, skip: true, at: local}
	view, err := g.acceptTyped(local, decl.typ)
	if err != nil {
		return bind, err
	}
	switch view.kind {
	case typedFail:
		bind.fail = true
		return bind, nil
	case typedConvert:
		// The typed pattern stages and commits its own converted value.
		bind.skip, bind.nested = false, local
		return bind, nil
	case typedNarrow:
		bind.check, bind.narrow = true, view.typ
	}
	if lit, ok := view.inner.(*ast.LiteralPattern); ok {
		bind.lit = lit
		return bind, nil
	}
	bind.at = view.inner
	bind.name, bind.skip, bind.nested, err = g.classifyLocal(view.inner)
	return bind, err
}

// A typed pattern on the left of an assignment relates its annotation to the
// static type of the value it receives.
const (
	typedAsIs    = iota // the annotation is that type
	typedFail           // no value of that type has the annotation's type
	typedNarrow         // one member of that type
	typedConvert        // any other overlap or widening; staged like a match arm
)

type typedDecision struct {
	inner ast.Pattern
	typ   valType
	kind  int
	// always marks a typedConvert that every value of the type passes.
	always bool
}

func (g *gen) acceptTyped(pat ast.Pattern, expect valType) (typedDecision, error) {
	typed, ok := pat.(*ast.TypedPattern)
	if !ok || typed == nil {
		return typedDecision{inner: pat, typ: expect, kind: typedAsIs}, nil
	}
	if typed.TypeAnnotation == nil || typed.Pattern == nil {
		return typedDecision{}, g.fail(typed, "typed pattern is missing a type")
	}
	annotated, err := g.testedType(typed.TypeAnnotation)
	annotated = valueType(annotated)
	if err != nil {
		return typedDecision{}, g.fail(typed, "%v", err)
	}
	view := typedDecision{inner: typed.Pattern, typ: annotated}
	overlaps, always := g.typedPatternOverlap(expect, annotated, typed.Tests)
	switch {
	case annotated.same(expect):
		view.typ, view.kind = expect, typedAsIs
	case g.canNarrow(expect, annotated) && !(typed.Tests && expect.kind == kindFieldValue) && (compositePattern(typed.Pattern) || g.exactMember(expect, annotated)):
		view.kind = typedNarrow
	case !overlaps:
		view.kind = typedFail
	case !compositePattern(typed.Pattern):
		view.kind, view.always = typedConvert, always
	case always:
		// Widening does not change what a nested pattern destructures.
		view.typ, view.kind = expect, typedAsIs
	default:
		return view, g.fail(typed, "a nested pattern under this type annotation is not lowered yet")
	}
	return view, nil
}

// exactMember reports that a union's tag alone identifies the annotation's
// type. An interface or wider member holds other values too.
func (g *gen) exactMember(expect, annotated valType) bool {
	if expect.kind != kindUnion {
		return true
	}
	return unionValueLayout(expect).variants[g.variantTag(expect, annotated)].same(annotated)
}

// typedPatternOverlap reports whether some, and whether every, value of the
// static type passes a typed pattern with the annotation (spec 5.2.7).
func (g *gen) typedPatternOverlap(static, annotated valType, tests bool) (some, every bool) {
	every = true
	for _, member := range patternAlternatives(static) {
		if tests && member.numeric() && !numberAmong(member, annotated) {
			every = false
			continue
		}
		if member.same(annotated) || member.kind != kindUnit && annotated.kind != kindUnit &&
			(g.assignable(member, annotated) || numericPatternWidening(member, annotated)) {
			some = true
			continue
		}
		every = false
		for _, alternative := range patternAlternatives(annotated) {
			if member.same(alternative) || member.kind == kindFieldValue || member.kind == kindInterface || alternative.kind == kindInterface {
				some = true
			}
		}
	}
	return some, every
}
