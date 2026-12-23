package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func interfaceSelfVariable(def *ast.InterfaceDefinition, module *ast.Module, ifaces map[string]*ifaceLayout) string {
	pattern := def.SelfTypePattern
	if applied, ok := pattern.(*ast.GenericTypeExpression); ok {
		for _, arg := range applied.Arguments {
			if constructorHole(arg) {
				pattern = applied.Base
				break
			}
		}
	}
	name, simple := typeNameOf(pattern)
	if !simple || name == "Self" {
		return ""
	}
	for _, param := range def.GenericParams {
		if param != nil && param.Name != nil && param.Name.Name == name {
			return ""
		}
	}
	if _, primitive := primitiveInteger(name); primitive || knownTypeName(name, nil, ifaces) {
		return ""
	}
	for _, stmt := range module.Body {
		switch node := stmt.(type) {
		case *ast.StructDefinition:
			if node.ID != nil && node.ID.Name == name {
				return ""
			}
		case *ast.UnionDefinition:
			if node.ID != nil && node.ID.Name == name {
				return ""
			}
		case *ast.TypeAliasDefinition:
			if node.ID != nil && node.ID.Name == name {
				return ""
			}
		}
	}
	return name
}

// parameterConstraints leaves out the clauses on the self type itself
// (`interface Loud for T where T: Display`): the checker proves them for each
// implementing type, and a default body sees that concrete type.
func parameterConstraints(iface *ifaceLayout) []*ast.WhereClauseConstraint {
	var kept []*ast.WhereClauseConstraint
	for _, clause := range iface.where {
		if clause == nil || !interfaceSelfType(clause.TypeParam, iface) {
			kept = append(kept, clause)
		}
	}
	return kept
}

func interfaceSelfType(expr ast.TypeExpression, iface *ifaceLayout) bool {
	if applied, ok := expr.(*ast.GenericTypeExpression); ok {
		name, arity := interfaceConstructor(iface)
		base, _ := typeNameOf(applied.Base)
		if arity == 0 || (base != "Self" && base != name) || len(applied.Arguments) != arity {
			return false
		}
		template := iface
		if template.template != nil {
			template = template.template
		}
		if len(template.typeParams) < arity {
			return false
		}
		for i, arg := range applied.Arguments {
			argName, _ := typeNameOf(arg)
			if argName != template.typeParams[len(template.typeParams)-arity+i] {
				return false
			}
		}
		return true
	}
	name, ok := typeNameOf(expr)
	return ok && (name == "Self" || (iface != nil && iface.selfName != "" && name == iface.selfName))
}

func containsInterfaceSelf(expr ast.TypeExpression, iface *ifaceLayout) bool {
	if expr == nil {
		return false
	}
	found := false
	ast.Walk(expr, func(node ast.Node) bool {
		if typ, ok := node.(ast.TypeExpression); ok && interfaceSelfType(typ, iface) {
			found = true
			return false
		}
		return !found
	})
	return found
}

func interfaceSelfBindings(iface *ifaceLayout, self valType, subst map[string]valType) map[string]valType {
	self = bindSelfConstructor(iface, self)
	bound := mergeSubst(subst, map[string]valType{"Self": self})
	if iface != nil {
		for i, name := range iface.typeParams {
			if i < len(iface.args) {
				bound[name] = interfaceArgumentBinding(bound[name], iface.args[i])
			}
		}
		if iface.template != nil {
			for i, name := range iface.template.typeParams {
				if i < len(iface.args) {
					bound[name] = interfaceArgumentBinding(bound[name], iface.args[i])
				}
			}
		}
		if iface.selfName != "" {
			bound[iface.selfName] = self
		}
	}
	return bound
}

func validateInterfaceTarget(iface *ifaceLayout, self valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	if _, arity := interfaceConstructor(iface); arity != 0 {
		if bindSelfConstructor(iface, self).constructor == nil {
			return fmt.Errorf("interface %s requires a concrete constructor target", iface.name)
		}
		return validateConstructorFamily(iface, self, structs, ifaces)
	}
	if iface.selfPattern == nil || interfaceSelfType(iface.selfPattern, iface) {
		return nil
	}
	structs, ifaces, leave := enterInterfaceTypes(iface, structs, ifaces)
	defer leave()
	bound := interfaceSelfBindings(iface, self, nil)
	params := map[string]bool{}
	ast.Walk(iface.selfPattern, func(node ast.Node) bool {
		if typ, ok := node.(*ast.SimpleTypeExpression); ok && typ.Name != nil {
			name := typ.Name.Name
			if !knownTypeName(name, structs, ifaces) {
				params[name] = true
			}
		}
		return true
	})
	return bindTypeExpr(iface.selfPattern, self, bound, params, structs, ifaces, nil)
}
