package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// unusedTextMethods warns at a method `to_string(self) -> String` of a type
// without an implementation of Display: the method looks like the type's text,
// which print and string interpolation take from Display (spec 6.6).
func (c *Checker) unusedTextMethods() []Diagnostic {
	var diags []Diagnostic
	for _, spec := range c.methodSets {
		name, ok := textTypeName(spec.Target)
		if !ok || spec.Package != "" || spec.Definition == nil || c.displayed(name) {
			continue
		}
		for _, fn := range spec.Definition.Definitions {
			if fn == nil || fn.ID == nil || fn.ID.Name != "to_string" || spec.TypeQualified["to_string"] {
				continue
			}
			receiver := 1
			if fn.IsMethodShorthand {
				receiver = 0 // written `fn #to_string()`
			}
			if len(fn.Params) != receiver {
				continue
			}
			method := spec.Methods["to_string"]
			for _, overload := range spec.Overloads["to_string"] {
				if overload.Function.Definition == fn {
					method = overload.Function
				}
			}
			if result, ok := method.Return.(PrimitiveType); !ok || result.Kind != PrimitiveString {
				continue
			}
			diags = append(diags, Diagnostic{Severity: SeverityWarning, Node: fn,
				Message: fmt.Sprintf("typechecker: print and ${...} use Display, not this method; write `impl Display for %s`", ast.TypeLabel(spec.Definition.TargetType))})
		}
	}
	return diags
}

func (c *Checker) displayed(name string) bool {
	for _, spec := range c.implementations {
		if target, ok := textTypeName(spec.Target); ok && target == name && spec.ImplName == "" && spec.InterfaceName == "Display" {
			return true
		}
	}
	return false
}

func textTypeName(t Type) (string, bool) {
	switch v := t.(type) {
	case StructType:
		return v.StructName, v.StructName != ""
	case StructInstanceType:
		return v.StructName, v.StructName != ""
	case UnionType:
		return v.UnionName, v.UnionName != ""
	case AliasType:
		return textTypeName(v.Target)
	case AppliedType:
		return textTypeName(v.Base)
	}
	return "", false
}
