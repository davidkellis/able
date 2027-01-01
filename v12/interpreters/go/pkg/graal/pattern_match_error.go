package graal

import (
	"sort"
	"strings"
)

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
			if layout.template == nil || layout.template.erased {
				return lexicalSourceName(layout.name)
			}
			args := make([]valType, 0, len(layout.template.typeParams))
			for _, param := range layout.template.typeParams {
				if arg, ok := layout.subst[param]; ok {
					args = append(args, arg)
				}
			}
			return appliedTypeLabel(layout.name, args)
		}
	case kindInterface:
		if iface := allIfaces[typ.class]; iface != nil {
			return appliedTypeLabel(iface.name, iface.args)
		}
	case kindFuture:
		return appliedTypeLabel("Future", []valType{typ.futureResult()})
	case kindOption:
		return "?" + patternLabelOperand(patternTypeLabel(*typ.elem), " | ")
	case kindResult:
		return "!" + patternLabelOperand(patternTypeLabel(*typ.elem), " | ")
	case kindUnion:
		if name := recursiveUnionName(typ); name != "" {
			return name
		}
		layout := unionValueLayout(typ)
		if layout == nil { // declared by another loaded package
			return typ.class
		}
		var names []string
		for _, member := range patternAlternatives(typ) {
			names = append(names, patternTypeLabel(member))
		}
		// An unnamed union's members are ordered by internal keys.
		if layout.source == "" {
			sort.Strings(names)
		}
		return strings.Join(names, " | ")
	case kindFunc:
		if shape, known := knownFunctionShape(typ); known {
			params := make([]string, len(shape.params))
			for i, param := range shape.params {
				params[i] = patternTypeLabel(param)
			}
			return "(" + strings.Join(params, ", ") + ") -> " + patternTypeLabel(shape.ret)
		}
	case kindIter:
		if typ.elem != nil {
			return appliedTypeLabel("Iterator", []valType{*typ.elem})
		}
	case kindChannel:
		if typ.elem != nil {
			return appliedTypeLabel("Channel", []valType{*typ.elem})
		}
	case kindMutex:
		return "Mutex"
	case kindDyn:
		return "dyn.Package"
	case kindVoid:
		return "void"
	case kindPolyFunc:
		return "a generic function"
	case kindDefinition:
		return "a type"
	case kindFieldValue:
		return "a dynamic value"
	}
	return variantKey(typ)
}

// interfaceLabel names an interface class.
func interfaceLabel(class string) string {
	return patternTypeLabel(valType{kind: kindInterface, class: class})
}

func appliedTypeLabel(name string, args []valType) string {
	name = lexicalSourceName(name)
	for _, arg := range args {
		name += " " + patternLabelOperand(patternTypeLabel(arg), " ")
	}
	return name
}

// typeOrigin is where the nominal type a label names is declared. A mismatch
// between two types of the same name reports it.
func typeOrigin(typ valType) string {
	switch typ.kind {
	case kindStruct:
		if layout := allStructs[typ.class]; layout != nil {
			return layout.declaration
		}
	case kindInterface:
		if iface := allIfaces[typ.class]; iface != nil {
			return iface.declaration
		}
	case kindArray, kindOption, kindResult:
		if typ.elem != nil {
			return typeOrigin(*typ.elem)
		}
	}
	return ""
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
	return g.emitMismatchRaise("Pattern mismatch in assignment: expected ", expected, subject)
}

// emitTypedMatchError raises the MatchError of a value that does not fit a
// typed binding, field or element.
func (g *gen) emitTypedMatchError(want valType, subject binding) error {
	return g.emitMismatchRaise("Typed pattern mismatch in assignment: expected ", patternTypeLabel(want), subject)
}

func (g *gen) emitMismatchRaise(prefix, expected string, subject binding) error {
	g.a.ldcString(prefix + expected + ", got ")
	switch subject.typ.kind {
	case kindFieldValue, kindInterface, kindUnion, kindOption, kindResult:
		if subject.typ.kind == kindInterface {
			recordImplementorTypes(subject.typ.class, g.structs)
		}
		g.load(subject.slot, subject.typ)
		if err := g.emitSemanticValue(subject.typ); err != nil {
			return err
		}
		g.a.ldcString(expected)
		g.a.invoke(0xb8, "able/prog/DynSemanticTypes", "rejectedLabel", "(Lable/prog/FieldValue;Ljava/lang/String;)Ljava/lang/String;", false)
	default:
		got := patternTypeLabel(subject.typ)
		if origin := typeOrigin(subject.typ); got == expected && origin != "" {
			got += " (declared in " + origin + ")"
		}
		if !strings.HasPrefix(expected, "Future ") {
			got += taskHint(subject.typ)
		}
		g.a.ldcString(got)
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
		g.a.ldcString(patternTypeLabel(want))
		g.a.invoke(0xb8, "able/prog/DynSemanticTypes", "rejectedLabel", "(Lable/prog/FieldValue;Ljava/lang/String;)Ljava/lang/String;", false)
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

// recursiveUnionName is the name of a union that contains itself, as
// `union Json = nil | String | Array Json` does; its members have no finite label.
func recursiveUnionName(union valType) string {
	layout := unionValueLayout(union)
	if layout == nil || layout.name == "" {
		return ""
	}
	seen := map[string]bool{}
	var mentions func(typ valType) bool
	mentions = func(typ valType) bool {
		if typ.kind == kindUnion {
			if typ.class == union.class && len(seen) != 0 {
				return true
			}
			if seen[typ.class] {
				return false
			}
			seen[typ.class] = true
			for _, member := range patternAlternatives(typ) {
				if mentions(member) {
					return true
				}
			}
		}
		if typ.elem != nil && mentions(*typ.elem) {
			return true
		}
		for _, argument := range typ.arguments {
			if mentions(argument) {
				return true
			}
		}
		if layout := allStructs[typ.class]; typ.kind == kindStruct && layout != nil && layout.template != nil {
			for _, param := range layout.template.typeParams {
				if argument, ok := layout.subst[param]; ok && mentions(argument) {
					return true
				}
			}
		}
		return false
	}
	if !mentions(union) {
		return ""
	}
	return lexicalSourceName(layout.name)
}
