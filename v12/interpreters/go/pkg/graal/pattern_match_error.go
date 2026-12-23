package graal

import "strings"

const matchErrorClass = "able/prog/MatchError"

func patternTypeLabel(typ valType) string {
	switch typ.kind {
	case kindLong, kindWide:
		if typ.character {
			return "char"
		}
		return typ.integerName()
	case kindArray:
		if typ.elem != nil {
			return "Array " + patternLabelOperand(patternTypeLabel(*typ.elem), " ")
		}
		return "Array"
	case kindStruct:
		if layout := allStructs[typ.class]; layout != nil {
			return lexicalSourceName(layout.name)
		}
	case kindInterface:
		if iface := allIfaces[typ.class]; iface != nil {
			return lexicalSourceName(iface.name)
		}
	case kindOption:
		return "?" + patternLabelOperand(patternTypeLabel(*typ.elem), " | ")
	case kindResult:
		return "!" + patternLabelOperand(patternTypeLabel(*typ.elem), " | ")
	case kindUnion:
		var names []string
		for _, member := range patternAlternatives(typ) {
			names = append(names, patternTypeLabel(member))
		}
		return strings.Join(names, " | ")
	}
	return variantKey(typ)
}

// patternLabelOperand parenthesizes a nested label as ast.TypeLabel does
// (`Array (i32 | String)`), so Go and JVM messages name types alike.
func patternLabelOperand(label, separator string) string {
	if strings.Contains(label, separator) {
		return "(" + label + ")"
	}
	return label
}

func (g *gen) emitPatternMatchError(expected string, subject binding) error {
	return g.emitMismatchRaise("Pattern mismatch in assignment: expected "+expected+", got ", subject)
}

// emitTypedMatchError raises the MatchError of a value that does not fit a
// typed binding, field or element.
func (g *gen) emitTypedMatchError(expected string, subject binding) error {
	return g.emitMismatchRaise("Typed pattern mismatch in assignment: expected "+expected+", got ", subject)
}

func (g *gen) emitMismatchRaise(prefix string, subject binding) error {
	g.a.ldcString(prefix)
	switch subject.typ.kind {
	case kindFieldValue, kindInterface, kindUnion, kindOption, kindResult:
		g.load(subject.slot, subject.typ)
		if err := g.emitSemanticValue(subject.typ); err != nil {
			return err
		}
		g.a.invoke(0xb8, "able/prog/DynSemanticTypes", "label", "(Lable/prog/FieldValue;)Ljava/lang/String;", false)
	default:
		g.a.ldcString(patternTypeLabel(subject.typ))
	}
	g.a.invoke(0xb6, "java/lang/String", "concat", "(Ljava/lang/String;)Ljava/lang/String;", true)
	g.emitMatchRaise()
	return nil
}

// emitMatchRaise raises a MatchError whose message is on the stack.
func (g *gen) emitMatchRaise() {
	g.a.astore(g.scratchRef, "java/lang/String")
	g.a.newObject(matchErrorClass)
	g.a.dup()
	g.a.invoke(0xb7, matchErrorClass, "<init>", "()V", true)
	g.a.dup()
	g.a.aload(g.scratchRef)
	g.a.putfield(matchErrorClass, "message", "Ljava/lang/String;")
	g.wrapRaised()
}

// emitBoundaryConversion converts the open value on the stack to want by the
// typed binding write rule (emitAssignmentConversion), raising MatchError with
// prefix + "<want>, got <actual>" when it does not fit. Dynamic calls use it
// for arguments and returns (spec 5.1).
func (g *gen) emitBoundaryConversion(want valType, prefix string) error {
	prefix0 := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	base := append([]vinfo(nil), g.a.locals...)
	subject := g.allocDynamicCallStage(fieldValueType())
	g.a.dup()
	g.store(subject.slot, subject.typ)
	if err := g.emitAssignmentConversion(want); err != nil {
		return err
	}
	entry := append([]vinfo(nil), g.a.locals...)
	failed, done := g.fresh("boundary_failed"), g.fresh("boundary_done")
	g.a.dup()
	g.a.getfield(outcomeClass, "ok", "Z")
	g.a.ifBranch(0x99, failed)
	g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
	g.unbox(want)
	g.a.gotoLabel(done)
	g.a.setStack(append(append([]vinfo(nil), prefix0...), outcomeType(kindResult, want).vinfo()))
	g.a.locals = append([]vinfo(nil), entry...)
	g.a.label(failed)
	g.a.popCat1()
	g.a.ldcString(prefix + patternTypeLabel(want) + ", got ")
	if userElementArray(want) {
		// Arrays whose elements are user declarations have no shared JVM
		// representation yet; name that cause rather than the erased leaf.
		g.a.ldcString(patternTypeLabel(want))
		g.load(subject.slot, subject.typ)
		g.a.invoke(0xb8, "able/prog/DynSemanticTypes", "userArrayLabel", "(Ljava/lang/String;Lable/prog/FieldValue;)Ljava/lang/String;", false)
	} else {
		g.load(subject.slot, subject.typ)
		g.a.invoke(0xb8, "able/prog/DynSemanticTypes", "label", "(Lable/prog/FieldValue;)Ljava/lang/String;", false)
	}
	g.a.invoke(0xb6, "java/lang/String", "concat", "(Ljava/lang/String;)Ljava/lang/String;", true)
	g.emitMatchRaise()
	g.a.setStack(append(append([]vinfo(nil), prefix0...), want.vinfo()))
	g.a.locals = base
	g.a.label(done)
	return nil
}

func userElementArray(typ valType) bool {
	return typ.kind == kindArray && typ.elem != nil && !kernelArrayElement(*typ.elem)
}
