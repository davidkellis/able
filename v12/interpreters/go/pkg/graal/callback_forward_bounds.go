package graal

import "able/interpreter-go/pkg/ast"

// Check available generic obligations without requiring the callback's result
// to be bound. The declaration resolves bounds; the caller supplies proofs.
func (g *gen) callbackForwardBounds(target *fnSig, bound map[string]valType) bool {
	previous := currentTypes()
	defer previous.activate()
	structs, ifaces := g.structs, g.ifaces
	if target.home != nil {
		target.home.types.activate()
		structs, ifaces = target.home.structs, target.home.ifaces
	}
	classes := map[string][]string{}
	for _, name := range target.typeParams {
		if _, known := bound[name]; !known {
			continue
		}
		classes[name] = append([]string(nil), target.constraints[name]...)
		for _, constraint := range target.dependentBounds[name] {
			if !callbackBoundKnown(constraint.InterfaceType, target.typeParams, bound) {
				continue
			}
			class, err := constraintClass(constraint, structs, ifaces, mergeSubst(target.subst, bound))
			if err != nil {
				return false
			}
			classes[name] = append(classes[name], class)
		}
	}
	previous.activate()
	for _, name := range target.typeParams {
		obligations, found := classes[name]
		if !found {
			continue
		}
		value, err := bindConstraintDictionaries(bound[name], obligations, structs, ifaces)
		if err != nil {
			return false
		}
		bound[name] = value
	}
	return true
}

func callbackBoundKnown(expr ast.TypeExpression, parameters []string, bound map[string]valType) bool {
	known := true
	ast.Walk(expr, func(node ast.Node) bool {
		typ, ok := node.(*ast.SimpleTypeExpression)
		if !ok || typ.Name == nil {
			return true
		}
		for _, name := range parameters {
			if typ.Name.Name == name {
				if _, found := bound[name]; !found {
					known = false
				}
			}
		}
		return known
	})
	return known
}
