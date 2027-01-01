package typechecker

import "able/interpreter-go/pkg/ast"

// integerRangeStruct reports the kernel's private struct for ranges of other
// integers than i32. Messages call it Range, as programs do.
func integerRangeStruct(def StructType) bool {
	return def.StructName == "IntegerRange" && def.Fields["inclusive"] != nil && def.Fields["step"] != nil
}

func structLabel(def StructType) string {
	if integerRangeStruct(def) {
		return "Range"
	}
	return def.StructName
}

// withoutRepeatedRangeDiagnostics drops what the check of the i32 copy of a
// `methods Range T` or `impl I for Range T` repeats: any problem at a place
// where the declaration itself has one.
func (c *Checker) withoutRepeatedRangeDiagnostics(module *ast.Module, diagnostics []Diagnostic) []Diagnostic {
	if len(diagnostics) < 2 {
		return diagnostics
	}
	copies := map[ast.Node]bool{}
	note := func(root ast.Node) {
		ast.Walk(root, func(node ast.Node) bool { copies[node] = true; return true })
	}
	for _, stmt := range module.Body {
		switch stmt := stmt.(type) {
		case *ast.MethodsDefinition:
			if stmt.I32Range {
				note(stmt)
			}
		case *ast.ImplementationDefinition:
			if stmt.I32Range {
				note(stmt)
			}
		}
	}
	if len(copies) == 0 {
		return diagnostics
	}
	type place struct {
		file string
		span ast.Span
	}
	at := func(node ast.Node) place { return place{c.nodeOrigins[node], node.Span()} }
	reported := map[place]bool{}
	for _, diagnostic := range diagnostics {
		if diagnostic.Node != nil && !copies[diagnostic.Node] {
			reported[at(diagnostic.Node)] = true
		}
	}
	var kept []Diagnostic
	for _, diagnostic := range diagnostics {
		if diagnostic.Node == nil || !copies[diagnostic.Node] || !reported[at(diagnostic.Node)] {
			kept = append(kept, diagnostic)
		}
	}
	return kept
}

// withoutRangeElementBounds drops, for a method of a `Range T` where T is a
// type parameter, the bounds on T that char and every integer type meet: T is one.
func (c *Checker) withoutRangeElementBounds(object Type, method FunctionType) FunctionType {
	ranged, ok := normalizeSpecialType(object).(RangeType)
	if !ok || len(method.Obligations) == 0 {
		return method
	}
	element, ok := normalizeSpecialType(ranged.Element).(TypeParameterType)
	if !ok {
		return method
	}
	var kept []ConstraintObligation
	for _, obligation := range method.Obligations {
		if subject, ok := obligation.Subject.(TypeParameterType); ok && subject.ParameterName == element.ParameterName && c.rangeElementsMeet(obligation.Constraint) {
			continue
		}
		kept = append(kept, obligation)
	}
	method.Obligations = kept
	return method
}

func (c *Checker) rangeElementsMeet(constraint Type) bool {
	resolved := c.resolveConstraintInterfaceType(constraint)
	if resolved.err != "" {
		return false
	}
	if ok, _ := c.typeProvesBound(PrimitiveType{Kind: PrimitiveChar}, resolved.iface, resolved.args); !ok {
		return false
	}
	for _, name := range []string{"i8", "i16", "i32", "i64", "i128", "u8", "u16", "u32", "u64", "u128"} {
		if ok, _ := c.typeProvesBound(IntegerType{Suffix: name}, resolved.iface, resolved.args); !ok {
			return false
		}
	}
	return true
}
