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
	slots[updateResult] = g.allocSlot(stringType())
	g.updateSlots[expr] = slots
	return nil
}

func (g *gen) emitPrimitiveStringUpdate(expr *ast.StructLiteral, layout *structLayout) (valType, error) {
	slots := g.updateSlots[expr]
	source := slots[updateResult]
	provided, err := g.emitUpdateEntries(expr, layout, stringType(), func() { g.store(source.slot, source.typ) })
	if err != nil {
		return valType{}, err
	}
	for _, field := range layout.fields {
		if provided[field.name] {
			continue
		}
		g.load(source.slot, source.typ)
		if _, err := g.emitStringField(&ast.MemberAccessExpression{Member: &ast.Identifier{Name: field.name}}); err != nil {
			return valType{}, err
		}
		g.store(slots[field.name].slot, slots[field.name].typ)
	}
	return g.emitPrimitiveStringLiteral(slots)
}
