package driver

import "able/interpreter-go/pkg/ast"

// HomeImplementation reports an implementation its package declares at home
// (§13.5): the package also declares the interface, or a struct, union or
// interface that the target names. `impl Display for Box Money` is at home with
// Box and with Money; a blanket `impl Show for T` only with Show. Modules use a
// home implementation without importing its package.
func HomeImplementation(module *ast.Module, definition *ast.ImplementationDefinition) bool {
	if module == nil || definition == nil {
		return false
	}
	declared := map[string]bool{}
	aliases := map[string]*ast.TypeAliasDefinition{}
	for _, statement := range module.Body {
		switch def := statement.(type) {
		case *ast.StructDefinition:
			if def != nil && def.ID != nil {
				declared[def.ID.Name] = true
			}
		case *ast.UnionDefinition:
			if def != nil && def.ID != nil {
				declared[def.ID.Name] = true
			}
		case *ast.InterfaceDefinition:
			if def != nil && def.ID != nil {
				declared[def.ID.Name] = true
			}
		case *ast.TypeAliasDefinition:
			if def != nil && def.ID != nil {
				aliases[def.ID.Name] = def
			}
		}
	}
	if definition.InterfaceName != nil && declared[definition.InterfaceName.Name] {
		return true
	}
	return namesDeclared(definition.TargetType, genericNames(definition.GenericParams), declared, aliases, map[string]bool{})
}

func genericNames(params []*ast.GenericParameter) map[string]bool {
	names := map[string]bool{}
	for _, param := range params {
		if param != nil && param.Name != nil {
			names[param.Name.Name] = true
		}
	}
	return names
}

// namesDeclared reports a type expression that names a declared type, directly
// or through the module's own aliases (§4.7: an alias is its target).
func namesDeclared(expr ast.TypeExpression, bound, declared map[string]bool, aliases map[string]*ast.TypeAliasDefinition, seen map[string]bool) bool {
	if expr == nil {
		return false
	}
	found := false
	ast.Walk(expr, func(node ast.Node) bool {
		if found {
			return false
		}
		simple, ok := node.(*ast.SimpleTypeExpression)
		if !ok || simple.Name == nil || bound[simple.Name.Name] {
			return true
		}
		name := simple.Name.Name
		if declared[name] {
			found = true
		} else if alias := aliases[name]; alias != nil && !seen[name] {
			seen[name] = true
			found = namesDeclared(alias.TargetType, genericNames(alias.GenericParams), declared, aliases, seen)
		}
		return !found
	})
	return found
}
