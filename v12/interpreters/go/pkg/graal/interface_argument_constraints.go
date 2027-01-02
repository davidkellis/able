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
	if err := appliedDeclarationConstraints(home, names, where, bound, constraints, structs, ifaces); err != nil {
		return err
	}
	return ownerBoundError(bound, valType{}, constraints, structs)
}

// appliedDeclarationConstraints adds the bounds on types made with the
// parameters (`struct Shelf T where Array T: Label`) under the types' names.
func appliedDeclarationConstraints(home *pkgScope, names []string, where []*ast.WhereClauseConstraint, bound map[string]valType, constraints map[string][]string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	_, applied := splitWhere(where, names)
	if len(applied) == 0 {
		return nil
	}
	previous := currentTypes()
	defer previous.activate()
	if home != nil {
		home.types.activate()
		structs, ifaces = home.structs, home.ifaces
	}
	for _, clause := range applied {
		value, err := resolveTypeEnv(clause.TypeParam, structs, ifaces, bound)
		if err != nil {
			return err
		}
		label := ast.TypeLabel(clause.TypeParam)
		bound[label] = value
		for _, constraint := range clause.Constraints {
			class, err := constraintClass(constraint, structs, ifaces, bound)
			if err != nil {
				return err
			}
			constraints[label] = append(constraints[label], class)
		}
	}
	return nil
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
		plain, _ := splitWhere(where, names)
		return addWhereConstraints(plain, names, constraints, localStructs, localIfaces, bound)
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
