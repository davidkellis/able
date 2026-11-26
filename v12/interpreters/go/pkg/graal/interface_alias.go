package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func implementationInterfaceType(impl *ast.ImplementationDefinition) ast.TypeExpression {
	var expression ast.TypeExpression = ast.Ty(impl.InterfaceName.Name)
	if len(impl.InterfaceArgs) > 0 {
		expression = ast.NewGenericTypeExpression(expression, impl.InterfaceArgs)
	}
	return expression
}

// Keep generic alias applications intact until the implementation's parameters
// are concrete. The ordinary alias resolver owns substitution, scope and bounds.
func implementationAliasInterface(impl *ast.ImplementationDefinition, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (*ifaceLayout, error) {
	typ, err := resolveTypeEnv(implementationInterfaceType(impl), structs, ifaces, subst)
	if err != nil {
		return nil, err
	}
	if typ.kind == kindInterface {
		iface, err := interfaceValueLayout(typ, structs, ifaces)
		if err != nil {
			return nil, err
		}
		if iface != nil {
			return iface, nil
		}
	}
	return nil, fmt.Errorf("implementation alias %s must denote an interface", impl.InterfaceName.Name)
}
