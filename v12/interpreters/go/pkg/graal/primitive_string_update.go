package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) scanPrimitiveStringUpdate(expr *ast.StructLiteral, layout *structLayout) error {
	if g.updateSlots == nil {
		g.updateSlots = map[*ast.StructLiteral]map[string]binding{}
	}
	slots := map[string]binding{}
	for _, field := range layout.fields {
		slots[field.name] = g.allocSlot(field.typ)
	}
	g.updateSlots[expr] = slots
	return nil
}

func (g *gen) emitPrimitiveStringUpdate(expr *ast.StructLiteral, layout *structLayout) (valType, error) {
	slots := g.updateSlots[expr]
	provided := map[string]bool{}
	// Match ordinary struct updates: explicit entries precede spread sources,
	// each expression runs once, and the final spread supplies missing fields.
	for _, field := range expr.Fields {
		if field == nil || field.Name == nil {
			return valType{}, g.fail(expr, "struct field is missing a name")
		}
		name := field.Name.Name
		if provided[name] {
			return valType{}, g.fail(field, "duplicate field %s", name)
		}
		provided[name] = true
		bound, ok := slots[name]
		value := literalFieldValue(field)
		if !ok || value == nil {
			return valType{}, g.fail(field, "struct %s has no field %s", layout.name, name)
		}
		got, err := g.emitExpected(value, bound.typ)
		if err != nil {
			return valType{}, err
		}
		if err := g.coerce(got, bound.typ, value); err != nil {
			return valType{}, err
		}
		g.store(bound.slot, bound.typ)
	}
	for i, source := range expr.FunctionalUpdateSources {
		got, err := g.emitExpr(source)
		if err != nil {
			return valType{}, err
		}
		if got.kind != kindString {
			return valType{}, g.fail(source, "functional update source must be same struct type")
		}
		if i+1 < len(expr.FunctionalUpdateSources) {
			g.a.popCat1()
			continue
		}
		g.a.astore(g.scratchObj, "java/lang/String")
	}
	for _, field := range layout.fields {
		if provided[field.name] {
			continue
		}
		g.a.aload(g.scratchObj)
		g.a.checkcast("java/lang/String")
		if _, err := g.emitStringField(&ast.MemberAccessExpression{Member: &ast.Identifier{Name: field.name}}); err != nil {
			return valType{}, err
		}
		g.store(slots[field.name].slot, slots[field.name].typ)
	}
	return g.emitPrimitiveStringLiteral(slots)
}
