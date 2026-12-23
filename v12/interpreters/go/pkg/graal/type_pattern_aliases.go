package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Match an alias in its declaration scope, then bind the caller's arguments.
// Separate maps prevent an alias parameter from capturing a header parameter
// with the same spelling.
func bindAliasPattern(expr ast.TypeExpression, got valType, bound map[string]valType, params map[string]bool, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (bool, error) {
	if simple, ok := expr.(*ast.SimpleTypeExpression); ok && simple.Name != nil && !params[simple.Name.Name] {
		name := simple.Name.Name
		if target := typeAliases[name]; target != nil {
			previous := currentTypes()
			defer previous.activate()
			if home := aliasHomes[name]; home != nil {
				home.types.activate()
				activeGlobals = previous.globals
				structs, ifaces = home.structs, home.ifaces
			}
			if aliasResolving[name] {
				return true, aliasCycleError(name)
			}
			aliasResolving[name] = true
			defer delete(aliasResolving, name)
			return true, bindTypeExpr(target, got, bound, params, structs, ifaces, subst)
		}
	}
	applied, ok := expr.(*ast.GenericTypeExpression)
	if !ok {
		return false, nil
	}
	name, ok := typeNameOf(applied.Base)
	if !ok || structTemplates[name] != nil || ifaces[name] != nil || unionTemplates[name] != nil {
		return false, nil
	}
	template := aliasTemplates[name]
	if template == nil {
		return false, nil
	}
	if len(applied.Arguments) != len(template.params) {
		return true, fmt.Errorf("type %s expects %d type arguments", name, len(template.params))
	}
	key := fmt.Sprintf("alias:%p", template)
	if aliasResolving[key] {
		return true, aliasCycleError(name)
	}
	aliasResolving[key] = true
	defer delete(aliasResolving, key)
	previous := currentTypes()
	local := map[string]valType{}
	locals := map[string]bool{}
	for _, param := range template.params {
		locals[param] = true
	}
	if template.home != nil {
		template.home.types.activate()
		activeGlobals = previous.globals
	}
	localStructs, localIfaces := structs, ifaces
	if template.home != nil {
		localStructs, localIfaces = template.home.structs, template.home.ifaces
	}
	err := bindTypeExpr(template.target, got, local, locals, localStructs, localIfaces, nil)
	previous.activate()
	delete(aliasResolving, key)
	if err != nil {
		return true, err
	}
	for i, param := range template.params {
		actual, ok := local[param]
		if !ok {
			// A fixed alternative (e.g. nil in Maybe T) supplies no evidence
			// for this parameter. Later arguments may still bind it; the
			// completed signature validates alias bounds and compatibility.
			continue
		}
		if err := bindTypeExpr(applied.Arguments[i], actual, bound, params, structs, ifaces, subst); err != nil {
			return true, err
		}
	}
	return true, nil
}

func bindExactTypePattern(expr ast.TypeExpression, got valType, bound map[string]valType, params map[string]bool, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	if err := bindTypeExpr(expr, got, bound, params, structs, ifaces, nil); err != nil {
		return err
	}
	expected, err := resolveTypeEnv(expr, structs, ifaces, bound)
	if err != nil {
		return err
	}
	if !expected.same(got) {
		return fmt.Errorf("type pattern does not match %s", got.descriptor())
	}
	return nil
}

func aliasCycleError(name string) error {
	name = name[strings.LastIndex(name, ":")+1:] // without its module
	return fmt.Errorf("type alias expansion does not terminate: %s refers to itself (spec 4.7.5)", name)
}
