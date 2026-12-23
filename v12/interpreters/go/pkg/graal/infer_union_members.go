package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// A concrete alternative can constrain a nominal union argument. A fixed
// alternative supplies no type arguments; later operands/results must do so.
// A partially applied constructor has already fixed the leading ones (prefix).
func bindGenericUnionMember(arguments []ast.TypeExpression, template *unionTemplate, prefix []valType, got valType, bound map[string]valType, params map[string]bool, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) error {
	if len(prefix)+len(arguments) != len(template.params) {
		return fmt.Errorf("union %s expects %d type arguments", template.name, len(template.params))
	}
	key := fmt.Sprintf("union-pattern:%p:%s", template, typeKey(got))
	if aliasResolving[key] {
		return fmt.Errorf("recursive union argument inference for %s needs concrete arguments", template.name)
	}
	aliasResolving[key] = true
	defer delete(aliasResolving, key)
	previous := currentTypes()
	localStructs, localIfaces := structs, ifaces
	if template.home != nil {
		template.home.types.activate()
		activeGlobals = previous.globals
		localStructs, localIfaces = template.home.structs, template.home.ifaces
	}
	local := map[string]valType{}
	parameters := map[string]bool{}
	for _, name := range template.params {
		parameters[name] = true
	}
	for i, typ := range prefix {
		local[template.params[i]] = typ
	}
	pattern := ast.NewUnionTypeExpression(template.variants)
	err := bindUnionTypePattern(pattern, got, local, parameters, localStructs, localIfaces, nil)
	previous.activate()
	if err != nil {
		return err
	}
	for i, name := range template.params[len(prefix):] {
		if argument, found := local[name]; found {
			if err := bindTypeExpr(arguments[i], argument, bound, params, structs, ifaces, subst); err != nil {
				return err
			}
		}
	}
	return nil
}
