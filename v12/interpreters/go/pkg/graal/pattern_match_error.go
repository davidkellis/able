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
			return "Array " + patternTypeLabel(*typ.elem)
		}
		return "Array"
	case kindStruct:
		if layout := allStructs[typ.class]; layout != nil {
			return layout.name
		}
	case kindInterface:
		if iface := allIfaces[typ.class]; iface != nil {
			return iface.name
		}
	case kindOption:
		return "?" + patternTypeLabel(*typ.elem)
	case kindResult:
		return "!" + patternTypeLabel(*typ.elem)
	case kindUnion:
		var names []string
		for _, member := range patternAlternatives(typ) {
			names = append(names, patternTypeLabel(member))
		}
		return strings.Join(names, " | ")
	}
	return variantKey(typ)
}

func (g *gen) emitPatternMatchError(expected string, subject binding) error {
	g.a.ldcString("Pattern mismatch in assignment: expected " + expected + ", got ")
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
	g.a.astore(g.scratchRef, "java/lang/String")
	class := matchErrorClass
	g.a.newObject(class)
	g.a.dup()
	g.a.invoke(0xb7, class, "<init>", "()V", true)
	g.a.dup()
	g.a.aload(g.scratchRef)
	g.a.putfield(class, "message", "Ljava/lang/String;")
	g.wrapRaised()
	return nil
}
