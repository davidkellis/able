package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// Resolve the declaration that owns a default, retaining its lexical scope and
// generic parameters. A redeclared requirement shadows the inherited default.
func (i *Interpreter) interfaceDefaultDeclaration(def *runtime.InterfaceDefinitionValue, name string, active map[string]bool) (*runtime.InterfaceDefinitionValue, *ast.FunctionSignature) {
	if def == nil || def.Node == nil {
		return nil, nil
	}
	identity := interfaceDefinitionIdentity(def)
	if active[identity] {
		return nil, nil
	}
	active[identity] = true
	defer delete(active, identity)
	for _, signature := range def.Node.Signatures {
		if signature != nil && signature.Name != nil && signature.Name.Name == name {
			if signature.DefaultImpl != nil {
				return def, signature
			}
			return nil, nil
		}
	}
	for _, expression := range i.boundInterfaceBases(def, nil, nil) {
		base, ok := parseTypeExpression(expression)
		if !ok {
			continue
		}
		owner, signature := i.interfaceDefaultDeclaration(i.interfaces[i.canonicalInterfaceName(base.name)], name, active)
		if signature != nil {
			return owner, signature
		}
	}
	return nil, nil
}

func (i *Interpreter) boundInterfaceHierarchy(name string, self ast.TypeExpression, args []ast.TypeExpression, views map[string][]ast.TypeExpression) {
	name = i.canonicalInterfaceName(name)
	if _, seen := views[name]; seen {
		return
	}
	views[name] = args
	for _, expression := range i.boundInterfaceBases(i.interfaces[name], self, args) {
		base, ok := parseTypeExpression(expression)
		if ok {
			i.boundInterfaceHierarchy(base.name, self, base.typeArgs, views)
		}
	}
}

// addImplDefaultMethods fills an implementation's method table with the
// defaults of its interface and of the interface's bases (spec 10: an
// implementation of an interface with base interfaces also implements the
// bases; a base method it does not define comes from a default). Methods the
// implementation defines, and defaults nearer the implemented interface, win.
func (i *Interpreter) addImplDefaultMethods(methods map[string]runtime.Value, ifaceName string, ifaceDef *runtime.InterfaceDefinitionValue, ifaceArgs []ast.TypeExpression, implTarget ast.TypeExpression, methodSet *runtime.MethodSet, implCtx *implMethodContext) error {
	visited := make(map[string]bool)
	var visit func(name string, def *runtime.InterfaceDefinitionValue, args []ast.TypeExpression) error
	visit = func(name string, def *runtime.InterfaceDefinitionValue, args []ast.TypeExpression) error {
		if def == nil || def.Node == nil || visited[name] {
			return nil
		}
		visited[name] = true
		for _, sig := range def.Node.Signatures {
			if sig == nil || sig.Name == nil || sig.DefaultImpl == nil {
				continue
			}
			if _, exists := methods[sig.Name.Name]; exists {
				continue
			}
			if err := i.addImplDefaultMethod(methods, name, def, sig, implTarget, methodSet, implCtx); err != nil {
				return err
			}
			if name != ifaceName && implCtx != nil {
				if implCtx.baseDefaults == nil {
					implCtx.baseDefaults = make(map[string]bool)
				}
				implCtx.baseDefaults[sig.Name.Name] = true
			}
			recordDefaultInterfaceArgs(implCtx, sig.Name.Name, def, args)
		}
		for _, expression := range i.boundInterfaceBases(def, implTarget, args) {
			base, ok := parseTypeExpression(expression)
			if !ok || base.name == "" {
				continue
			}
			baseName := i.canonicalInterfaceName(base.name)
			if err := visit(baseName, i.interfaces[baseName], base.typeArgs); err != nil {
				return err
			}
		}
		return nil
	}
	return visit(ifaceName, ifaceDef, ifaceArgs)
}

func (i *Interpreter) addImplDefaultMethod(methods map[string]runtime.Value, ifaceName string, ifaceDef *runtime.InterfaceDefinitionValue, sig *ast.FunctionSignature, implTarget ast.TypeExpression, methodSet *runtime.MethodSet, implCtx *implMethodContext) error {
	name := sig.Name.Name
	defaultDef := ast.NewFunctionDefinition(sig.Name, sig.Params, sig.DefaultImpl, sig.ReturnType, sig.GenericParams, sig.WhereClause, false, false)
	defaultDef.SelfByType = interfaceSignatureTakesSelfPattern(ifaceDef.Node, sig)
	defaultEnv := runtime.NewEnvironment(ifaceDef.Env)
	defaultEnv.SetRuntimeData(implCtx)
	selfBindings := make(map[string]ast.TypeExpression)
	i.bindInterfaceSelfPatternBindings(selfBindings, ifaceName, implTarget)
	i.defineTypeBindingValues(defaultEnv, selfBindings)
	defaultVal := &runtime.FunctionValue{Declaration: defaultDef, Closure: defaultEnv, MethodPriority: -1, MethodSet: methodSet, InterfaceDefault: true}
	if program, err := i.lowerFunctionDefinitionBytecodeWithMethodSetEnv(defaultDef, defaultEnv, methodSet); err != nil {
		if i.execMode == execModeBytecode {
			return err
		}
	} else {
		setFunctionBytecodeProgram(defaultVal, program)
	}
	mergeFunctionLike(methods, name, defaultVal)
	return nil
}

func recordDefaultInterfaceArgs(ctx *implMethodContext, method string, def *runtime.InterfaceDefinitionValue, args []ast.TypeExpression) {
	if ctx == nil || def == nil || def.Node == nil || len(def.Node.GenericParams) == 0 {
		return
	}
	bound := make(map[string]ast.TypeExpression, len(def.Node.GenericParams))
	for idx, param := range def.Node.GenericParams {
		if param == nil || param.Name == nil || idx >= len(args) || args[idx] == nil {
			continue
		}
		bound[param.Name.Name] = args[idx]
	}
	if len(bound) == 0 {
		return
	}
	if ctx.defaultInterfaceArgs == nil {
		ctx.defaultInterfaceArgs = make(map[string]map[string]ast.TypeExpression)
	}
	ctx.defaultInterfaceArgs[method] = bound
}

// defaultInterfaceArgBindings binds, for a call of an implementation's
// default method, the parameters of the interface declaring it (a default
// body's T is the interface's T), from the implementation's bindings for the
// receiver. A parameter whose argument is not determined is left unbound
// rather than bound to an unrelated implementation parameter of that name.
func (i *Interpreter) defaultInterfaceArgBindings(fn *runtime.FunctionValue, ctx *implMethodContext, bindings map[string]ast.TypeExpression) {
	if fn == nil || !fn.InterfaceDefault || ctx == nil || len(ctx.defaultInterfaceArgs) == 0 {
		return
	}
	decl, ok := fn.Declaration.(*ast.FunctionDefinition)
	if !ok || decl.ID == nil {
		return
	}
	templates := ctx.defaultInterfaceArgs[decl.ID.Name]
	if len(templates) == 0 {
		return
	}
	var implGenerics map[string]struct{}
	if fn.MethodSet != nil {
		implGenerics = genericNameSet(fn.MethodSet.GenericParams)
	}
	snapshot := make(map[string]ast.TypeExpression, len(bindings))
	for name, expr := range bindings {
		snapshot[name] = expr
	}
	for param, template := range templates {
		arg := substituteTypeParamsWithMap(template, snapshot)
		if arg == nil || typeExpressionUsesGenerics(arg, implGenerics) || !concreteTypeArgs([]ast.TypeExpression{arg}) {
			if _, clash := implGenerics[param]; clash && !typeExpressionsEqual(template, ast.Ty(param)) {
				delete(bindings, param)
			}
			continue
		}
		bindings[param] = arg
	}
}

func (i *Interpreter) defaultInterfaceParamNames(fn *runtime.FunctionValue, ctx *implMethodContext) []string {
	if fn == nil || !fn.InterfaceDefault || ctx == nil || len(ctx.defaultInterfaceArgs) == 0 {
		return nil
	}
	decl, ok := fn.Declaration.(*ast.FunctionDefinition)
	if !ok || decl.ID == nil {
		return nil
	}
	names := make([]string, 0, len(ctx.defaultInterfaceArgs[decl.ID.Name]))
	for name := range ctx.defaultInterfaceArgs[decl.ID.Name] {
		names = append(names, name)
	}
	return names
}
