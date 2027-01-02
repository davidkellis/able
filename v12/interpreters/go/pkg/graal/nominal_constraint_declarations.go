package graal

import (
	"able/interpreter-go/pkg/ast"
	"errors"
	"fmt"
)

// Dependent bounds need concrete arguments before interface applications can
// resolve. Nondependent bounds still report invalid declarations immediately.
func validateNominalConstraintSyntax(names []string, parameters []*ast.GenericParameter, where []*ast.WhereClauseConstraint, ifaces map[string]*ifaceLayout) error {
	known := map[string]bool{}
	for _, name := range names {
		known[name] = true
	}
	validate := func(constraint *ast.InterfaceConstraint) error {
		if constraint == nil {
			return nil
		}
		if constraint.InterfaceType == nil {
			return fmt.Errorf("constraint must be a lowered interface")
		}
		dependent := false
		ast.Walk(constraint.InterfaceType, func(node ast.Node) bool {
			if typ, ok := node.(*ast.SimpleTypeExpression); ok && typ.Name != nil && known[typ.Name.Name] {
				dependent = true
			}
			return !dependent
		})
		if dependent {
			base := constraint.InterfaceType
			if applied, ok := base.(*ast.GenericTypeExpression); ok {
				base = applied.Base
			}
			if name, ok := typeNameOf(base); ok && !known[name] && ifaces[name] == nil && typeAliases[name] == nil && aliasTemplates[name] == nil {
				return errors.New(unknownName("unknown bound interface "+name, name))
			}
			return nil
		}
		_, err := constraintClass(constraint, nil, ifaces, nil)
		return err
	}
	for _, parameter := range parameters {
		if parameter == nil {
			continue
		}
		for _, constraint := range parameter.Constraints {
			if err := validate(constraint); err != nil {
				return err
			}
		}
	}
	for _, clause := range where {
		if clause == nil {
			continue
		}
		name, ok := typeNameOf(clause.TypeParam)
		if (!ok || !known[name]) && !appliedWhereTarget(clause.TypeParam, names) {
			return fmt.Errorf("where clause must name a type parameter")
		}
		for _, constraint := range clause.Constraints {
			if err := validate(constraint); err != nil {
				return err
			}
		}
	}
	return nil
}
