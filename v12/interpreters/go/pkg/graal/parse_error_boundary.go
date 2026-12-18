package graal

import "fmt"

const (
	parseErrorClass   = "able/prog/ParseError"
	parseSpanClass    = "able/prog/ParseSpan"
	parseFailureClass = "able/prog/DynParseFailure"
)

// ParseError and its Span are language-owned diagnostic boundaries (§11.3.2),
// just like IndexError. User declarations with the same short name stay nominal.
func addParseErrorLayouts(structs map[string]*structLayout, order []*structLayout) []*structLayout {
	layouts := []*structLayout{
		{name: "Span", className: parseSpanClass, fields: []structField{
			{name: "start", typ: integerType(64, true)}, {name: "end", typ: integerType(64, true)},
		}},
		{name: "ParseError", className: parseErrorClass, implementsError: true, fields: []structField{
			{name: "message", typ: stringType()},
			{name: "span", typ: valType{kind: kindStruct, class: parseSpanClass}},
			{name: "is_incomplete", typ: boolType()},
		}},
	}
	for _, layout := range layouts {
		if allStructs[layout.className] == nil {
			allStructs[layout.className] = layout
		}
		layout.ambient = true
		name := layout.name
		if _, exists := structs[name]; exists {
			name = "$runtime:" + name
		}
		structs[name] = layout
		order = append(order, layout)
	}
	return order
}

func validateParseErrorBoundary(layout *structLayout) error {
	var required []structField
	switch layout.className {
	case parseSpanClass:
		required = []structField{{name: "start", typ: integerType(64, true)}, {name: "end", typ: integerType(64, true)}}
	case parseErrorClass:
		required = []structField{{name: "message", typ: stringType()},
			{name: "span", typ: valType{kind: kindStruct, class: parseSpanClass}},
			{name: "is_incomplete", typ: boolType()}}
	default:
		return nil
	}
	fields := map[string]valType{}
	for _, field := range layout.fields {
		fields[field.name] = field.typ
	}
	if len(layout.fields) == len(required) {
		valid := true
		for _, field := range required {
			got, exists := fields[field.name]
			valid = valid && exists && got.same(field.typ)
		}
		if valid {
			layout.fields = required
			return nil
		}
	}
	return fmt.Errorf("canonical %s does not match its language runtime boundary", layout.name)
}

func (g *gen) emitDynParseError(input binding) {
	load := func() { g.load(input.slot, input.typ); g.a.checkcast(parseFailureClass) }
	g.a.newObject(parseErrorClass)
	g.a.dup()
	g.a.invoke(0xb7, parseErrorClass, "<init>", "()V", true)
	g.a.dup()
	load()
	g.a.invoke(0xb6, parseFailureClass, "getMessage", "()Ljava/lang/String;", true)
	g.a.putfield(parseErrorClass, "message", "Ljava/lang/String;")
	g.a.dup()
	g.a.newObject(parseSpanClass)
	g.a.dup()
	g.a.invoke(0xb7, parseSpanClass, "<init>", "()V", true)
	for _, name := range []string{"start", "end"} {
		g.a.dup()
		load()
		g.a.getfield(parseFailureClass, name, "J")
		g.a.putfield(parseSpanClass, name, "J")
	}
	g.a.putfield(parseErrorClass, "span", "L"+parseSpanClass+";")
	g.a.dup()
	load()
	g.a.getfield(parseFailureClass, "incomplete", "Z")
	g.a.putfield(parseErrorClass, "is_incomplete", "Z")
}

func (g *gen) packDynFailure() {
	input := g.fieldTransportSlot(valType{kind: kindInterface, class: "java/lang/Object"}, true)
	g.store(input.slot, input.typ)
	stack, locals := append([]vinfo(nil), g.a.stack...), append([]vinfo(nil), g.a.locals...)
	message, done := g.fresh("dyn_error_message"), g.fresh("dyn_error_done")
	parsed := g.fresh("dyn_error_parsed")
	g.load(input.slot, input.typ)
	g.a.instanceof(errorClass)
	g.a.ifBranch(0x99, parsed)
	g.load(input.slot, input.typ)
	g.a.checkcast(errorClass)
	g.a.gotoLabel(done)
	g.a.setStack(stack)
	g.a.locals = append([]vinfo(nil), locals...)
	g.a.label(parsed)
	g.load(input.slot, input.typ)
	g.a.instanceof(parseFailureClass)
	g.a.ifBranch(0x99, message)
	g.emitDynParseError(input)
	g.a.checkcast(errorClass)
	g.a.gotoLabel(done)
	g.a.setStack(stack)
	g.a.locals = append([]vinfo(nil), locals...)
	g.a.label(message)
	g.a.newObject("able/prog/MessageError")
	g.a.dup()
	g.a.invoke(0xb7, "able/prog/MessageError", "<init>", "()V", true)
	g.a.dup()
	g.load(input.slot, input.typ)
	g.a.checkcast("java/lang/String")
	g.a.putfield("able/prog/MessageError", "message", "Ljava/lang/String;")
	g.a.checkcast(errorClass)
	g.a.label(done)
	g.packFailure()
}
