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
	var diagnostics []Diagnostic
	for _, field := range def.DerivedFields {
		typ := c.resolveTypeReference(field.Type)
		var args []Type
		if len(def.InterfaceArgs) != 0 {
			args = []Type{typ}
		}
		if c.derivedFieldImplements(typ, spec.Interface, args) {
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
	ok, _ := c.typeImplementsInterface(typ, iface, args)
	return ok
}
