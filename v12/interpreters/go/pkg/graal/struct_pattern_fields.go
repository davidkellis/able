package graal

import "able/interpreter-go/pkg/ast"

// structPatternField is one field of a struct pattern matched against a
// layout. whole is the field's own binding beside a nested pattern
// (`address::a: Address { street }`), else nil.
type structPatternField struct {
	decl    structField
	pattern ast.Pattern
	whole   ast.Pattern
	at      *ast.StructPatternField
}

// structPatternFields resolves a pattern's fields by position or by name, as
// the struct is declared: `{ a, b }` alone does not tell which (spec 5.2.4).
func (g *gen) structPatternFields(p *ast.StructPattern, layout *structLayout) ([]structPatternField, error) {
	if layout.positional && len(p.Fields) != len(layout.fields) {
		return nil, g.fail(p, "struct field count mismatch in destructuring: %s has %d positional fields, the pattern has %d", layout.name, len(layout.fields), len(p.Fields))
	}
	out := make([]structPatternField, 0, len(p.Fields))
	seen := map[string]bool{}
	for i, field := range p.Fields {
		local, ok := structFieldLocal(field)
		if !ok {
			return nil, g.fail(p, "struct pattern field is missing a name")
		}
		resolved := structPatternField{pattern: local, whole: g.fieldWhole(field), at: field}
		if layout.positional {
			if !positionalPatternField(field) {
				return nil, g.fail(field, "struct %s fields are numbered", layout.name)
			}
			resolved.decl = layout.fields[i]
			out = append(out, resolved)
			continue
		}
		if field.FieldName == nil || field.FieldName.Name == "" {
			return nil, g.fail(p, "struct %s has named fields", layout.name)
		}
		if seen[field.FieldName.Name] {
			return nil, g.fail(field, "field %s is matched twice", field.FieldName.Name)
		}
		seen[field.FieldName.Name] = true
		resolved.decl, ok = assignmentPatternField(layout, field, i, false)
		if !ok {
			return nil, g.fail(field, "Missing field '%s' during destructuring", field.FieldName.Name)
		}
		out = append(out, resolved)
	}
	return out, nil
}

// positionalPatternField reports a field that can stand for a position: a
// pattern, or a name that is not a rename.
func positionalPatternField(field *ast.StructPatternField) bool {
	if field.FieldName == nil {
		return true
	}
	if field.Binding != nil {
		return false
	}
	if _, discard := field.Pattern.(*ast.WildcardPattern); discard {
		return true
	}
	target := field.FieldTarget()
	return target != nil && (target.Name == field.FieldName.Name || sourceVariableName(target.Name) == field.FieldName.Name)
}

// structPatternShapeFits reports whether every field of the pattern exists in
// the layout, without reading the field types.
func structPatternShapeFits(p *ast.StructPattern, layout *structLayout) bool {
	if layout.positional && len(p.Fields) != len(layout.fields) {
		return false
	}
	for i, field := range p.Fields {
		if field == nil || layout.positional && !positionalPatternField(field) {
			return false
		}
		if _, ok := assignmentPatternField(layout, field, i, layout.positional); !ok {
			return false
		}
	}
	return true
}

// fieldWhole is the pattern of a field's own binding beside a nested pattern.
// Pattern plans are keyed by node, so each field keeps one node.
func (g *gen) fieldWhole(field *ast.StructPatternField) ast.Pattern {
	if field == nil || field.Binding == nil || field.Pattern == ast.Pattern(field.Binding) {
		return nil
	}
	if field.TypeAnnotation == nil {
		return field.Binding
	}
	whole := g.wholePatterns[field]
	if whole == nil {
		whole = ast.NewTypedPattern(field.Binding, field.TypeAnnotation)
		whole.Tests = field.Tests
		ast.SetSpan(whole, field.Span())
		if g.wholePatterns == nil {
			g.wholePatterns = map[*ast.StructPatternField]*ast.TypedPattern{}
		}
		g.wholePatterns[field] = whole
	}
	return whole
}

func (g *gen) scanStructPattern(p *ast.StructPattern, expect valType) error {
	if handled, err := g.scanUnionStructPattern(p, expect); handled || err != nil {
		return err
	}
	layout, err := g.structPatternLayout(p, expect)
	if err != nil {
		return err
	}
	if layout == nil && p.StructType != nil {
		// In this instance of a generic function the clause never matches
		// (`case IntBox { v }` on a `Box T`); its body still has its types.
		layout = g.namedStruct(p.StructType.Name)
	}
	if layout == nil && len(ast.PatternNames(p)) == 0 && p.StructType != nil && structTemplates[p.StructType.Name] != nil {
		return nil // `case Box =>`: never matches here, and its body needs no types
	}
	if layout == nil {
		return g.fail(p, "struct pattern does not match the subject")
	}
	fields, err := g.structPatternFields(p, layout)
	if err != nil {
		return err
	}
	g.patBind[p] = g.allocSlot(valType{kind: kindStruct, class: layout.className})
	for _, field := range fields {
		if err := g.scanPattern(field.pattern, field.decl.typ); err != nil {
			return err
		}
		if field.whole != nil {
			if err := g.scanPattern(field.whole, field.decl.typ); err != nil {
				return err
			}
		}
	}
	return nil
}

// emitStructPatternFields tests and binds the fields of the struct in slot.
func (g *gen) emitStructPatternFields(p *ast.StructPattern, slot binding, next string) error {
	layout := g.layoutByClass(slot.typ.class)
	fields, err := g.structPatternFields(p, layout)
	if err != nil {
		return err
	}
	for _, field := range fields {
		load := func() {
			g.load(slot.slot, slot.typ)
			g.getStructField(layout.className, field.decl.name, field.decl.typ)
		}
		if err := g.emitPatternOn(field.pattern, field.decl.typ, next, load); err != nil {
			return err
		}
		if field.whole != nil {
			if err := g.emitPatternOn(field.whole, field.decl.typ, next, load); err != nil {
				return err
			}
		}
	}
	return nil
}
