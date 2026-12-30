package typechecker

// Substituting an enclosing receiver/interface scope must not instantiate a
// function's own binders. Actual call-site instantiation uses
// substituteFunctionType with the completed argument substitution instead.
func substituteFunctionScope(fn FunctionType, ambient map[string]Type) FunctionType {
	if len(fn.TypeParams) == 0 || len(ambient) == 0 {
		return substituteFunctionType(fn, ambient)
	}
	subst := cloneTypeMap(ambient)
	delete(subst, fn.receiverParam)
	if fn.Definition != nil {
		// Type-qualified exports can include owner parameters in TypeParams;
		// only the binders declared by this function shadow the owner scope.
		for _, parameter := range fn.Definition.GenericParams {
			if parameter != nil && parameter.Name != nil {
				delete(subst, parameter.Name.Name)
			}
		}
	} else {
		for _, parameter := range fn.TypeParams {
			delete(subst, parameter.Name)
		}
	}
	fn = separateBinders(fn, subst)
	resolved := substituteFunctionType(fn, subst)
	resolved.TypeParams = append([]GenericParamSpec(nil), resolved.TypeParams...)
	for index, parameter := range resolved.TypeParams {
		constraints := make([]Type, len(parameter.Constraints))
		for i, constraint := range parameter.Constraints {
			constraints[i] = substituteType(constraint, subst)
		}
		resolved.TypeParams[index].Constraints = constraints
	}
	return resolved
}
