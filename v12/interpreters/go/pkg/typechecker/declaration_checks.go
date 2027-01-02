package typechecker

import (
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// declarationDiagnostics reports the declarations of a module that are wrong
// by themselves, whether or not anything uses them.
func (c *Checker) declarationDiagnostics(module *ast.Module) []Diagnostic {
	diags := aliasTerminationDiagnostics(module)
	for _, stmt := range module.Body {
		var params []*ast.GenericParameter
		var types []ast.TypeExpression
		switch def := stmt.(type) {
		case *ast.StructDefinition:
			params = def.GenericParams
			for _, field := range def.Fields {
				if field != nil {
					types = append(types, field.FieldType)
				}
			}
			diags = append(diags, duplicateFieldDiagnostics(def)...)
		case *ast.UnionDefinition:
			params, types = def.GenericParams, def.Variants
		case *ast.TypeAliasDefinition:
			params, types = def.GenericParams, []ast.TypeExpression{def.TargetType}
		}
		scope := map[string]Type{}
		for _, param := range params {
			if param != nil && param.Name != nil && param.Places == 0 {
				scope[param.Name.Name] = TypeParameterType{ParameterName: param.Name.Name}
			}
		}
		for _, typ := range types {
			if node := appliedOrdinaryTypeParameter(typ, scope); node != nil {
				diags = append(diags, unsupportedHigherKindedParameterDiagnostic(node))
			}
		}
	}
	return append(diags, c.duplicateImplementationDiagnostics()...)
}

// duplicateFieldDiagnostics: every named field has a unique name (§4.5.2).
func duplicateFieldDiagnostics(def *ast.StructDefinition) []Diagnostic {
	var diags []Diagnostic
	seen := map[string]bool{}
	for _, field := range def.Fields {
		if field == nil || field.Name == nil || def.ID == nil {
			continue
		}
		name := field.Name.Name
		if seen[name] {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: struct '%s' declares field '%s' more than once", def.ID.Name, name),
				Node:    field,
			})
		}
		seen[name] = true
	}
	return diags
}

// aliasTerminationDiagnostics rejects aliases whose expansion returns to
// themselves (§4.7.5). Structs, unions and interfaces are not expanded, so a
// cycle through one terminates.
func aliasTerminationDiagnostics(module *ast.Module) []Diagnostic {
	mentions := map[string][]string{}
	var order []*ast.TypeAliasDefinition
	for _, stmt := range module.Body {
		def, ok := stmt.(*ast.TypeAliasDefinition)
		if !ok || def.ID == nil || def.TargetType == nil {
			continue
		}
		params := collectGenericParamNamesFromAST(def.GenericParams)
		order = append(order, def)
		ast.Walk(def.TargetType, func(node ast.Node) bool {
			if simple, ok := node.(*ast.SimpleTypeExpression); ok && simple.Name != nil && !params[simple.Name.Name] {
				mentions[def.ID.Name] = append(mentions[def.ID.Name], simple.Name.Name)
			}
			return true
		})
	}
	var diags []Diagnostic
	for _, def := range order {
		seen := map[string]bool{}
		var reaches func(string) bool
		reaches = func(name string) bool {
			for _, next := range mentions[name] {
				if next == def.ID.Name {
					return true
				}
				if !seen[next] {
					seen[next] = true
					if reaches(next) {
						return true
					}
				}
			}
			return false
		}
		if reaches(def.ID.Name) {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: Type alias expansion does not terminate: '%s' refers to itself", def.ID.Name),
				Node:    def,
			})
		}
	}
	return diags
}

func collectGenericParamNamesFromAST(params []*ast.GenericParameter) map[string]bool {
	names := map[string]bool{}
	for _, param := range params {
		if param != nil && param.Name != nil {
			names[param.Name.Name] = true
		}
	}
	return names
}

// duplicateImplementationDiagnostics rejects a second unnamed implementation
// of one interface for one target (§4.7.2, §10.2.6). Implementations that
// differ in their constraints are ordered by specificity instead (§10.2.5).
func (c *Checker) duplicateImplementationDiagnostics() []Diagnostic {
	var diags []Diagnostic
	seen := map[string]*ast.ImplementationDefinition{}
	for _, spec := range c.implementations {
		if spec.ImplName != "" || spec.Definition == nil || spec.Package != "" || spec.InterfaceName == "" ||
			spec.Target == nil || containsUnknownType(spec.Target) && !typeConstructorSpec(spec) {
			continue
		}
		key := c.implementationKey(spec)
		previous, duplicate := seen[key]
		if !duplicate {
			seen[key] = spec.Definition
			continue
		}
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: duplicate implementation of %s for %s (previous implementation at %s)",
				spec.InterfaceName, describeImplTarget(c, spec), formatNodeLocation(previous, c.nodeOrigins)),
			Node: spec.Definition,
		})
	}
	return diags
}

func typeConstructorSpec(spec ImplementationSpec) bool {
	return interfaceConstructorArity(spec.Interface) > 0
}

// implementationKey is the same for two headers that differ only in the names
// of their type parameters, in aliases and in the order of constraints. The
// written names are part of it: types of two packages can share a type name.
func (c *Checker) implementationKey(spec ImplementationSpec) string {
	names := map[string]string{}
	rename := map[string]Type{}
	number := func(t Type) {
		for _, name := range typeParameterNames(t) {
			if _, done := names[name]; !done {
				names[name] = fmt.Sprintf("$%d", len(names))
				rename[name] = TypeParameterType{ParameterName: names[name]}
			}
		}
	}
	number(spec.Target)
	for _, arg := range spec.InterfaceArgs {
		number(arg)
	}
	label := func(t Type) string { return typeName(substituteType(t, rename)) }
	parts := []string{spec.InterfaceName, label(spec.Target)}
	for _, arg := range spec.InterfaceArgs {
		parts = append(parts, label(arg))
	}
	written := map[string]ast.TypeExpression{}
	for name, renamed := range names {
		written[name] = ast.Ty(renamed)
	}
	expanded := c.expandTypeAliasesForLabel(spec.Definition.TargetType, map[string]struct{}{})
	parts = append(parts, formatTypeExpressionNode(substituteTypeExpressionForLabel(expanded, written)))

	bounds := map[string]bool{}
	for _, param := range spec.TypeParams {
		for _, constraint := range param.Constraints {
			bounds[label(TypeParameterType{ParameterName: param.Name})+": "+label(constraint)] = true
		}
	}
	for _, where := range spec.Where {
		subject := where.Subject
		if subject == nil {
			subject = TypeParameterType{ParameterName: where.TypeParam}
		}
		for _, constraint := range where.Constraints {
			bounds[label(subject)+": "+label(constraint)] = true
		}
	}
	sorted := make([]string, 0, len(bounds))
	for bound := range bounds {
		sorted = append(sorted, bound)
	}
	sort.Strings(sorted)
	return strings.Join(append(parts, sorted...), "\n")
}
