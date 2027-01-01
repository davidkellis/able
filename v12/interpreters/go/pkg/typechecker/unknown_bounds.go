package typechecker

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// unknownBounds reports the bounds of a module's definitions that name no
// type, used or not. Bounds that an earlier diagnostic names are left out.
func (c *Checker) unknownBounds(module *ast.Module, earlier []Diagnostic) []Diagnostic {
	var diags []Diagnostic
	ast.Walk(module, func(node ast.Node) bool {
		bound, ok := node.(*ast.InterfaceConstraint)
		if !ok {
			return true
		}
		head := bound.InterfaceType
		if applied, generic := head.(*ast.GenericTypeExpression); generic {
			head = applied.Base
		}
		simple, ok := head.(*ast.SimpleTypeExpression)
		if !ok || simple.Name == nil || simple.Name.Name == "" {
			return true
		}
		name := simple.Name.Name
		if _, known := lookupTypeNameIn(c.global, name); known {
			return true
		}
		text := fmt.Sprintf("unknown interface '%s'", name)
		for _, diag := range earlier {
			if strings.Contains(diag.Message, text) {
				return true
			}
		}
		diags = append(diags, Diagnostic{Message: "typechecker: bound references " + text + similarInterfaceNote(c.global, name), Node: simple.Name})
		return true
	})
	return diags
}
