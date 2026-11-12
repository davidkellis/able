package graal

// An instantiated generic implementation still has its declaration's generic
// shape. Otherwise it incorrectly outranks an equally general inherent method.
func (g *gen) implementationCallableShapes(bound boundMethod, params []valType) ([]callableShape, bool) {
	impl := bound.iface.implementation
	if impl == nil || impl.definition == nil {
		return concreteCallableShapes(params), bound.method.specialization != ""
	}
	definition := impl.definition
	previous := currentTypes()
	defer previous.activate()
	structs, ifaces := g.structs, g.ifaces
	if impl.site != nil && impl.site.home != nil {
		impl.site.home.types.activate()
		structs, ifaces = impl.site.home.structs, impl.site.home.ifaces
	}
	for _, function := range definition.Definitions {
		if function.ID != nil && function.ID.Name == bound.method.name {
			method := &methodTarget{target: definition.TargetType, ownerParams: definition.GenericParams, where: definition.WhereClause, fn: function}
			subst := map[string]valType{}
			if bound.sig != nil {
				subst = bound.sig.subst
			}
			return methodCallableShapes(method, subst, structs, ifaces)
		}
	}
	// Defaults retain the interface's parameter names, mapped to the impl header.
	var names []string
	constraints := map[string][]string{}
	for _, parameter := range definition.GenericParams {
		names = append(names, parameter.Name.Name)
		for _, constraint := range parameter.Constraints {
			if class, err := constraintClass(constraint, structs, ifaces, nil); err == nil {
				constraints[parameter.Name.Name] = append(constraints[parameter.Name.Name], class)
			}
		}
	}
	_ = addWhereConstraints(definition.WhereClause, append(append([]string(nil), names...), "Self"), constraints, structs, ifaces, nil)
	variables := shapeVariables(names, constraints)
	self := typeCallableShape(definition.TargetType, variables, structs, ifaces, 0)
	owner := bound.method.owner
	_, self.applicationArity = interfaceConstructor(owner)
	if owner != nil {
		template := owner
		if template.template != nil {
			template = template.template
		}
		for i, name := range template.typeParams {
			if i < len(definition.InterfaceArgs) {
				variables[name] = typeCallableShape(definition.InterfaceArgs[i], variables, structs, ifaces, 0)
			}
		}
	}
	variables["Self"] = self
	if owner != nil && owner.selfName != "" {
		variables[owner.selfName] = self
	}
	structs, ifaces, leave := enterInterfaceTypes(owner, structs, ifaces)
	defer leave()
	if bound.method.sig == nil {
		return concreteCallableShapes(params), len(names) != 0 || bound.method.specialization != ""
	}
	var methodNames []string
	methodConstraints := map[string][]string{}
	var subst map[string]valType
	if bound.sig != nil {
		subst = bound.sig.subst
	}
	for _, parameter := range bound.method.sig.GenericParams {
		name := parameter.Name.Name
		methodNames = append(methodNames, name)
		for _, constraint := range parameter.Constraints {
			if class, err := constraintClass(constraint, structs, ifaces, subst); err == nil {
				methodConstraints[name] = append(methodConstraints[name], class)
			}
		}
	}
	_ = addWhereConstraints(bound.method.sig.WhereClause, methodNames, methodConstraints, structs, ifaces, subst)
	for name, shape := range shapeVariables(methodNames, methodConstraints) {
		variables[name] = shape
	}
	shapes := parameterCallableShapes(bound.method.sig.Params, variables, structs, ifaces)
	return shapes, len(names) != 0 || len(bound.method.sig.GenericParams) != 0
}
