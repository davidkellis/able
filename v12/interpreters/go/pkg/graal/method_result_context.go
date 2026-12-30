package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) inferInterfaceMemberArguments(method ifaceMethod, args []ast.Expression, explicit []ast.TypeExpression) (map[string]valType, error) {
	if len(explicit) != 0 && len(explicit) != len(method.typeParams) {
		return nil, fmt.Errorf("method %s expects %d type arguments", method.name, len(method.typeParams))
	}
	definition := &ast.FunctionDefinition{ID: method.sig.Name, Params: method.argumentParams(), ReturnType: method.sig.ReturnType, GenericParams: method.sig.GenericParams}
	template := method.boundsTemplate()
	template.name, template.fn, template.generic, template.home = method.name, definition, true, method.owner.home
	call := &ast.FunctionCall{Arguments: inferenceArguments(args), TypeArguments: explicit}
	call = completeFunctionCall(template, call, g.structs, g.ifaces, g.subst)
	seed := copyEnv(method.ifaceSubst)
	if concreteConstructorContext(method) {
		// `f: A -> Self B` infers B through the implementing constructor.
		seed = interfaceSelfBindings(method.owner, implementationTarget(method.context), seed)
	}
	for _, name := range method.typeParams {
		delete(seed, name)
	}
	types, bound, err := g.specializationArgumentTypes(template, call, seed)
	if err != nil {
		return nil, err
	}
	var designate func(valType) valType
	if site := g.staticSite; site != nil && designationRegionOf[site] != nil {
		designate = func(value valType) valType { return g.designatedValue(site, value) }
	}
	bound, err = bindCallDictionaries(template, nil, types, g.structs, g.ifaces, nil, nil, designate, bound)
	if err != nil {
		return nil, err
	}
	// Interface arguments are already carried by the declaration template.
	selected := map[string]valType{}
	for _, name := range method.typeParams {
		selected[name] = bound[name]
	}
	return selected, nil
}

// Receiver parameters are already bound. The remaining method parameters use
// the same two-pass argument/result inference as ordinary generic functions.
func (g *gen) inferMethodTargetArguments(method *methodTarget, offset int, parameters []*ast.GenericParameter, bound map[string]valType, args []ast.Expression, explicit []ast.TypeExpression) (map[string]valType, error) {
	definition := *method.fn
	definition.Params = method.fn.Params[offset:]
	definition.GenericParams = parameters
	home := &pkgScope{types: method.types, structs: method.structs, ifaces: method.ifaces}
	if method.site != nil && method.site.home != nil {
		home = method.site.home
	}
	template := &fnSig{name: method.fn.ID.Name, fn: &definition, home: home}
	if offset == 1 {
		if name, err := paramIdent(method.fn.Params[0]); err == nil {
			if self, found := bound["Self"]; found {
				template.self = self
				template.captureNames = []string{name}
				template.captureTypes = []valType{self}
			}
		}
	}
	for _, parameter := range parameters {
		template.typeParams = append(template.typeParams, parameter.Name.Name)
	}
	call := &ast.FunctionCall{Arguments: inferenceArguments(args), TypeArguments: explicit}
	call = completeFunctionCall(template, call, home.structs, home.ifaces)
	_, inferred, err := g.specializationArgumentTypes(template, call, bound)
	return inferred, err
}

// Tentative candidates must not commit their lambda annotations to the source.
func inferenceArguments(args []ast.Expression) []ast.Expression {
	cloned := append([]ast.Expression(nil), args...)
	for i, arg := range cloned {
		lambda, ok := arg.(*ast.LambdaExpression)
		if !ok {
			continue
		}
		copy := *lambda
		copy.Params = make([]*ast.FunctionParameter, len(lambda.Params))
		for j, parameter := range lambda.Params {
			if parameter != nil {
				p := *parameter
				copy.Params[j] = &p
			}
		}
		cloned[i] = &copy
	}
	return cloned
}
