package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Compare obligations before specializing: renamed binders and inline/where
// spellings are equivalent, while an implementation may omit requirements.
func methodConstraintKeys(parameters []*ast.GenericParameter, where []*ast.WhereClauseConstraint, ambient map[string]valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, inherited bool) (map[string]bool, error) {
	variables := map[string]callableShape{}
	for name, typ := range ambient {
		copy := typ
		variables[name] = callableShape{concrete: &copy}
	}
	for index, parameter := range parameters {
		if parameter == nil || parameter.Name == nil {
			return nil, fmt.Errorf("generic parameter is missing a name")
		}
		variables[parameter.Name.Name] = callableShape{constructor: fmt.Sprintf("parameter:%d", index)}
	}
	keys := map[string]bool{}
	add := func(subject ast.TypeExpression, constraint *ast.InterfaceConstraint) error {
		if constraint == nil {
			return nil
		}
		return addMethodConstraintKey(keys, typeCallableShape(subject, variables, structs, ifaces, 0),
			typeCallableShape(constraint.InterfaceType, variables, structs, ifaces, 0), structs, ifaces, inherited, 0)
	}
	for _, parameter := range parameters {
		for _, constraint := range parameter.Constraints {
			if err := add(ast.Ty(parameter.Name.Name), constraint); err != nil {
				return nil, err
			}
		}
	}
	for _, clause := range where {
		if clause == nil {
			continue
		}
		for _, constraint := range clause.Constraints {
			if err := add(clause.TypeParam, constraint); err != nil {
				return nil, err
			}
		}
	}
	return keys, nil
}

func genericImplWhereMatches(fn *ast.FunctionDefinition, method ifaceMethod, ambient map[string]valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	if method.sig != nil && fn.Body == method.sig.DefaultImpl {
		return nil
	}
	where := ordinaryInterfaceWhere(fn.WhereClause, fn.GenericParams, method.owner)
	definition := &ast.FunctionDefinition{ID: fn.ID, GenericParams: fn.GenericParams, WhereClause: where}
	if _, err := genericTemplate("implementation", definition, structs, ifaces, ambient); err != nil {
		return err
	}
	actual, err := methodConstraintKeys(fn.GenericParams, where, ambient, structs, ifaces, false)
	if err != nil {
		return err
	}
	structs, ifaces, leave := enterInterfaceTypes(method.owner, structs, ifaces)
	defer leave()
	expected, err := methodConstraintKeys(method.sig.GenericParams, ordinaryInterfaceWhere(method.sig.WhereClause, method.sig.GenericParams, method.owner), method.ifaceSubst, structs, ifaces, true)
	if err != nil {
		return err
	}
	for key := range actual {
		if !expected[key] {
			return fmt.Errorf("method where clause does not match the interface")
		}
	}
	return nil
}

// A derived requirement already supplies its bases. Expand these symbolically
// so an implementation may require Base U when the contract requires Derived U.
func addMethodConstraintKey(keys map[string]bool, subject, obligation callableShape, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, inherited bool, depth int) error {
	var key strings.Builder
	if depth > 64 || !appendGenericSchemeShape(&key, subject) || !appendGenericSchemeShape(&key, obligation) {
		return fmt.Errorf("method constraint is not resolved")
	}
	if keys[key.String()] {
		return nil
	}
	keys[key.String()] = true
	if !inherited {
		return nil
	}
	var layout *ifaceLayout
	if obligation.concrete != nil {
		layout = interfaceLayoutForClass(ifaces, obligation.concrete.class)
	} else {
		for _, candidate := range ifaces {
			if candidate != nil && candidate.template == nil && obligation.constructor == "interface:"+candidate.idPrefix+":"+candidate.name {
				layout = candidate
				break
			}
		}
	}
	if layout == nil {
		return nil
	}
	variables := map[string]callableShape{"Self": subject}
	if layout.selfName != "" {
		variables[layout.selfName] = subject
	}
	template := layout
	if layout.template != nil {
		template = layout.template
	}
	for index, name := range template.typeParams {
		if index < len(obligation.children) {
			variables[name] = obligation.children[index]
		} else if index < len(layout.args) {
			copy := layout.args[index]
			variables[name] = callableShape{concrete: &copy}
		}
	}
	structs, ifaces, leave := enterInterfaceTypes(template, structs, ifaces)
	defer leave()
	for _, expr := range append(append([]ast.TypeExpression(nil), template.baseExprs...), template.selfBases...) {
		base := typeCallableShape(expr, variables, structs, ifaces, 0)
		if err := addMethodConstraintKey(keys, subject, base, structs, ifaces, true, depth+1); err != nil {
			return err
		}
	}
	// Nonparameterized interfaces have resolved bases instead of baseExprs.
	if len(template.typeParams) == 0 {
		for _, base := range template.bases {
			value := valType{kind: kindInterface, class: base.className, arguments: base.args}
			if err := addMethodConstraintKey(keys, subject, callableShape{concrete: &value}, structs, ifaces, true, depth+1); err != nil {
				return err
			}
		}
	}
	return nil
}
