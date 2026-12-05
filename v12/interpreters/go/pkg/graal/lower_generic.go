package graal

import (
	"errors"
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

func genericTemplate(filename string, fn *ast.FunctionDefinition, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, ambient ...map[string]valType) (*fnSig, error) {
	if len(fn.InferredGenericParams) > 0 {
		return nil, fmt.Errorf("%s:%d: this generic function is not lowered yet", filename, lineOf(fn))
	}
	var subst map[string]valType
	if len(ambient) > 0 {
		subst = ambient[0]
	}
	tmpl := &fnSig{
		name:            fn.ID.Name,
		generic:         true,
		fn:              fn,
		constraints:     map[string][]string{},
		dependentBounds: map[string][]*ast.InterfaceConstraint{},
	}
	for _, param := range fn.GenericParams {
		if param == nil || param.Name == nil {
			return nil, fmt.Errorf("%s:%d: generic parameter is missing a name", filename, lineOf(fn))
		}
		tmpl.typeParams = append(tmpl.typeParams, param.Name.Name)
	}
	for _, param := range fn.GenericParams {
		for _, constraint := range param.Constraints {
			if constraint == nil {
				continue
			}
			if deferred, err := tmpl.deferDependentBound(param.Name.Name, constraint, ifaces); deferred || err != nil {
				if err != nil {
					return nil, fmt.Errorf("%s:%d: %w", filename, lineOf(param), err)
				}
				continue
			}
			class, err := constraintClass(constraint, structs, ifaces, subst)
			if err != nil {
				return nil, fmt.Errorf("%s:%d: %w", filename, lineOf(param), err)
			}
			tmpl.constraints[param.Name.Name] = append(tmpl.constraints[param.Name.Name], class)
		}
	}
	if err := tmpl.collectFunctionWhereBounds(structs, ifaces, subst); err != nil {
		return nil, fmt.Errorf("%s:%d: %w", filename, lineOf(fn), err)
	}
	return tmpl, nil
}

func inferFreeGenerics(fn *ast.FunctionDefinition, bound []string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) {
	if fn == nil {
		return
	}
	known := map[string]bool{}
	for _, name := range bound {
		known[name] = true
	}
	for _, param := range fn.GenericParams {
		if param != nil && param.Name != nil {
			known[param.Name.Name] = true
		}
	}
	var visit func(ast.TypeExpression)
	visit = func(t ast.TypeExpression) {
		switch n := t.(type) {
		case *ast.SimpleTypeExpression:
			if n == nil || n.Name == nil || known[n.Name.Name] || knownTypeName(n.Name.Name, structs, ifaces) {
				return
			}
			known[n.Name.Name] = true
			fn.GenericParams = append(fn.GenericParams, ast.NewGenericParameter(ast.NewIdentifier(n.Name.Name), nil))
		case *ast.GenericTypeExpression:
			if n == nil {
				return
			}
			visit(n.Base)
			for _, arg := range n.Arguments {
				visit(arg)
			}
		case *ast.FunctionTypeExpression:
			if n == nil {
				return
			}
			for _, param := range n.ParamTypes {
				visit(param)
			}
			visit(n.ReturnType)
		case *ast.NullableTypeExpression:
			if n != nil {
				visit(n.InnerType)
			}
		case *ast.ResultTypeExpression:
			if n != nil {
				visit(n.InnerType)
			}
		case *ast.UnionTypeExpression:
			if n == nil {
				return
			}
			for _, member := range n.Members {
				visit(member)
			}
		}
	}
	for _, param := range fn.Params {
		if param != nil {
			visit(paramTypeExpr(param))
		}
	}
	visit(fn.ReturnType)
	for _, clause := range fn.WhereClause {
		if clause != nil {
			visit(clause.TypeParam)
		}
	}
}

func knownTypeName(name string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) bool {
	switch name {
	case "IoHandle", "ProcHandle", "bool", "char", "String", "string", "nil", "void", "Self", "Error", "Array", "Future", "Channel", "Mutex", "Grapheme", "Iterator", "IteratorEnd",
		"i8", "i16", "i32", "i64", "i128", "u8", "u16", "u32", "u64", "u128", "f32", "f64":
		return true
	}
	if structs != nil {
		if _, ok := structs[name]; ok {
			return true
		}
	}
	if ifaces != nil {
		if _, ok := ifaces[name]; ok {
			return true
		}
	}
	if structTemplates != nil {
		if _, ok := structTemplates[name]; ok {
			return true
		}
	}
	if unionTemplates != nil {
		if _, ok := unionTemplates[name]; ok {
			return true
		}
	}
	if compileUnions != nil {
		if _, ok := compileUnions[name]; ok {
			return true
		}
	}
	if typeAliases != nil {
		if _, ok := typeAliases[name]; ok {
			return true
		}
	}
	if aliasTemplates != nil {
		if _, ok := aliasTemplates[name]; ok {
			return true
		}
	}
	return false
}

func addWhereConstraints(where []*ast.WhereClauseConstraint, params []string, constraints map[string][]string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) error {
	known := map[string]bool{}
	for _, name := range params {
		known[name] = true
	}
	for _, clause := range where {
		if clause == nil {
			continue
		}
		name, ok := typeNameOf(clause.TypeParam)
		if !ok || !known[name] {
			return fmt.Errorf("where clause must name a type parameter")
		}
		for _, constraint := range clause.Constraints {
			class, err := constraintClass(constraint, structs, ifaces, subst)
			if err != nil {
				return err
			}
			constraints[name] = append(constraints[name], class)
		}
	}
	return nil
}

func collectMethodConstraints(fn *ast.FunctionDefinition, params []string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (map[string][]string, error) {
	constraints := map[string][]string{}
	byName := map[string]*ast.GenericParameter{}
	if fn != nil {
		for _, param := range fn.GenericParams {
			if param != nil && param.Name != nil {
				byName[param.Name.Name] = param
			}
		}
	}
	for _, name := range params {
		param := byName[name]
		if param == nil {
			continue
		}
		for _, constraint := range param.Constraints {
			if constraint == nil {
				continue
			}
			class, err := constraintClass(constraint, structs, ifaces, nil)
			if err != nil {
				return nil, err
			}
			constraints[name] = append(constraints[name], class)
		}
	}
	if fn == nil {
		return constraints, nil
	}
	if err := addWhereConstraints(fn.WhereClause, params, constraints, structs, ifaces, nil); err != nil {
		return nil, err
	}
	return constraints, nil
}

func specializeAll(filename string, fns []*fnSig, generics map[string]*fnSig, specs map[string]*fnSig, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) error {
	pending := append([]*fnSig{}, fns...)
	concrete := map[string]*fnSig{}
	if activeGlobals != nil && activeGlobals.home != nil {
		for name, fn := range activeGlobals.home.fnByName {
			concrete[name] = fn
		}
	}
	for _, fn := range fns {
		concrete[fn.name] = fn
	}
	for {
		for len(pending) > 0 {
			fn := pending[0]
			pending = pending[1:]
			state := &specState{
				file: filename, fn: fn, concrete: concrete, generics: generics,
				specs: specs, structs: structs, ifaces: ifaces,
			}
			if err := state.walkFn(); err != nil {
				return err
			}
			pending = append(pending, state.fresh...)
		}
		more, err := missingGenericImpls(filename, specs, structs, ifaces)
		if err != nil {
			return err
		}
		if len(more) == 0 {
			return nil
		}
		pending = append(pending, more...)
	}
}

type specState struct {
	file     string
	fn       *fnSig
	concrete map[string]*fnSig
	generics map[string]*fnSig
	specs    map[string]*fnSig
	structs  map[string]*structLayout
	ifaces   map[string]*ifaceLayout
	fresh    []*fnSig
}

func (w *specState) walkFn() error {
	if w.fn == nil || w.fn.fn == nil || w.fn.fn.Body == nil {
		return nil
	}
	defer enterFunctionTypes(w.fn)()
	if w.fn.home != nil {
		w.structs, w.ifaces = w.fn.home.structs, w.fn.home.ifaces
		w.concrete, w.generics = w.fn.home.fnByName, w.fn.home.generics
	}
	env := map[string]valType{}
	for i, param := range w.fn.fn.Params {
		name, err := paramIdent(param)
		if err != nil {
			return fmt.Errorf("%s:%d: %w", w.file, lineOf(param), err)
		}
		if i < len(w.fn.params) {
			env[name] = w.fn.params[i]
		}
	}
	return w.walkStmts(w.fn.fn.Body.Body, env)
}

func paramIdent(param *ast.FunctionParameter) (string, error) {
	if param == nil || param.Name == nil {
		return "", fmt.Errorf("missing parameter name")
	}
	switch name := param.Name.(type) {
	case *ast.Identifier:
		return name.Name, nil
	case *ast.TypedPattern:
		id, ok := name.Pattern.(*ast.Identifier)
		if !ok {
			return "", fmt.Errorf("parameter must be a plain name")
		}
		return id.Name, nil
	default:
		return "", fmt.Errorf("parameter must be a plain name")
	}
}

func (w *specState) walkStmts(stmts []ast.Statement, env map[string]valType) error {
	for _, stmt := range stmts {
		if err := w.walkStmt(stmt, env); err != nil {
			return err
		}
	}
	return nil
}

func (w *specState) walkStmt(stmt ast.Statement, env map[string]valType) error {
	switch n := stmt.(type) {
	case *ast.AssignmentExpression:
		if err := w.walkExpr(n.Right, env); err != nil {
			return err
		}
		if n.Operator == ast.AssignmentDeclare || isTypedTarget(n.Left) {
			if id, ok := n.Left.(*ast.Identifier); ok {
				if typ, err := w.exprType(n.Right, env); err == nil {
					env[id.Name] = typ
				}
			}
			if typed, ok := n.Left.(*ast.TypedPattern); ok {
				if id, ok := typed.Pattern.(*ast.Identifier); ok {
					if typ, err := resolveTypeEnv(typed.TypeAnnotation, w.structs, w.ifaces, w.fn.subst); err == nil {
						env[id.Name] = typ
					}
				}
			}
		}
	case *ast.IfExpression:
		if err := w.walkExpr(n.IfCondition, env); err != nil {
			return err
		}
		if n.IfBody != nil {
			if err := w.walkStmts(n.IfBody.Body, copyEnv(env)); err != nil {
				return err
			}
		}
		for _, clause := range n.ElseIfClauses {
			if err := w.walkExpr(clause.Condition, env); err != nil {
				return err
			}
			if clause.Body != nil {
				if err := w.walkStmts(clause.Body.Body, copyEnv(env)); err != nil {
					return err
				}
			}
		}
		if n.ElseBody != nil {
			return w.walkStmts(n.ElseBody.Body, copyEnv(env))
		}
	case *ast.WhileLoop:
		if err := w.walkExpr(n.Condition, env); err != nil {
			return err
		}
		if n.Body != nil {
			return w.walkStmts(n.Body.Body, copyEnv(env))
		}
	case *ast.BlockExpression:
		return w.walkStmts(n.Body, copyEnv(env))
	case *ast.ReturnStatement:
		return w.walkExpr(n.Argument, env)
	default:
		if expr, ok := stmt.(ast.Expression); ok {
			return w.walkExpr(expr, env)
		}
	}
	return nil
}

func isTypedTarget(left ast.AssignmentTarget) bool {
	_, ok := left.(*ast.TypedPattern)
	return ok
}

func copyEnv(env map[string]valType) map[string]valType {
	out := make(map[string]valType, len(env))
	for key, typ := range env {
		out[key] = typ
	}
	return out
}

func (w *specState) walkExpr(expr ast.Expression, env map[string]valType) error {
	if expr == nil {
		return nil
	}
	switch n := expr.(type) {
	case *ast.BinaryExpression:
		if err := w.walkExpr(n.Left, env); err != nil {
			return err
		}
		return w.walkExpr(n.Right, env)
	case *ast.UnaryExpression:
		return w.walkExpr(n.Operand, env)
	case *ast.FunctionCall:
		if mem, ok := n.Callee.(*ast.MemberAccessExpression); ok {
			if err := w.walkExpr(mem.Object, env); err != nil {
				return err
			}
			for _, arg := range n.Arguments {
				if err := w.walkExpr(arg, env); err != nil {
					return err
				}
			}
			id, ok := mem.Member.(*ast.Identifier)
			if !ok {
				return nil
			}
			obj, err := w.exprType(mem.Object, env)
			if err != nil {
				return nil
			}
			return w.noteGenericMethod(n, obj, id.Name, env)
		}
		for _, arg := range n.Arguments {
			if err := w.walkExpr(arg, env); err != nil {
				return err
			}
		}
		id, ok := n.Callee.(*ast.Identifier)
		if !ok {
			return nil
		}
		tmpl := w.generics[id.Name]
		if tmpl == nil {
			return nil
		}
		if len(tmpl.overloads) > 0 {
			return nil // The typed pass selects before demanding a specialization.
		}
		n = completeFunctionCall(tmpl, n, w.structs, w.ifaces, w.fn.subst)
		if len(n.Arguments) < len(tmpl.fn.Params) {
			return nil // Partial calls are specialized by the typed callable pass.
		}
		argTypes := make([]valType, len(n.Arguments))
		for i, arg := range n.Arguments {
			if untypedInteger(arg) || contextualCallArgument(arg) {
				return nil
			}
			typ, err := w.exprType(arg, env)
			if err != nil {
				// This early walk has only partial type facts. The typed
				// lowering pass validates the call and demands its specialization.
				return nil
			}
			if typ.kind == kindFuture {
				// Only typed call preparation knows whether the parameter
				// requests the handle or its observed payload.
				return nil
			}
			argTypes[i] = typ
		}
		_, err := w.demand(tmpl, n.TypeArguments, argTypes, n)
		var pending *pendingTypeArgument
		if errors.As(err, &pending) {
			return nil
		}
		return err
	case *ast.StructLiteral:
		for _, field := range n.Fields {
			if field != nil {
				if err := w.walkExpr(field.Value, env); err != nil {
					return err
				}
			}
		}
	case *ast.MemberAccessExpression:
		return w.walkExpr(n.Object, env)
	case *ast.IndexExpression:
		if err := w.walkExpr(n.Object, env); err != nil {
			return err
		}
		return w.walkExpr(n.Index, env)
	case *ast.ArrayLiteral:
		for _, element := range n.Elements {
			if err := w.walkExpr(element, env); err != nil {
				return err
			}
		}
	case *ast.IfExpression, *ast.BlockExpression, *ast.AssignmentExpression:
		return w.walkStmt(n.(ast.Statement), env)
	case *ast.MatchExpression:
		if err := w.walkExpr(n.Subject, env); err != nil {
			return err
		}
		for _, clause := range n.Clauses {
			if clause == nil {
				continue
			}
			if err := w.walkExpr(clause.Guard, env); err != nil {
				return err
			}
			if err := w.walkExpr(clause.Body, env); err != nil {
				return err
			}
		}
	case *ast.RescueExpression:
		if err := w.walkExpr(n.MonitoredExpression, env); err != nil {
			return err
		}
		for _, clause := range n.Clauses {
			if clause == nil {
				continue
			}
			if err := w.walkExpr(clause.Guard, env); err != nil {
				return err
			}
			if err := w.walkExpr(clause.Body, env); err != nil {
				return err
			}
		}
	case *ast.EnsureExpression:
		if err := w.walkExpr(n.TryExpression, env); err != nil {
			return err
		}
		if n.EnsureBlock != nil {
			return w.walkStmts(n.EnsureBlock.Body, env)
		}
	case *ast.PropagationExpression:
		return w.walkExpr(n.Expression, env)
	case *ast.UnwrapExpression:
		return w.walkExpr(n.Expression, env)
	case *ast.OrElseExpression:
		if err := w.walkExpr(n.Expression, env); err != nil {
			return err
		}
		if n.Handler != nil {
			return w.walkStmts(n.Handler.Body, env)
		}
	case *ast.SpawnExpression:
		return w.walkExpr(n.Expression, env)
	case *ast.AwaitExpression:
		return w.walkExpr(n.Expression, env)
	}
	return nil
}

func (w *specState) exprType(expr ast.Expression, env map[string]valType) (valType, error) {
	switch n := expr.(type) {
	case *ast.IntegerLiteral:
		return (&gen{}).integerLiteralType(n)
	case *ast.BooleanLiteral:
		return boolType(), nil
	case *ast.StringLiteral:
		return stringType(), nil
	case *ast.Identifier:
		typ, ok := env[n.Name]
		if !ok {
			return valType{}, fmt.Errorf("unknown name %s", n.Name)
		}
		return typ, nil
	case *ast.StructLiteral:
		if n.StructType == nil {
			return valType{}, fmt.Errorf("unknown struct")
		}
		var subst map[string]valType
		if w.fn != nil {
			subst = w.fn.subst
		}
		if len(n.TypeArguments) > 0 {
			applied := ast.NewGenericTypeExpression(ast.NewSimpleTypeExpression(n.StructType), n.TypeArguments)
			return resolveTypeEnv(applied, w.structs, w.ifaces, subst)
		}
		layout := structNamed(n.StructType.Name, w.structs, w.ifaces, subst)
		if layout == nil {
			return valType{}, fmt.Errorf("unknown struct")
		}
		return valType{kind: kindStruct, class: layout.className}, nil
	case *ast.FunctionCall:
		return w.callType(n, env)
	default:
		return valType{}, fmt.Errorf("cannot infer this argument")
	}
}

func (w *specState) callType(call *ast.FunctionCall, env map[string]valType) (valType, error) {
	if bridge, found, err := scalarKernelBridge(call, false); found || err != nil {
		return bridge.ret, err
	}
	if mem, ok := call.Callee.(*ast.MemberAccessExpression); ok {
		obj, err := w.exprType(mem.Object, env)
		if err != nil {
			return valType{}, err
		}
		id, ok := mem.Member.(*ast.Identifier)
		if !ok {
			return valType{}, fmt.Errorf("method name must be an identifier")
		}
		if err := w.noteGenericMethod(call, obj, id.Name, env); err != nil {
			return valType{}, err
		}
		argTypes := make([]valType, len(call.Arguments))
		for i, arg := range call.Arguments {
			typ, err := w.exprType(arg, env)
			if err != nil {
				methods, methodErr := methodsNamed(obj, id.Name, w.structs, w.ifaces)
				if methodErr != nil {
					return valType{}, methodErr
				}
				if len(methods) == 1 {
					break
				}
				return valType{}, err
			}
			argTypes[i] = typ
		}
		typ, err := methodResultFor(obj, id.Name, argTypes, call.TypeArguments, w.structs, w.ifaces, w.fn.subst)
		if err != nil {
			return valType{}, err
		}
		return typ, nil
	}
	id, ok := call.Callee.(*ast.Identifier)
	if !ok {
		return valType{}, fmt.Errorf("call target must be a function name")
	}
	if group := functionGroup(w.concrete[id.Name], w.generics[id.Name]); len(group) > 1 {
		g := &gen{file: w.file, fn: w.fn, fns: w.concrete, generics: w.generics, specs: w.specs,
			structs: w.structs, ifaces: w.ifaces, subst: w.fn.subst, bindings: map[string]binding{}}
		for name, typ := range env {
			g.bindings[name] = binding{typ: typ}
		}
		sig, _, err := g.namedFunction(w.concrete[id.Name], w.generics[id.Name], call)
		if err != nil {
			return valType{}, err
		}
		return sig.ret, nil
	}
	if tmpl := w.generics[id.Name]; tmpl != nil {
		call = completeFunctionCall(tmpl, call, w.structs, w.ifaces, w.fn.subst)
		argTypes := make([]valType, len(call.Arguments))
		for i, arg := range call.Arguments {
			typ, err := w.exprType(arg, env)
			if err != nil {
				return valType{}, err
			}
			argTypes[i] = typ
		}
		spec, err := w.demand(tmpl, call.TypeArguments, argTypes, call)
		if err != nil {
			return valType{}, err
		}
		if spec.inferReturn {
			return valType{}, fmt.Errorf("return type of %s is pending inference", spec.name)
		}
		return spec.ret, nil
	}
	sig := w.concrete[id.Name]
	if sig == nil {
		return valType{}, fmt.Errorf("unknown function %s", id.Name)
	}
	if sig.inferReturn {
		return valType{}, fmt.Errorf("return type of %s is pending inference", sig.name)
	}
	return sig.ret, nil
}

func (w *specState) demand(tmpl *fnSig, explicit []ast.TypeExpression, argTypes []valType, at ast.Node) (*fnSig, error) {
	var selections []callUsingSelection
	if call, ok := at.(*ast.FunctionCall); ok && len(call.Using) != 0 {
		g := &gen{file: w.file, fn: w.fn, aliases: aliasesOf(w.fn), structs: w.structs, ifaces: w.ifaces}
		var err error
		selections, err = g.resolveCallUsing(call)
		if err != nil {
			return nil, err
		}
	}
	bound, err := bindCallDictionaries(tmpl, explicit, argTypes, w.structs, w.ifaces, w.fn.subst, selections, tmpl.polyAmbient)
	if err != nil {
		return nil, fmt.Errorf("%s:%d: %w", w.file, lineOf(at), err)
	}
	if err := checkUnusedCallUsing(selections); err != nil {
		return nil, fmt.Errorf("%s:%d: %w", w.file, lineOf(at), err)
	}
	key := specJVM(specBase(tmpl), tmpl.typeParams, bound)
	if spec := w.specs[key]; spec != nil {
		return spec, nil
	}
	spec, err := buildSpec(tmpl, bound, w.structs, w.ifaces, key)
	if err != nil {
		return nil, fmt.Errorf("%s:%d: %w", w.file, lineOf(at), err)
	}
	w.specs[key] = spec
	w.fresh = append(w.fresh, spec)
	return spec, nil
}

func buildSpec(tmpl *fnSig, bound map[string]valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, key string) (*fnSig, error) {
	if tmpl.home != nil {
		defer enterFunctionTypes(tmpl)()
		structs, ifaces = tmpl.home.structs, tmpl.home.ifaces
	}
	params := make([]valType, len(tmpl.fn.Params))
	for i, param := range tmpl.fn.Params {
		_, typ, err := paramType(param, structs, valType{}, ifaces, bound)
		if err != nil {
			return nil, err
		}
		params[i] = typ
	}
	ret := valType{kind: kindVoid}
	if tmpl.fn.ReturnType != nil {
		var err error
		ret, err = resolveTypeEnv(tmpl.fn.ReturnType, structs, ifaces, bound)
		if err != nil {
			return nil, err
		}
	}
	copied := make(map[string]valType, len(bound))
	for name, typ := range bound {
		copied[name] = typ
	}
	return &fnSig{
		polyCaptures:   tmpl.polyCaptures,
		dynImports:     tmpl.dynImports,
		self:           tmpl.self,
		home:           tmpl.home,
		lexicalReturns: tmpl.lexicalReturns,
		inferReturn:    tmpl.fn.ReturnType == nil,
		name:           key,
		jvm:            key,
		params:         params,
		ret:            ret,
		desc:           methodDesc(params, ret),
		fn:             tmpl.fn,
		subst:          copied,
	}, nil
}

func bindCall(tmpl *fnSig, explicit []ast.TypeExpression, argTypes []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType, initial ...map[string]valType) (map[string]valType, error) {
	return bindCallDictionaries(tmpl, explicit, argTypes, structs, ifaces, subst, nil, initial...)
}

func bindCallDictionaries(tmpl *fnSig, explicit []ast.TypeExpression, argTypes []valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType, selections []callUsingSelection, initial ...map[string]valType) (map[string]valType, error) {
	callerGlobals := activeGlobals
	callerTypes, callerStructs := currentTypes(), structs
	if len(argTypes) != len(tmpl.fn.Params) {
		return nil, fmt.Errorf("function %s expects %d arguments", tmpl.name, len(tmpl.fn.Params))
	}
	isParam := map[string]bool{}
	for _, name := range tmpl.typeParams {
		isParam[name] = true
	}
	bound := map[string]valType{}
	if len(initial) > 0 {
		for name, typ := range initial[0] {
			if isParam[name] {
				typ.constructor = nil
			}
			bound[name] = typ
		}
	}
	if len(explicit) > 0 {
		names := sourceTypeParameters(tmpl)
		if len(explicit) != len(names) {
			return nil, fmt.Errorf("function %s expects %d type arguments", tmpl.name, len(names))
		}
		for i, arg := range explicit {
			typ, err := resolveTypeEnv(arg, structs, ifaces, subst)
			if err != nil {
				return nil, err
			}
			typ.constructor = nil
			bound[names[i]] = typ
		}
	}
	fixed := fixedGenericBindings(tmpl, bound, len(explicit))
	if tmpl.home != nil {
		previous := currentTypes()
		defer previous.activate()
		tmpl.home.types.activate()
		structs, ifaces = tmpl.home.structs, tmpl.home.ifaces
	}
	for i, param := range tmpl.fn.Params {
		got := argTypes[i]
		if len(fixed) > 0 {
			if expected, err := resolveTypeEnv(paramTypeExpr(param), structs, ifaces, fixed); err == nil {
				declared := currentTypes()
				callerTypes.activate()
				fits := fixedArgumentConversionAllowed(got, expected, callerStructs) && assignableType(got, expected, callerStructs)
				declared.activate()
				if fits {
					got = expected
				}
			}
		}
		if err := bindTypeExpr(paramTypeExpr(param), got, bound, isParam, structs, ifaces, subst); err != nil {
			return nil, err
		}
	}
	for _, name := range tmpl.typeParams {
		if _, ok := bound[name]; !ok {
			return nil, &pendingTypeArgument{name: name}
		}
	}
	dependent, err := tmpl.resolveDependentBounds(structs, ifaces, mergeSubst(subst, bound))
	if err != nil {
		return nil, err
	}
	for _, name := range tmpl.typeParams {
		got, ok := bound[name]
		if !ok {
			return nil, &pendingTypeArgument{name: name}
		}
		// The obligation is declared in the template, but its implementation
		// dictionary is selected at the call site and carried into specialization.
		activeGlobals = callerGlobals
		classes := append(append([]string(nil), tmpl.constraints[name]...), dependent[name]...)
		got, err := bindCallUsing(got, classes, structs, ifaces, selections)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		bound[name] = got
	}
	return bound, nil
}

func bindTypeExpr(t ast.TypeExpression, got valType, bound map[string]valType, isParam map[string]bool, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) error {
	if got.kind == kindNever {
		return nil // A transferred path contributes no type-argument evidence.
	}
	if name, ok := typeNameOf(t); ok && isParam[name] {
		got.constructor = nil // Ordinary parameters never acquire an HKT constructor.
		// Unit is the JVM value carrier for Able void, not a second Able type.
		if got.kind == kindUnit {
			got = valType{kind: kindVoid}
		}
		if prev, ok := bound[name]; ok {
			if prev.kind == kindUnit {
				prev = valType{kind: kindVoid}
			}
			if (prev.kind == kindFunc || !prev.same(got)) && sameCallableRepresentation(prev, got) && equivalentCallableMember(prev, got, structs) {
				canonicalPrev, canonicalGot := callableABIValue(prev), callableABIValue(got)
				if conflictingTypeEvidence(canonicalPrev, canonicalGot) || narrowsOpaqueTypeEvidence(canonicalPrev, canonicalGot) || narrowsOpaqueTypeEvidence(canonicalGot, canonicalPrev) {
					return fmt.Errorf("type parameter %s has conflicting captured interface implementations", name)
				}
				bound[name] = mergeTypeEvidence(canonicalPrev, canonicalGot)
				return nil
			}
			if !prev.same(got) && !typeImplementsClass(got, prev.class, structs) {
				return fmt.Errorf("type parameter %s has conflicting types", name)
			}
			if conflictingTypeEvidence(prev, got) {
				return fmt.Errorf("type parameter %s has conflicting captured interface implementations", name)
			}
			bound[name] = mergeTypeEvidence(prev, got)
			return nil
		}
		bound[name] = got
		return nil
	}
	if handled, err := bindAliasPattern(t, got, bound, isParam, structs, ifaces, subst); handled {
		return err
	}
	if handled, err := bindNestedType(t, got, bound, isParam, structs, ifaces, subst); handled {
		return err
	}
	merged := subst
	if len(bound) > 0 {
		merged = map[string]valType{}
		for key, typ := range subst {
			merged[key] = typ
		}
		for key, typ := range bound {
			merged[key] = typ
		}
	}
	expected, err := resolveTypeEnv(t, structs, ifaces, merged)
	if err != nil {
		return err
	}
	if !(got.kind == kindUnit && expected.kind == kindVoid) && !assignableType(got, expected, structs) {
		return argumentMismatch{expected}
	}
	return nil
}

// Most mismatches are discarded probes (implementation templates, overloads),
// so the message is formatted only when someone reads it.
type argumentMismatch struct{ expected valType }

func (err argumentMismatch) Error() string {
	return "argument does not match " + err.expected.descriptor()
}

func specBase(tmpl *fnSig) string {
	if tmpl.jvm != "" {
		return tmpl.jvm
	}
	return tmpl.name
}

func specJVM(name string, params []string, bound map[string]valType) string {
	var b strings.Builder
	b.WriteString(name)
	for _, param := range params {
		b.WriteByte('_')
		b.WriteString(typeKey(bound[param]))
		b.WriteString(dictionarySpecKey(bound[param]))
	}
	return b.String()
}

func typeKey(t valType) string {
	switch t.kind {
	case kindFunc:
		return callableSpecializationKey(t)
	case kindFuture:
		return strings.ReplaceAll(t.class, "/", "_") + "_" + typeKey(futurePayloadABI(t.futureResult()))
	case kindLong, kindWide:
		return t.integerName()
	case kindFloat:
		return "f32"
	case kindDouble:
		return "f64"
	case kindBool:
		return "bool"
	case kindString:
		return "String"
	case kindVoid:
		return "void"
	default:
		name := strings.ReplaceAll(t.class, "/", "_")
		if t.elem != nil {
			name += "_" + typeKey(*t.elem)
		}
		return name
	}
}

func (g *gen) specFor(tmpl *fnSig, call *ast.FunctionCall) (*fnSig, error) {
	argTypes, initial, err := g.specializationArgumentTypes(tmpl, call, tmpl.polyAmbient)
	if err != nil {
		return nil, err
	}
	subst := map[string]valType{}
	if g.fn != nil {
		subst = g.fn.subst
	}
	selections, err := g.resolveCallUsing(call)
	if err != nil {
		return nil, err
	}
	bound, err := bindCallDictionaries(tmpl, call.TypeArguments, argTypes, g.structs, g.ifaces, subst, selections, initial)
	if err != nil {
		return nil, g.fail(call, "%v", err)
	}
	if err := checkUnusedCallUsing(selections); err != nil {
		return nil, g.fail(call, "%v", err)
	}
	key := specJVM(specBase(tmpl), tmpl.typeParams, bound)
	spec := g.specs[key]
	if spec == nil {
		spec = allFunctionSpecs[key]
	}
	if spec == nil {
		var err error
		spec, err = buildSpec(tmpl, bound, g.structs, g.ifaces, key)
		if err != nil {
			return nil, g.fail(call, "%v", err)
		}
		g.specs[key] = spec
		allFunctionSpecs[key] = spec
		blanketPending = append(blanketPending, spec)
	}
	return spec, nil
}

func (g *gen) prepareGeneric(tmpl *fnSig, call *ast.FunctionCall) (*fnSig, error) {
	spec, err := g.specFor(tmpl, call)
	if err != nil {
		return nil, err
	}
	if _, err := g.functionReturn(spec); err != nil {
		return nil, err
	}
	if err := g.emitCallArguments(spec, call); err != nil {
		return nil, err
	}
	return spec, nil
}
