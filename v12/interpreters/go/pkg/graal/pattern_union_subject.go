package graal

import (
	"able/interpreter-go/pkg/ast"
)

// A destructuring pattern whose subject is a union, `?T` or `!T` (dynamic
// code; spec 6.10) first narrows the subject to the one member the pattern
// can match, as a typed pattern does: the struct its type names, the only
// struct with its fields, or the only Array member. A subject holding another
// member fails the pattern, which raises MatchError where it would for any
// failed destructuring.

// patternUnionMember reports whether pat destructures a subject of a type with
// alternatives (applicable) and, if so, the member it narrows to (found).
func (g *gen) patternUnionMember(pat ast.Pattern, subject valType) (member valType, applicable, found bool, err error) {
	switch subject.kind {
	case kindUnion, kindOption, kindResult:
	case kindInterface:
		return g.patternInterfaceMember(pat, subject)
	default:
		return valType{}, false, false, nil
	}
	if !compositePattern(pat) {
		return valType{}, false, false, nil
	}
	if subject.kind == kindUnion && unionValueLayout(subject) == nil || subject.kind != kindUnion && subject.elem == nil {
		return valType{}, true, false, g.fail(pat, "pattern subject representation is not lowered yet")
	}
	var candidates []valType
	switch p := pat.(type) {
	case *ast.ArrayPattern:
		for _, alt := range patternAlternatives(subject) {
			if alt.kind == kindArray && alt.elem != nil {
				candidates = append(candidates, alt)
			}
		}
	case *ast.StructPattern:
		for _, alt := range patternAlternatives(subject) {
			if alt.kind == kindStruct && g.structPatternFits(p, alt) {
				candidates = append(candidates, alt)
			}
		}
	default:
		return valType{}, false, false, nil
	}
	switch {
	case len(candidates) == 0:
		// An interface member (`Error` in `!T`) may hold the named struct.
		for _, alternative := range patternAlternatives(subject) {
			if alternative.kind == kindInterface {
				member, _, found, err := g.patternInterfaceMember(pat, alternative)
				if found || err != nil {
					return member, true, found, err
				}
			}
		}
		return valType{}, true, false, nil
	case len(candidates) > 1:
		return valType{}, true, false, g.fail(pat, "pattern matches more than one member of the subject's union")
	}
	return candidates[0], true, true, nil
}

// structPatternFits reports whether a struct pattern names typ's struct, or,
// without a type name, has typ's shape (its fields, or its positional count).
func (g *gen) structPatternFits(pattern *ast.StructPattern, typ valType) bool {
	layout := g.layoutByClass(typ.class)
	if layout == nil {
		return false
	}
	if pattern.StructType != nil && pattern.StructType.Name != "" {
		return g.patternNominalMatches(pattern.StructType.Name, layout)
	}
	if layout.positional {
		return len(pattern.Fields) == len(layout.fields)
	}
	for i, field := range pattern.Fields {
		if _, ok := assignmentPatternField(layout, field, i, false); !ok {
			return false
		}
	}
	return true
}

// declareNarrowedPattern gives a union-subject pattern the slot of the member
// it narrows to, then declares its bindings by that member.
func (g *gen) declareNarrowedPattern(pat ast.Pattern, subject valType, seen map[string]bool) (int, bool, error) {
	member, applicable, found, err := g.patternUnionMember(pat, subject)
	if err != nil || !applicable || !found {
		return 0, false, err
	}
	g.narrowedSlots[pat] = g.allocSlot(member)
	if member.kind == kindArray {
		g.trackArray(member)
	}
	added, err := g.declarePattern(pat, member, seen)
	return added, true, err
}

// stageNarrowedSubject tests that src holds the member the pattern narrows
// to (else jumps to miss) and stores that member in the pattern's slot.
func (g *gen) stageNarrowedSubject(pat ast.Pattern, src binding, miss string) (binding, error) {
	narrowed, ok := g.narrowedSlots[pat]
	if !ok || src.typ.same(narrowed.typ) {
		return src, nil
	}
	return narrowed, g.stageMember(src, narrowed, miss)
}

// stageMember stores src's value in member if it has that type, else jumps to miss.
func (g *gen) stageMember(src, member binding, miss string) error {
	g.load(src.slot, src.typ)
	if g.canNarrow(src.typ, member.typ) {
		if err := g.emitNarrowTest(src.typ, member.typ, miss); err != nil {
			return err
		}
		g.load(src.slot, src.typ)
		if err := g.emitNarrowValue(src.typ, member.typ); err != nil {
			return err
		}
		g.store(member.slot, member.typ)
		return nil
	}
	if err := g.emitSemanticValue(src.typ); err != nil {
		return err
	}
	if err := g.emitAssignmentConversion(member.typ); err != nil {
		return err
	}
	fits := g.fresh("member_fits")
	g.a.dup()
	g.a.getfield(outcomeClass, "ok", "Z")
	g.a.ifBranch(0x9a, fits)
	below := append([]vinfo(nil), g.a.stack...)
	g.a.popCat1()
	g.a.gotoLabel(miss)
	g.a.setStack(below)
	g.a.label(fits)
	g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
	g.unbox(member.typ)
	g.store(member.slot, member.typ)
	return nil
}

// narrowedSubject is the slot stageNarrowedSubject filled for pat, if any.
func (g *gen) narrowedSubject(pat ast.Pattern, src binding) binding {
	if narrowed, ok := g.narrowedSlots[pat]; ok {
		return narrowed
	}
	return src
}

// narrowedPatternFacts: a pattern that no member fits always fails; one that
// narrows is refutable and otherwise as its member makes it.
func (g *gen) narrowedPatternFacts(pat ast.Pattern, member valType, found bool, err error) (impossible, refutable bool, _ error) {
	if err != nil {
		return false, false, err
	}
	if !found {
		return true, true, nil
	}
	impossible, _, err = g.assignmentPatternFacts(pat, member)
	return impossible, true, err
}

// patternInterfaceMember narrows an interface subject to the struct a struct
// pattern names (`Point { x, y } := shape else { ... }`), as the typed
// pattern `Point { x, y }: Point` would; another implementation fails it.
func (g *gen) patternInterfaceMember(pat ast.Pattern, subject valType) (valType, bool, bool, error) {
	p, ok := pat.(*ast.StructPattern)
	if !ok || p.StructType == nil || p.StructType.Name == "" {
		return valType{}, false, false, nil
	}
	member, err := g.typeOf(ast.Ty(p.StructType.Name))
	if err != nil || member.kind != kindStruct {
		return valType{}, false, false, nil
	}
	if !g.canNarrow(subject, member) {
		return valType{}, true, false, nil
	}
	return member, true, true, nil
}
