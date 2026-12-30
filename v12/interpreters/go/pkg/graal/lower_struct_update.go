package graal

import "able/interpreter-go/pkg/ast"

func literalFieldValue(field *ast.StructFieldInitializer) ast.Expression {
	if field == nil {
		return nil
	}
	if field.Value != nil {
		return field.Value
	}
	if field.IsShorthand && field.Name != nil {
		return field.Name
	}
	return nil
}

func (g *gen) scanStructLiteral(expr *ast.StructLiteral) error {
	if expr == nil {
		return nil
	}
	layout, layoutErr := g.structLayoutOf(expr)
	if layoutErr == nil && layout.foreignImage != "" {
		return g.fail(expr, "foreign Error construction requires its original constructor capabilities")
	}
	fields := layout
	if layoutErr == nil {
		// A lambda in a field takes its parameter types with the evidence of
		// this value's type arguments, which the shared layout leaves out.
		var err error
		if fields, err = g.valueStructLayout(g.structLiteralType(expr, layout), layout); err != nil {
			return err
		}
	}
	for i, field := range expr.Fields {
		previous, hinted := g.hint, g.hinted
		value := literalFieldValue(field)
		if layoutErr == nil {
			for j, declaration := range fields.fields {
				if layout.positional && i == j || !layout.positional && field != nil && field.Name != nil && field.Name.Name == declaration.name {
					g.hint, g.hinted = declaration.typ, true
					if err := g.noteExpectedLambda(value, declaration.typ); err != nil {
						g.hint, g.hinted = previous, hinted
						return err
					}
					break
				}
			}
		}
		err := g.scanExpr(value)
		g.hint, g.hinted = previous, hinted
		if err != nil {
			return err
		}
	}
	for _, src := range expr.FunctionalUpdateSources {
		if err := g.scanExpr(src); err != nil {
			return err
		}
	}
	if len(expr.FunctionalUpdateSources) == 0 {
		if g.structLiteralSlots == nil {
			g.structLiteralSlots = map[*ast.StructLiteral][]binding{}
		}
		if _, planned := g.structLiteralSlots[expr]; !planned {
			var slots []binding
			for range expr.Fields {
				slots = append(slots, g.allocSlot(valType{kind: kindInterface, class: "java/lang/Object"}))
			}
			g.structLiteralSlots[expr] = slots
		}
		return nil
	}
	if layoutErr != nil {
		return layoutErr
	}
	if primitiveStringLayout(layout) {
		return g.scanPrimitiveStringUpdate(expr, layout)
	}
	slots := map[string]binding{}
	for _, field := range expr.Fields {
		if field == nil || field.Name == nil {
			continue
		}
		var typ valType
		found := false
		for _, decl := range layout.fields {
			if decl.name == field.Name.Name {
				typ = decl.typ
				found = true
			}
		}
		if !found {
			continue
		}
		slots[field.Name.Name] = binding{slot: g.nextSlot, typ: typ}
		g.nextSlot += typ.slots()
	}
	if g.updateSlots == nil {
		g.updateSlots = map[*ast.StructLiteral]map[string]binding{}
	}
	slots[updateResult] = g.allocSlot(valType{kind: kindStruct, class: layout.className})
	g.updateSlots[expr] = slots
	return nil
}

// updateResult keys the slot of the struct a functional update builds.
const updateResult = ""

// emitUpdateEntries evaluates an update's entries in source order, each once
// (spec 4.5.2). Fields go to their slots; the last spread, which supplies
// every field not written after it, is left on the stack for copy. It returns
// the names of the fields written after that spread.
func (g *gen) emitUpdateEntries(expr *ast.StructLiteral, layout *structLayout, subject valType, copy func()) (map[string]bool, error) {
	slots := g.updateSlots[expr]
	seen, overrides := map[string]bool{}, map[string]bool{}
	spreads := len(expr.FunctionalUpdateSources)
	for _, entry := range expr.Entries() {
		if entry.Source != nil {
			got, err := g.emitExpr(entry.Source)
			if err != nil {
				return nil, err
			}
			if got.kind != subject.kind || got.class != subject.class {
				return nil, g.fail(entry.Source, "functional update source must be same struct type")
			}
			if spreads--; spreads > 0 {
				g.a.popCat1()
			} else {
				copy()
			}
			continue
		}
		field := entry.Field
		if field == nil || field.Name == nil {
			return nil, g.fail(expr, "struct field is missing a name")
		}
		name := field.Name.Name
		if seen[name] {
			return nil, g.fail(field, "duplicate field %s", name)
		}
		seen[name] = true
		value := literalFieldValue(field)
		slot, ok := slots[name]
		if value == nil || !ok {
			return nil, g.fail(field, "struct %s has no field %s", layout.name, name)
		}
		got, err := g.emitExpected(value, slot.typ)
		if err != nil {
			return nil, err
		}
		if err := g.coerce(got, slot.typ, value); err != nil {
			return nil, err
		}
		g.store(slot.slot, slot.typ)
		overrides[name] = spreads == 0
	}
	return overrides, nil
}

func (g *gen) zeroUpdateSlots() {
	var ordered []binding
	for _, slots := range g.updateSlots {
		for _, b := range slots {
			ordered = append(ordered, b)
		}
	}
	for _, b := range orderLocalBindings(ordered) {
		g.zeroLocal(b)
	}
}

func (g *gen) emitStructUpdate(expr *ast.StructLiteral, layout *structLayout) (valType, error) {
	if layout.positional {
		return valType{}, g.fail(expr, "functional update only supported for named structs")
	}
	if len(expr.FunctionalUpdateSources) == 0 {
		return valType{}, g.fail(expr, "functional update needs a source")
	}
	slots := g.updateSlots[expr]
	typ := valType{kind: kindStruct, class: layout.className}
	result, ok := slots[updateResult]
	if !ok {
		return valType{}, g.fail(expr, "functional update was not planned")
	}
	// The spread is copied before later field expressions run, which may
	// change its source.
	overrides, err := g.emitUpdateEntries(expr, layout, typ, func() {
		g.a.astore(g.scratchObj, layout.className)
		loadSource := func() {
			g.a.aload(g.scratchObj)
			g.a.checkcast(layout.className)
		}
		g.a.newObject(layout.className)
		g.a.dup()
		g.a.invoke(0xb7, layout.className, "<init>", "()V", true)
		for _, field := range layout.fields {
			g.a.dup()
			loadSource()
			g.getStructField(layout.className, field.name, field.typ)
			g.putStructField(layout.className, field.name, field.typ)
		}
		if keepsImplementations(layout) {
			// A functional update copies its source, choice included (spec 10.3.6).
			g.a.dup()
			loadSource()
			g.a.getfield(layout.className, captureField, captureFieldDesc)
			g.a.putfield(layout.className, captureField, captureFieldDesc)
		}
		g.store(result.slot, result.typ)
	})
	if err != nil {
		return valType{}, err
	}
	g.load(result.slot, result.typ)
	for _, field := range layout.fields {
		if overrides[field.name] {
			g.a.dup()
			g.load(slots[field.name].slot, slots[field.name].typ)
			g.putStructField(layout.className, field.name, field.typ)
		}
	}
	return typ, nil
}
