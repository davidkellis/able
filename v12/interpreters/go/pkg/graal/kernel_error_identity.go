package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Bounds/range operations construct these language errors in generated
// helpers. The canonical declarations describe those same types, not a second
// nominal family. User packages with matching short names remain unrelated.
func canonicalRuntimeErrorClass(full, name string, module *ast.Module) string {
	if class := canonicalSyncErrorClass(full, name, module); class != "" {
		return class
	}
	if full != "able.kernel" && full != "able.core.errors" {
		return ""
	}
	if name == "Span" {
		return parseSpanClass
	}
	// Reuse the language-owned class only for the canonical provider's exact
	// implementation. Arbitrary source bodies retain ordinary nominal lowering.
	if !canonicalRuntimeErrorProvider(name, module) {
		return ""
	}
	switch name {
	case "IndexError":
		return indexErrorClass
	case "RangeError":
		return rangeErrorClass
	case "ParseError":
		return parseErrorClass
	case "MatchError":
		return matchErrorClass
	}
	return ""
}

func canonicalRuntimeErrorProvider(name string, module *ast.Module) bool {
	if name != "IndexError" && name != "RangeError" && name != "ParseError" && name != "MatchError" {
		return false
	}
	for _, statement := range module.Body {
		impl, ok := statement.(*ast.ImplementationDefinition)
		if !ok || impl.InterfaceName == nil || impl.InterfaceName.Name != "Error" {
			continue
		}
		target, ok := typeNameOf(impl.TargetType)
		if !ok || target != name || len(impl.Definitions) != 2 {
			continue
		}
		message, cause := false, false
		for _, fn := range impl.Definitions {
			if fn == nil || fn.ID == nil || fn.Body == nil || len(fn.Params) != 1 || len(fn.Body.Body) != 1 {
				continue
			}
			value := fn.Body.Body[0]
			if returned, ok := value.(*ast.ReturnStatement); ok {
				value = returned.Argument
			}
			if fn.ID.Name == "cause" {
				_, cause = value.(*ast.NilLiteral)
				continue
			}
			if fn.ID.Name != "message" {
				continue
			}
			self := ""
			switch param := fn.Params[0].Name.(type) {
			case *ast.Identifier:
				self = param.Name
			case *ast.TypedPattern:
				if id, ok := param.Pattern.(*ast.Identifier); ok {
					self = id.Name
				}
			}
			member := func(value ast.Node, field string) bool {
				access, ok := value.(*ast.MemberAccessExpression)
				if !ok || access.Safe {
					return false
				}
				owner, ok := access.Object.(*ast.Identifier)
				id, named := access.Member.(*ast.Identifier)
				return ok && named && owner.Name == self && id.Name == field
			}
			if name == "RangeError" || name == "ParseError" || name == "MatchError" {
				message = member(value, "message")
				continue
			}
			text, ok := value.(*ast.StringInterpolation)
			if !ok {
				continue
			}
			var parts []ast.Expression
			for _, part := range text.Parts {
				if literal, ok := part.(*ast.StringLiteral); ok && literal.Value == "" {
					continue
				}
				parts = append(parts, part)
			}
			if len(parts) != 4 {
				continue
			}
			prefix, prefixOK := parts[0].(*ast.StringLiteral)
			middle, middleOK := parts[2].(*ast.StringLiteral)
			message = prefixOK && middleOK && prefix.Value == "index " && middle.Value == " out of bounds for length " && member(parts[1], "index") && member(parts[3], "length")
		}
		if message && cause {
			return true
		}
	}
	return false
}

func validateRuntimeErrorBoundary(layout *structLayout) error {
	if !layout.runtimeErrorBoundary {
		return nil
	}
	if layout.className == parseSpanClass || layout.className == parseErrorClass {
		return validateParseErrorBoundary(layout)
	}
	if _, ok := canonicalSyncMessage(layout.className); ok {
		if len(layout.fields) == 0 {
			return nil
		}
		return fmt.Errorf("canonical %s must be an empty named struct", layout.name)
	}
	if layout.className == indexErrorClass {
		if len(layout.fields) == 2 {
			fields := map[string]structField{}
			for _, field := range layout.fields {
				if field.typ.kind != kindLong || field.typ.bits() != 64 || field.typ.character {
					return fmt.Errorf("canonical IndexError fields must use 64-bit integer carriers")
				}
				fields[field.name] = field
			}
			index, indexOK := fields["index"]
			length, lengthOK := fields["length"]
			if indexOK && lengthOK {
				// Named field declaration order is not semantic. Keep the shared
				// runtime ABI deterministic across equivalent canonical providers.
				layout.fields = []structField{index, length}
				return nil
			}
		}
	} else if (layout.className == rangeErrorClass || layout.className == matchErrorClass) && len(layout.fields) == 1 && layout.fields[0].name == "message" && layout.fields[0].typ.kind == kindString {
		return nil
	}
	return fmt.Errorf("canonical %s does not match its language runtime boundary", layout.name)
}

func preferredRuntimeErrorLayout(layout *structLayout) *structLayout {
	if canonical := allStructs[layout.className]; canonical != nil && canonical.runtimeErrorBoundary {
		return canonical
	}
	return layout
}
