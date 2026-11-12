package graal

import "able/interpreter-go/pkg/ast"

// Resolve contract names at their declaration, then check the concrete arguments
// using the caller's visible implementations and any already captured evidence.
func declarationArgumentConstraints(home *pkgScope, names []string, parameters []*ast.GenericParameter, where []*ast.WhereClauseConstraint, args []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	constraints, err := declarationConstraints(home, names, parameters, where, args, structs, ifaces)
	if err != nil {
		return err
	}
	bound := map[string]valType{}
	for i, name := range names {
		bound[name] = args[i]
	}
	return ownerBoundError(bound, valType{}, constraints, structs)
}

func declarationConstraints(home *pkgScope, names []string, parameters []*ast.GenericParameter, where []*ast.WhereClauseConstraint, args []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (map[string][]string, error) {
	constraints := map[string][]string{}
	resolve := func() error {
		previous := currentTypes()
		defer previous.activate()
		localStructs, localIfaces := structs, ifaces
		if home != nil {
			home.types.activate()
			localStructs, localIfaces = home.structs, home.ifaces
		}
		bound := map[string]valType{}
		for i, name := range names {
			bound[name] = args[i]
		}
		for _, param := range parameters {
			if param == nil {
				continue
			}
			for _, constraint := range param.Constraints {
				if constraint == nil || constraint.InterfaceType == nil {
					continue
				}
				class, err := constraintClass(constraint, localStructs, localIfaces, bound)
				if err != nil {
					return err
				}
				constraints[param.Name.Name] = append(constraints[param.Name.Name], class)
			}
		}
		return addWhereConstraints(where, names, constraints, localStructs, localIfaces, bound)
	}
	if err := resolve(); err != nil {
		return nil, err
	}
	return constraints, nil
}

func interfaceArgumentDictionaries(template *ifaceLayout, args []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) ([]valType, error) {
	constraints, err := declarationConstraints(template.home, template.typeParams, template.paramNodes, template.where, args, structs, ifaces)
	if err != nil {
		return nil, err
	}
	result := append([]valType(nil), args...)
	for i, name := range template.typeParams {
		result[i], err = bindConstraintDictionaries(result[i], constraints[name], structs, ifaces)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}
