package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Keep declaration-owned interface expressions until all ordinary parameters
// have concrete types. A caller's same-named type must not resolve a binder.
func (tmpl *fnSig) deferDependentBound(name string, constraint *ast.InterfaceConstraint, ifaces map[string]*ifaceLayout) (bool, error) {
	dependent := false
	ast.Walk(constraint.InterfaceType, func(node ast.Node) bool {
		if typ, ok := node.(*ast.SimpleTypeExpression); ok && typ.Name != nil {
			for _, parameter := range tmpl.typeParams {
				dependent = dependent || typ.Name.Name == parameter
			}
		}
		return !dependent
	})
	if !dependent {
		return false, nil
	}
	base := constraint.InterfaceType
	if applied, ok := base.(*ast.GenericTypeExpression); ok {
		base = applied.Base
	}
	if owner, ok := typeNameOf(base); ok && ifaces[owner] == nil && typeAliases[owner] == nil && aliasTemplates[owner] == nil {
		return true, fmt.Errorf("unknown bound interface %s", owner)
	}
	tmpl.dependentBounds[name] = append(tmpl.dependentBounds[name], constraint)
	return true, nil
}

func (tmpl *fnSig) collectFunctionWhereBounds(structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) error {
	known := map[string]bool{}
	for _, name := range tmpl.typeParams {
		known[name] = true
	}
	plain, _ := splitWhere(tmpl.fn.WhereClause, tmpl.typeParams)
	for _, clause := range plain {
		name, ok := typeNameOf(clause.TypeParam)
		if !ok || !known[name] {
			return fmt.Errorf("where clause must name a type parameter")
		}
		for _, constraint := range clause.Constraints {
			if constraint == nil {
				continue
			}
			if deferred, err := tmpl.deferDependentBound(name, constraint, ifaces); deferred || err != nil {
				if err != nil {
					return err
				}
				continue
			}
			class, err := constraintClass(constraint, structs, ifaces, subst)
			if err != nil {
				return err
			}
			tmpl.constraints[name] = append(tmpl.constraints[name], class)
		}
	}
	return nil
}

func (tmpl *fnSig) resolveDependentBounds(structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (map[string][]string, error) {
	classes := map[string][]string{}
	for _, name := range tmpl.typeParams {
		for _, constraint := range tmpl.dependentBounds[name] {
			class, err := constraintClass(constraint, structs, ifaces, subst)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			classes[name] = append(classes[name], class)
		}
	}
	return classes, nil
}
