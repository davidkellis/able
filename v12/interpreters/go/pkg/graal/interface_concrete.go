package graal

// Preserve the source signature until a concrete receiver is known. Self is
// substituted recursively by the ordinary type resolver, never erased into an
// interface view for concrete/constrained calls. callers are scopes besides the
// current one whose implementations may prove the method's where clauses.
func concreteInterfaceMethod(method ifaceMethod, self valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType, callers ...typeScope) (ifaceMethod, error) {
	if method.sig == nil {
		return method, nil
	}
	callers = append([]typeScope{currentTypes()}, callers...)
	structs, ifaces, leave := enterInterfaceTypes(method.owner, structs, ifaces)
	defer leave()
	bound := interfaceSelfBindings(method.owner, self, method.ifaceSubst)
	for _, parameter := range method.sig.GenericParams {
		if parameter != nil && parameter.Name != nil {
			typ, ok := method.methodSubst[parameter.Name.Name]
			if !ok {
				typ, ok = subst[parameter.Name.Name]
			}
			if ok {
				bound[parameter.Name.Name] = typ
			}
		}
	}
	chosen, parameters, err := checkConstructorWhere(method, bound, structs, ifaces, callers...)
	if err != nil {
		return ifaceMethod{}, err
	}
	concrete := method
	concrete.callerEvidence, concrete.callerParameters = chosen, parameters
	concrete.params = nil
	offset := 1
	if method.static {
		offset = 0
	}
	for _, param := range method.sig.Params[offset:] {
		typ, err := resolveTypeEnv(paramTypeExpr(param), structs, ifaces, bound)
		if err != nil {
			return ifaceMethod{}, err
		}
		concrete.params = append(concrete.params, valueType(typ))
	}
	concrete.ret = valType{kind: kindVoid}
	if method.sig.ReturnType != nil {
		var err error
		concrete.ret, err = resolveTypeEnv(method.sig.ReturnType, structs, ifaces, bound)
		if err != nil {
			return ifaceMethod{}, err
		}
	}
	return concrete, nil
}
