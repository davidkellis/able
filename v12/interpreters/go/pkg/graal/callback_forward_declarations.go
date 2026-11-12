package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) callbackMethodTemplate(method *methodTarget, value valType, bound map[string]valType, call *ast.FunctionCall) (*fnSig, *ast.FunctionCall, error) {
	explicit, err := g.partialExplicitTypes(call.TypeArguments)
	if err != nil {
		return nil, nil, err
	}
	caller := activeGlobals
	structs, ifaces, leave := method.enter()
	defer leave()
	owner, err := bindMethodScopeRequirements(method.ownerParams, method.where, bound, structs, ifaces, caller)
	if err != nil {
		return nil, nil, err
	}
	definition := *method.fn
	definition.GenericParams = append([]*ast.GenericParameter(nil), method.fn.GenericParams...)
	shadowed := map[string]bool{}
	for _, parameter := range method.fn.GenericParams {
		shadowed[parameter.Name.Name] = true
		delete(owner, parameter.Name.Name)
	}
	names := sourceTypeParameters(&fnSig{typeParams: genericParameterNames(method.fn.GenericParams)})
	if len(call.TypeArguments) != 0 && len(call.TypeArguments) != len(names) {
		return nil, nil, g.fail(call, "method expects %d type arguments", len(names))
	}
	// Explicit arguments belong to the caller, while signatures and constraints
	// belong to the declaration. Owner parameters remain outside method binders.
	for i, typ := range explicit {
		owner[names[i]] = typ
	}
	for _, name := range append(genericParameterNames(method.ownerParams), "Self") {
		if !shadowed[name] {
			definition.GenericParams = append(definition.GenericParams, ast.NewGenericParameter(ast.ID(name), nil))
		}
	}
	template, err := genericTemplate(method.file, &definition, structs, ifaces, owner)
	if err != nil {
		return nil, nil, err
	}
	template.fn, template.subst, template.self = method.fn, owner, value
	template.kernelDelegate = method.kernelNative
	template.home = &pkgScope{types: method.types, structs: structs, ifaces: ifaces}
	if method.site != nil && method.site.home != nil {
		template.home = method.site.home
	}
	normalized := *call
	normalized.TypeArguments = nil
	return template, &normalized, nil
}

func genericParameterNames(parameters []*ast.GenericParameter) []string {
	names := make([]string, len(parameters))
	for i, parameter := range parameters {
		names[i] = parameter.Name.Name
	}
	return names
}

func (p *callbackInputProbe) addInterfaceInputs(g *gen, constraints *callbackInputConstraints, value valType, name string, call *ast.FunctionCall, index int) bool {
	templates, err := genericMethodsNamed(value, name, g.structs, g.ifaces)
	if err != nil {
		return false
	}
	for _, method := range templates {
		if method.sig == nil || method.owner == nil || method.staticOnly && value.kind == kindInterface {
			continue
		}
		template := method.boundsTemplate()
		template.fn = &ast.FunctionDefinition{ID: method.sig.Name, Params: method.sig.Params[1:], GenericParams: method.sig.GenericParams}
		template.home, template.generic = method.owner.home, true
		template.subst = copyEnv(method.ifaceSubst)
		for _, name := range method.typeParams {
			delete(template.subst, name)
		}
		if !constraints.forwarded(p.forwardedCandidateInputs(g, template, call, index)) {
			return false
		}
	}
	methods, err := methodsNamed(value, name, g.structs, g.ifaces, g.defaultInterfaceContext(value))
	if err != nil {
		return false
	}
	for _, method := range methods {
		if method.method.specialization != "" || method.method.staticOnly && value.kind == kindInterface {
			continue
		}
		if !constraints.forwarded(g.closedForwardInputs(method.method.params, call, index)) {
			return false
		}
	}
	return true
}
