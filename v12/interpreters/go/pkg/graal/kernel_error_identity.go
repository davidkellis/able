package graal

import (
	"fmt"
	"slices"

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
	return "able/prog/" + name
}

// runtimeErrorMessages gives the message of each error the runtime raises:
// literal text, and `.field` for a field of the error. The runtime classes
// compute the same text without calling the kernel's source bodies.
var runtimeErrorMessages = map[string][]string{
	"DivisionByZeroError":  {"division by zero"},
	"IndexError":           {"index ", ".index", " out of bounds for length ", ".length"},
	"MatchError":           {".message"},
	"OverflowError":        {".operation"},
	"ParseError":           {".message"},
	"RangeError":           {".message"},
	"ShiftOutOfRangeError": {"shift ", ".shift", " out of range"},
	"UnwrapError":          {"unwrapped nil"},
}

func canonicalRuntimeErrorProvider(name string, module *ast.Module) bool {
	want := runtimeErrorMessages[name]
	if want == nil {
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
			switch fn.ID.Name {
			case "cause":
				_, cause = value.(*ast.NilLiteral)
			case "message":
				got, ok := errorMessageParts(value, selfParameterName(fn.Params[0]))
				message = ok && slices.Equal(got, want)
			}
		}
		if message && cause {
			return true
		}
	}
	return false
}

func selfParameterName(param *ast.FunctionParameter) string {
	switch pattern := param.Name.(type) {
	case *ast.Identifier:
		return pattern.Name
	case *ast.TypedPattern:
		if id, ok := pattern.Pattern.(*ast.Identifier); ok {
			return id.Name
		}
	}
	return ""
}

// errorMessageParts reads a message body in the notation of
// runtimeErrorMessages; other expressions have none.
func errorMessageParts(value ast.Node, self string) ([]string, bool) {
	switch node := value.(type) {
	case *ast.StringLiteral:
		return []string{node.Value}, true
	case *ast.MemberAccessExpression:
		owner, ok := node.Object.(*ast.Identifier)
		field, named := node.Member.(*ast.Identifier)
		if !ok || !named || node.Safe || owner.Name != self {
			return nil, false
		}
		return []string{"." + field.Name}, true
	case *ast.StringInterpolation:
		var parts []string
		for _, part := range node.Parts {
			if literal, ok := part.(*ast.StringLiteral); ok && literal.Value == "" {
				continue
			}
			more, ok := errorMessageParts(part, self)
			if !ok {
				return nil, false
			}
			parts = append(parts, more...)
		}
		return parts, true
	}
	return nil, false
}

// languageErrorLayout is the class the language raises for one of the
// standard errors, whatever the name means in the current package.
func (g *gen) languageErrorLayout(name string) *structLayout {
	if layout := allStructs["able/prog/"+name]; layout != nil {
		return layout
	}
	return g.structs[name]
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
	} else if ambientRuntimeErrorFields(layout) {
		return nil
	}
	return fmt.Errorf("canonical %s does not match its language runtime boundary", layout.name)
}

// ambientRuntimeErrorFields checks a declaration against the fields the
// runtime fills in.
func ambientRuntimeErrorFields(layout *structLayout) bool {
	for _, builtin := range builtinErrorLayouts() {
		if builtin.className != layout.className {
			continue
		}
		if len(builtin.fields) != len(layout.fields) {
			return false
		}
		for i, field := range builtin.fields {
			if layout.fields[i].name != field.name || !layout.fields[i].typ.same(field.typ) {
				return false
			}
		}
		return true
	}
	return false
}

func preferredRuntimeErrorLayout(layout *structLayout) *structLayout {
	if canonical := allStructs[layout.className]; canonical != nil && canonical.runtimeErrorBoundary {
		return canonical
	}
	return layout
}
