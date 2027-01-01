package graal

import (
	"able/interpreter-go/pkg/ast"
)

// Owner and method binders inhabit separate lexical scopes. Resolve names in
// the declaration, then select each requirement's dictionary at the caller.
func bindMethodScopeRequirements(parameters []*ast.GenericParameter, where []*ast.WhereClauseConstraint, bound map[string]valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, caller *globalScope, using ...[]callUsingSelection) (map[string]valType, error) {
	constraints, err := methodScopeConstraints(parameters, where, bound, structs, ifaces)
	if err != nil {
		return nil, err
	}
	previous := activeGlobals
	defer func() { activeGlobals = previous }()
	bound = copyEnv(bound)
	var selections []callUsingSelection
	if len(using) != 0 {
		selections = using[0]
	}
	activeGlobals = caller
	for name, classes := range constraints {
		typ, err := bindCallUsing(bound[name], classes, structs, ifaces, selections)
		if err != nil {
			return nil, err
		}
		bound[name] = typ
	}
	activeGlobals = previous
	if err := proveAppliedWhere(where, bound, structs, ifaces, caller, bodyEvidence, selections); err != nil {
		return nil, err
	}
	return bound, nil
}

// methodScopeConstraints lists the interfaces parameters and where require,
// by type parameter.
func methodScopeConstraints(parameters []*ast.GenericParameter, where []*ast.WhereClauseConstraint, bound map[string]valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (map[string][]string, error) {
	names := make([]string, 0, len(bound))
	for name := range bound {
		names = append(names, name)
	}
	constraints := map[string][]string{}
	for _, parameter := range parameters {
		name := parameter.Name.Name
		if _, ok := bound[name]; !ok {
			return nil, &uninferredTypeArgument{name: name}
		}
		for _, requirement := range parameter.Constraints {
			class, err := constraintClass(requirement, structs, ifaces, bound)
			if err != nil {
				return nil, err
			}
			constraints[name] = append(constraints[name], class)
		}
	}
	where, _ = splitWhere(where, names)
	if err := addWhereConstraints(where, names, constraints, structs, ifaces, bound); err != nil {
		return nil, err
	}
	return constraints, nil
}
