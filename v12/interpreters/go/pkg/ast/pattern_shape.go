package ast

import (
	"fmt"
	"strings"
)

// PatternShape describes a structural match requirement in a diagnostic.
func PatternShape(pattern Pattern) string {
	switch p := pattern.(type) {
	case *ArrayPattern:
		count := fmt.Sprintf("%d element", len(p.Elements))
		if len(p.Elements) != 1 {
			count += "s"
		}
		if p.RestPattern != nil {
			count = "at least " + count
		}
		return "Array with " + count
	case *StructPattern:
		name := "struct"
		if p.StructType != nil {
			name = p.StructType.Name
		}
		if p.IsPositional {
			return fmt.Sprintf("%s with %d positional fields", name, len(p.Fields))
		}
		var fields []string
		for _, field := range p.Fields {
			if field != nil && field.FieldName != nil {
				fields = append(fields, field.FieldName.Name)
			}
		}
		return name + " {" + strings.Join(fields, ", ") + "}"
	default:
		return "pattern literal"
	}
}
