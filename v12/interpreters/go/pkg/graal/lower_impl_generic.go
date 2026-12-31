package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

type blanketImpl struct {
	filename    string
	params      []string
	argNames    []string
	constraints map[string][]string
	structName  string
	iface       *ifaceLayout
	ifaceArgs   []ast.TypeExpression
	defs        map[string]*ast.FunctionDefinition
}

var blanketImpls []blanketImpl
var blanketPending []*fnSig

func noteBlanketImpl(filename string, impl *ast.ImplementationDefinition, iface *ifaceLayout, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	if iface == nil {
		return fmt.Errorf("this impl is not lowered yet")
	}
	params := make([]string, 0, len(impl.GenericParams))
	known := map[string]bool{}
	for _, param := range impl.GenericParams {
		if param == nil || param.Name == nil || param.Name.Name == "" {
			return fmt.Errorf("this impl is not lowered yet")
		}
		if known[param.Name.Name] {
			return fmt.Errorf("duplicate type parameter %s", param.Name.Name)
		}
		known[param.Name.Name] = true
		params = append(params, param.Name.Name)
	}
	constraints := map[string][]string{}
	for _, param := range impl.GenericParams {
		for _, constraint := range param.Constraints {
			if constraint == nil {
				continue
			}
			class, err := constraintClass(constraint, structs, ifaces, nil)
			if err != nil {
				return err
			}
			constraints[param.Name.Name] = append(constraints[param.Name.Name], class)
		}
	}
	if err := addWhereConstraints(impl.WhereClause, params, constraints, structs, ifaces, nil); err != nil {
		return err
	}
	target, ok := impl.TargetType.(*ast.GenericTypeExpression)
	if !ok {
		return fmt.Errorf("this impl is not lowered yet")
	}
	name, ok := typeNameOf(target.Base)
	if !ok || structTemplates == nil || structTemplates[name] == nil {
		return fmt.Errorf("this impl is not lowered yet")
	}
	tmpl := structTemplates[name]
	if len(target.Arguments) != len(tmpl.typeParams) {
		return fmt.Errorf("%s expects %d type arguments", name, len(tmpl.typeParams))
	}
	argNames := make([]string, len(target.Arguments))
	used := map[string]bool{}
	for i, arg := range target.Arguments {
		argName, ok := typeNameOf(arg)
		if !ok || !known[argName] || used[argName] {
			return fmt.Errorf("this impl is not lowered yet")
		}
		used[argName] = true
		argNames[i] = argName
	}
	for _, param := range params {
		if !used[param] {
			return fmt.Errorf("this impl is not lowered yet")
		}
	}
	if len(iface.methods) == 0 && len(iface.sigs) == 0 && len(iface.genericMethods) == 0 {
		return fmt.Errorf("unknown interface %s", iface.name)
	}
	ifaceArgs, err := blanketIfaceArgs(iface, impl, known)
	if err != nil {
		return err
	}
	defs := map[string]*ast.FunctionDefinition{}
	for _, def := range impl.Definitions {
		expandMethodShorthand(def)
		inferFreeGenerics(def, params, structs, ifaces)
		if def == nil || def.ID == nil {
			return fmt.Errorf("impl method is missing a name")
		}
		if _, exists := defs[def.ID.Name]; exists {
			return fmt.Errorf("duplicate method %s", def.ID.Name)
		}
		defs[def.ID.Name] = def
	}
	knownMethod := map[string]bool{}
	for _, method := range iface.methods {
		knownMethod[method.name] = true
	}
	for _, sig := range iface.sigs {
		if sig == nil || sig.Name == nil {
			continue
		}
		if len(sig.GenericParams) > 0 {
			knownMethod[sig.Name.Name] = true
			if defs[sig.Name.Name] == nil {
				if sig.DefaultImpl == nil {
					return fmt.Errorf("impl %s for %s missing method '%s'", iface.name, name, sig.Name.Name)
				}
				defs[sig.Name.Name] = ast.NewFunctionDefinition(sig.Name, sig.Params, sig.DefaultImpl, sig.ReturnType, sig.GenericParams, sig.WhereClause, false, false)
			}
			continue
		}
		knownMethod[sig.Name.Name] = true
		if defs[sig.Name.Name] == nil && sig.DefaultImpl == nil {
			return fmt.Errorf("impl %s for %s missing method '%s'", iface.name, name, sig.Name.Name)
		}
	}
	for _, method := range iface.genericMethods {
		knownMethod[method.name] = true
		if defs[method.name] == nil {
			if method.sig == nil || method.sig.DefaultImpl == nil {
				return fmt.Errorf("impl %s for %s missing method '%s'", iface.name, name, method.name)
			}
			defs[method.name] = ast.NewFunctionDefinition(method.sig.Name, method.sig.Params, method.sig.DefaultImpl, method.sig.ReturnType, method.sig.GenericParams, method.sig.WhereClause, false, false)
		}
	}
	builtOnError := interfaceExtendsError(iface, structs, ifaces)
	for methodName := range defs {
		if builtOnError && errorMethodName(methodName) && !knownMethod[methodName] {
			delete(defs, methodName) // lowered with the type's Error implementation
			continue
		}
		if !knownMethod[methodName] {
			return fmt.Errorf("impl %s for %s: %s is not a method of %s", iface.name, name, methodName, iface.name)
		}
	}
	for _, method := range iface.methods {
		if defs[method.name] == nil {
			if method.sig == nil || method.sig.DefaultImpl == nil {
				return fmt.Errorf("impl %s for %s missing method '%s'", iface.name, name, method.name)
			}
			defs[method.name] = ast.NewFunctionDefinition(method.sig.Name, method.sig.Params, method.sig.DefaultImpl, method.sig.ReturnType, nil, nil, false, false)
		}
	}
	blanketImpls = append(blanketImpls, blanketImpl{
		filename:    filename,
		params:      params,
		argNames:    argNames,
		constraints: constraints,
		structName:  name,
		iface:       iface,
		ifaceArgs:   ifaceArgs,
		defs:        defs,
	})
	return nil
}

func blanketIfaceArgs(iface *ifaceLayout, impl *ast.ImplementationDefinition, known map[string]bool) ([]ast.TypeExpression, error) {
	if len(iface.typeParams) == 0 {
		if len(impl.InterfaceArgs) > 0 {
			return nil, fmt.Errorf("this impl is not lowered yet")
		}
		return nil, nil
	}
	if len(iface.genericMethods) > 0 || len(impl.InterfaceArgs) != len(iface.typeParams) {
		return nil, fmt.Errorf("this impl is not lowered yet")
	}
	args := make([]ast.TypeExpression, len(impl.InterfaceArgs))
	for i, arg := range impl.InterfaceArgs {
		argName, ok := typeNameOf(arg)
		if !ok || !known[argName] {
			return nil, fmt.Errorf("this impl is not lowered yet")
		}
		args[i] = arg
	}
	return args, nil
}

func checkImplSelfWhere(impl *ast.ImplementationDefinition, layout *structLayout, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) error {
	if impl == nil || len(impl.WhereClause) == 0 {
		return nil
	}
	constraints := map[string][]string{}
	if err := addWhereConstraints(impl.WhereClause, append(implParameterNames(impl), "Self"), constraints, structs, ifaces, subst); err != nil {
		return err
	}
	self := layoutSelfType(layout)
	if bound, ok := subst["Self"]; ok && bound.same(self) {
		self = bound
	}
	return ownerBoundError(subst, self, constraints, structs)
}

func applyBlanketImpls(layout *structLayout, tmpl *structTemplate, args []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	if layout == nil || tmpl == nil {
		return nil
	}
	for _, impl := range blanketImpls {
		if impl.structName != tmpl.name {
			continue
		}
		bound := map[string]valType{}
		for i, name := range impl.argNames {
			bound[name] = args[i]
		}
		if err := ownerBoundError(bound, valType{}, impl.constraints, structs); err != nil {
			continue
		}
		target := impl.iface
		if len(impl.ifaceArgs) > 0 {
			concrete := make([]valType, len(impl.ifaceArgs))
			for i, expr := range impl.ifaceArgs {
				typ, err := resolveTypeEnv(expr, structs, ifaces, bound)
				if err != nil {
					return err
				}
				concrete[i] = typ
			}
			spec, err := instantiateInterface(impl.filename, impl.iface, concrete, structs, ifaces)
			if err != nil {
				return err
			}
			target = spec
		}
		genericName := map[string]bool{}
		for _, method := range target.genericMethods {
			genericName[method.name] = true
		}
		for _, method := range target.methods {
			if genericName[method.name] {
				continue
			}
			def := impl.defs[method.name]
			if def == nil {
				if method.sig == nil || method.sig.DefaultImpl == nil {
					return fmt.Errorf("impl %s for %s missing method '%s'", target.name, layout.name, method.name)
				}
				def = ast.NewFunctionDefinition(method.sig.Name, method.sig.Params, method.sig.DefaultImpl, method.sig.ReturnType, nil, nil, false, false)
			}
			for _, existing := range layout.methodImpls {
				if existing.method.name == method.name && existing.iface != nil && existing.iface.className == target.className {
					return fmt.Errorf("%s already has a method %s", layout.name, method.name)
				}
			}
			sig, err := implMethodSig(impl.filename, structs, ifaces, layout, target, def, method, bound)
			if err != nil {
				return err
			}
			layout.methodImpls = append(layout.methodImpls, boundMethod{iface: target, method: method, jvm: sig.jvm})
			blanketPending = append(blanketPending, sig)
		}
		for _, method := range target.genericMethods {
			def := impl.defs[method.name]
			if def == nil {
				if method.sig == nil || method.sig.DefaultImpl == nil {
					return fmt.Errorf("impl %s for %s missing method '%s'", target.name, layout.name, method.name)
				}
				def = ast.NewFunctionDefinition(method.sig.Name, method.sig.Params, method.sig.DefaultImpl, method.sig.ReturnType, method.sig.GenericParams, method.sig.WhereClause, false, false)
			}
			if err := adoptGenericImpl(impl.filename, layout, target, method, def, structs, ifaces); err != nil {
				return err
			}
		}
	}
	return applyErrorBlankets(layout, tmpl)
}

func emitQueuedImpls(filename string, pool *constPool, byName map[string]*fnSig, spawns *[]spawnSite, structs map[string]*structLayout, arrays map[string]valType, ifaces map[string]*ifaceLayout, generics map[string]*fnSig, specs map[string]*fnSig, methods *[]methodInfo) error {
	for {
		if err := checkPendingSelfConstraints(); err != nil {
			return err
		}
		if len(blanketPending) == 0 {
			return nil
		}
		sig := blanketPending[0]
		blanketPending = blanketPending[1:]
		if !activeDeadCode.lowers(sig) {
			continue
		}
		method, err := emitFunction(filename, pool, sig, byName, spawns, structs, arrays, ifaces, generics, specs)
		if err != nil {
			return err
		}
		*methods = append(*methods, method)
	}
}
