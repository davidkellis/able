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
	for i, field := range expr.Fields {
		previous, hinted := g.hint, g.hinted
		value := literalFieldValue(field)
		if layoutErr == nil {
			for j, declaration := range layout.fields {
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
	g.updateSlots[expr] = slots
	return nil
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
	seen := map[string]bool{}
	for _, field := range expr.Fields {
		if field == nil || field.Name == nil {
			return valType{}, g.fail(expr, "struct field is missing a name")
		}
		if seen[field.Name.Name] {
			return valType{}, g.fail(field, "duplicate field %s", field.Name.Name)
		}
		seen[field.Name.Name] = true
		value := literalFieldValue(field)
		slot, ok := slots[field.Name.Name]
		if value == nil || !ok {
			return valType{}, g.fail(field, "struct %s has no field %s", layout.name, field.Name.Name)
		}
		got, err := g.emitExpected(value, slot.typ)
		if err != nil {
			return valType{}, err
		}
		if err := g.coerce(got, slot.typ, value); err != nil {
			return valType{}, err
		}
		g.store(slot.slot, slot.typ)
	}
	for i, src := range expr.FunctionalUpdateSources {
		got, err := g.emitExpr(src)
		if err != nil {
			return valType{}, err
		}
		if got.class != layout.className {
			return valType{}, g.fail(src, "functional update source must be same struct type")
		}
		if i+1 < len(expr.FunctionalUpdateSources) {
			g.a.popCat1()
			continue
		}
		g.a.astore(g.scratchObj, layout.className)
	}
	g.a.newObject(layout.className)
	g.a.dup()
	g.a.invoke(0xb7, layout.className, "<init>", "()V", true)
	for _, field := range layout.fields {
		g.a.dup()
		if slot, ok := slots[field.name]; ok {
			g.load(slot.slot, slot.typ)
		} else {
			g.a.aload(g.scratchObj)
			g.a.checkcast(layout.className)
			g.getStructField(layout.className, field.name, field.typ)
		}
		g.putStructField(layout.className, field.name, field.typ)
	}
	if layoutCaptureBounds(layout) != nil {
		// A functional update copies its source, choice included (spec 10.3.6).
		g.a.dup()
		g.a.aload(g.scratchObj)
		g.a.checkcast(layout.className)
		g.a.getfield(layout.className, captureField, captureFieldDesc)
		g.a.putfield(layout.className, captureField, captureFieldDesc)
	}
	return valType{kind: kindStruct, class: layout.className}, nil
}
