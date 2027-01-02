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

// splitConstraints separates the clauses on the interface's parameters from
// those on the self type or a variable of its pattern (`for T where T: Display`,
// `for Array A where A: Display`). The latter are proven for each implementing
// type, and a default body sees that concrete type.
func splitConstraints(iface *ifaceLayout) (parameters, self []*ast.WhereClauseConstraint) {
	variables := map[string]bool{}
	if iface.selfPattern != nil && iface.selfName == "" {
		ast.Walk(iface.selfPattern, func(node ast.Node) bool {
			if typ, ok := node.(*ast.SimpleTypeExpression); ok && typ.Name != nil {
				variables[typ.Name.Name] = true
			}
			return true
		})
	}
	for _, name := range iface.typeParams {
		delete(variables, name)
	}
	for _, clause := range iface.where {
		if clause == nil {
			continue
		}
		if name, _ := typeNameOf(clause.TypeParam); variables[name] || interfaceSelfType(clause.TypeParam, iface) {
			self = append(self, clause)
		} else {
			parameters = append(parameters, clause)
		}
	}
	return parameters, self
}

// selfConstraintError checks those self clauses for one implementing type.
func selfConstraintError(iface *ifaceLayout, self valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	declared := iface
	if iface.template != nil {
		declared = iface.template
	}
	if len(declared.selfWhere) == 0 {
		return nil
	}
	bound, err := selfPatternBindings(iface, self, structs, ifaces)
	if err != nil {
		return err
	}
	localStructs, localIfaces, leave := enterInterfaceTypes(iface, structs, ifaces)
	defer leave()
	for _, clause := range declared.selfWhere {
		subject, err := resolveTypeEnv(clause.TypeParam, localStructs, localIfaces, bound)
		if err != nil {
			return err
		}
		for _, constraint := range clause.Constraints {
			class, err := constraintClass(constraint, localStructs, localIfaces, bound)
			if err != nil {
				return err
			}
			if !typeImplementsClass(subject, class, structs) {
				return fmt.Errorf("%s does not implement %s, which %s requires", subject, interfaceLabel(class), declared.name)
			}
		}
	}
	return nil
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
	_, err := selfPatternBindings(iface, self, structs, ifaces)
	return err
}

// selfPatternBindings binds Self, the interface's parameters and the variables
// of its self pattern for one implementing type.
func selfPatternBindings(iface *ifaceLayout, self valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (map[string]valType, error) {
	structs, ifaces, leave := enterInterfaceTypes(iface, structs, ifaces)
	defer leave()
	bound := interfaceSelfBindings(iface, self, nil)
	if _, arity := interfaceConstructor(iface); arity != 0 || iface.selfPattern == nil || interfaceSelfType(iface.selfPattern, iface) {
		return bound, nil
	}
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
	return bound, bindTypeExpr(iface.selfPattern, self, bound, params, structs, ifaces, nil)
}

func declaredSelfConstraintError(impl *ast.ImplementationDefinition, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	iface, err := implementationAliasInterface(impl, structs, ifaces, nil)
	if err != nil || iface == nil {
		return err
	}
	target, err := resolveTypeEnv(impl.TargetType, structs, ifaces, nil)
	if err != nil {
		return err
	}
	return selfConstraintError(iface, valueType(target), structs, ifaces)
}

// pendingSelfConstraints holds the generic implementations applied to a type
// whose self clauses are still to be proven: they may be proven through each
// other, so only once all of them are published (§10.1.3).
var pendingSelfConstraints []func() error

func noteSelfConstraints(template *interfaceImplTemplate, dictionary *ifaceLayout, target valType) {
	declared := dictionary
	if declared.template != nil {
		declared = declared.template
	}
	if len(declared.selfWhere) == 0 {
		return
	}
	home := template.home
	pendingSelfConstraints = append(pendingSelfConstraints, func() error {
		previous := currentTypes()
		defer previous.activate()
		structs, ifaces := template.structs, template.ifaces
		if home != nil {
			home.types.activate()
			structs, ifaces = home.structs, home.ifaces
		}
		if err := selfConstraintError(dictionary, target, structs, ifaces); err != nil {
			return placeError(template.filename, template.definition, err)
		}
		return nil
	})
}

func checkPendingSelfConstraints() error {
	for len(pendingSelfConstraints) != 0 && len(implementationGuards) == 0 {
		check := pendingSelfConstraints[0]
		pendingSelfConstraints = pendingSelfConstraints[1:]
		if err := check(); err != nil {
			return err
		}
	}
	return nil
}

// needsConcrete reports a method that an interface value cannot dispatch, since
// its signature names the value's own type. One of an implementation for the
// interface itself (`impl Functor A for Iterator`) is called directly.
func (bound boundMethod) needsConcrete(receiver valType) bool {
	return receiver.kind == kindInterface && bound.method.staticOnly && bound.sig == nil
}
