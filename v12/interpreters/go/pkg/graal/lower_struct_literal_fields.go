package graal

import "able/interpreter-go/pkg/ast"

// Evaluate source entries once, before allocating the result. Staging slots are
// planned independently of generic type inference and initialized in the common
// prologue, so skipped branches never introduce verifier-only local types.
func (g *gen) stageStructLiteralFields(expr *ast.StructLiteral, layout *structLayout) (map[string]binding, error) {
	if len(expr.Fields) != len(layout.fields) {
		return nil, g.fail(expr, "struct %s expects %d fields, got %d", layout.name, len(layout.fields), len(expr.Fields))
	}
	slots := g.structLiteralSlots[expr]
	if len(slots) != len(expr.Fields) {
		return nil, g.fail(expr, "struct initializer was not planned")
	}
	fields := map[string]structField{}
	for _, field := range layout.fields {
		fields[field.name] = field
	}
	staged := map[string]binding{}
	for i, entry := range expr.Fields {
		if entry == nil {
			return nil, g.fail(expr, "struct field is missing")
		}
		var field structField
		if layout.positional {
			if entry.Name != nil {
				return nil, g.fail(entry, "struct %s field %d is positional", layout.name, i)
			}
			field = layout.fields[i]
		} else {
			if entry.Name == nil {
				return nil, g.fail(entry, "struct field is missing a name")
			}
			var ok bool
			field, ok = fields[entry.Name.Name]
			if !ok {
				return nil, g.fail(entry, "struct %s has an unknown field %s", layout.name, entry.Name.Name)
			}
		}
		if _, duplicate := staged[field.name]; duplicate {
			return nil, g.fail(entry, "duplicate field %s", field.name)
		}
		value := literalFieldValue(entry)
		if value == nil {
			return nil, g.fail(entry, "struct field is missing a value")
		}
		got, err := g.emitExpected(value, field.typ)
		if err != nil {
			return nil, err
		}
		if err := g.coerce(got, field.typ, value); err != nil {
			return nil, err
		}
		g.box(field.typ)
		g.a.astore(slots[i].slot, "java/lang/Object")
		staged[field.name] = slots[i]
	}
	return staged, nil
}
