package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/shadow"
)

func (c *Checker) checkDerivedFields(spec *ImplementationSpec) []Diagnostic {
	def := spec.Definition
	if len(def.DerivedFields) == 0 || spec.Interface.InterfaceName == "" {
		return nil
	}
	if def.DerivedBounds != nil {
		return c.checkRuleFields(def)
	}
	var diagnostics []Diagnostic
	for _, field := range def.DerivedFields {
		typ := c.resolveTypeReference(field.Type)
		var args []Type
		if len(def.InterfaceArgs) != 0 {
			args = []Type{typ}
		}
		if isUnknownType(typ) || c.derivedFieldImplements(typ, spec.Interface, args) {
			continue
		}
		label := derivedFieldLabel(field, typ)
		name := def.InterfaceName.Name
		diagnostics = append(diagnostics, Diagnostic{
			Message: fmt.Sprintf("typechecker: cannot derive %s for %s: %s does not implement %s", name, ast.TypeLabel(def.TargetType), label, name),
			Node:    def,
		})
	}
	return diagnostics
}

func derivedFieldLabel(field ast.DerivedField, typ Type) string {
	if field.Name == "" {
		return "member " + typeName(typ)
	}
	return fmt.Sprintf("field '%s' of type %s", field.Name, typeName(typ))
}

// checkRuleFields checks that every field has what a derive rule needs, and
// that the members of a union can be told apart.
func (c *Checker) checkRuleFields(def *ast.ImplementationDefinition) []Diagnostic {
	var diagnostics []Diagnostic
	for _, bound := range def.DerivedBounds {
		iface, args, ok := interfaceFromType(c.resolveTypeReference(bound))
		if !ok {
			return []Diagnostic{{Message: fmt.Sprintf("typechecker: the derive rule of %s asks its fields for %s, which is not an interface", def.InterfaceName.Name, ast.TypeLabel(bound)), Node: def}}
		}
		for _, field := range def.DerivedFields {
			typ := c.resolveTypeReference(field.Type)
			if isUnknownType(typ) || c.derivedFieldImplements(typ, iface, args) { // an unknown name is reported
				continue
			}
			diagnostics = append(diagnostics, Diagnostic{
				Message: fmt.Sprintf("typechecker: cannot derive %s for %s: %s does not implement %s", def.InterfaceName.Name, ast.TypeLabel(def.TargetType), derivedFieldLabel(field, typ), ast.TypeLabel(bound)),
				Node:    def,
			})
		}
	}
	for _, single := range def.DerivedSingle {
		bound := single.Type
		iface, args, ok := interfaceFromType(c.resolveTypeReference(bound))
		if !ok {
			return []Diagnostic{{Message: fmt.Sprintf("typechecker: the derive rule of %s asks its members for %s, which is not an interface", def.InterfaceName.Name, ast.TypeLabel(bound)), Node: def}}
		}
		first := single.Name
		for _, field := range def.DerivedFields {
			typ := c.resolveTypeReference(field.Type)
			if isUnknownType(typ) || !c.derivedFieldImplements(typ, iface, args) {
				continue
			}
			if first == "" {
				first = typeName(typ)
				continue
			}
			diagnostics = append(diagnostics, Diagnostic{
				Message: fmt.Sprintf("typechecker: cannot derive %s for %s: members %s and %s would look the same, both a %s: put %s in a struct of its own, such as `struct Other { value: %s }`", def.InterfaceName.Name, ast.TypeLabel(def.TargetType), first, typeName(typ), shadow.SourceName(ast.TypeLabel(bound)), typeName(typ), typeName(typ)),
				Node:    def,
			})
			break
		}
	}
	return diagnostics
}

func (c *Checker) derivedFieldImplements(typ Type, iface InterfaceType, args []Type) bool {
	if param, ok := typ.(TypeParameterType); ok {
		for _, bound := range c.typeParamConstraints(param.ParameterName) {
			if have, haveArgs, ok := interfaceFromType(bound); ok {
				if have.InterfaceName == iface.InterfaceName && interfaceArgsEquivalent(haveArgs, args) ||
					baseInterfacesInclude(have, haveArgs, param, iface, args, 0) {
					return true
				}
			}
		}
		return false
	}
	ok, _ := c.typeProvesBound(typ, iface, args)
	return ok
}

// derivedRuleNote ends a message about code that a derive rule wrote.
func derivedRuleNote(rule string) string {
	return fmt.Sprintf(" (in what the derive rule for %s writes here)", rule)
}
