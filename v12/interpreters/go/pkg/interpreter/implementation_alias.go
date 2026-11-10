package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// Implementation headers obey the same transparent alias expansion as other
// type positions. Keep unbound implementation parameters as source type names.
func (i *Interpreter) implementationInterfaceAlias(def *ast.ImplementationDefinition, env *runtime.Environment) (string, []ast.TypeExpression, error) {
	name := def.InterfaceName.Name
	// Existing interface values (including prelude aliases) already carry the
	// identity used by constraints and dispatch. Expand only unresolved aliases.
	if canonical := canonicalTypeName(env, name); i.interfaces[canonical] != nil {
		return canonical, def.InterfaceArgs, nil
	}
	if alias := i.typeAliases[name]; alias != nil && len(def.InterfaceArgs) != len(alias.GenericParams) {
		return "", nil, fmt.Errorf("type alias %s expects %d type arguments", name, len(alias.GenericParams))
	}
	var expr ast.TypeExpression = ast.Ty(name)
	if len(def.InterfaceArgs) > 0 {
		expr = ast.Gen(expr, def.InterfaceArgs...)
	}
	expr = canonicalizeTypeExpression(expr, env, i.typeAliases)
	var args []ast.TypeExpression
	if applied, ok := expr.(*ast.GenericTypeExpression); ok {
		expr, args = applied.Base, applied.Arguments
	}
	if simple, ok := expr.(*ast.SimpleTypeExpression); ok && simple.Name != nil {
		return canonicalTypeName(env, simple.Name.Name), args, nil
	}
	return "", nil, fmt.Errorf("implementation alias %s must denote an interface", name)
}
