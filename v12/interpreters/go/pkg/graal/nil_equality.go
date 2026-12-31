package graal

import (
	"errors"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// rejectNilEqualities refuses `impl PartialEq nil for X` and bounds that ask
// for it, also in code that is not checked (spec 14.1.5).
func rejectNilEqualities(filename string, module *ast.Module, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	isNil := func(expr ast.TypeExpression) bool {
		name, ok := typeNameOf(expr)
		if !ok || name == "nil" {
			return ok
		}
		typ, found, err := resolveAlias(name, structs, ifaces, nil)
		return found && err == nil && typ.kind == kindNil
	}
	found := typechecker.NilEqualities(module, func(expr ast.TypeExpression) bool {
		if applied, ok := expr.(*ast.GenericTypeExpression); ok {
			name, _ := typeNameOf(applied.Base)
			iface := ifaceNamed(name, ifaces, structs)
			return len(applied.Arguments) == 1 && iface != nil && iface.name == "PartialEq" && isNil(applied.Arguments[0])
		}
		name, _ := typeNameOf(expr)
		iface := ifaceNamed(name, ifaces, structs)
		return iface != nil && iface.name == "PartialEq" && len(iface.args) == 1 && iface.args[0].kind == kindNil
	})
	if len(found) == 0 {
		return nil
	}
	return placeError(filename, found[0].Node, errors.New(found[0].Message))
}
