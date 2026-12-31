package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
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
		label := "member " + typeName(typ)
		if field.Name != "" {
			label = fmt.Sprintf("field '%s' of type %s", field.Name, typeName(typ))
		}
		name := def.InterfaceName.Name
		diagnostics = append(diagnostics, Diagnostic{
			Message: fmt.Sprintf("typechecker: cannot derive %s for %s: %s does not implement %s", name, ast.TypeLabel(def.TargetType), label, name),
			Node:    def,
		})
	}
	return diagnostics
}

// checkRuleFields checks that every field has what a derive rule needs.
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
				Message: fmt.Sprintf("typechecker: cannot derive %s for %s: field '%s' of type %s does not implement %s", def.InterfaceName.Name, ast.TypeLabel(def.TargetType), field.Name, typeName(typ), ast.TypeLabel(bound)),
				Node:    def,
			})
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
