package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

type structMethodTemplate struct {
	structName       string
	static           bool
	typeParams       []string
	constraints      map[string][]string
	ownerConstraints map[string][]string
	fn               *ast.FunctionDefinition
}

var structMethodTemplates []structMethodTemplate
var structMethodInfos []methodInfo
var structMethodSeen map[string]unionMethodSpec

func acceptMethod(filename string, block *ast.MethodsDefinition, fn *ast.FunctionDefinition) ([]string, error) {
	expandMethodShorthand(fn)
	if fn == nil || fn.ID == nil || fn.Body == nil || len(fn.InferredGenericParams) > 0 {
		return nil, fmt.Errorf("%s:%d: this method is not lowered yet", filename, lineOf(block))
	}
	names := make([]string, 0, len(fn.GenericParams))
	for _, param := range fn.GenericParams {
		if param == nil || param.Name == nil {
			return nil, fmt.Errorf("%s:%d: this method is not lowered yet", filename, lineOf(block))
		}
		names = append(names, param.Name.Name)
	}
	return names, nil
}

func structMethodTemplateFor(structName, name string) (structMethodTemplate, bool) {
	return findStructMethod(structName, name, false)
}

func findStructMethod(structName, name string, static bool) (structMethodTemplate, bool) {
	for _, method := range structMethodTemplates {
		if method.structName == structName && method.static == static && method.fn != nil && method.fn.ID != nil && method.fn.ID.Name == name {
			return method, true
		}
	}
	return structMethodTemplate{}, false
}

// methodIsStatic reports a type-qualified function in a block for target:
// an instance method uses `fn #`, or its first parameter's type is written
// Self or resolves to the target (spec §9.3). An untyped self is a checker
// error and stays an instance method.
func methodIsStatic(fn *ast.FunctionDefinition, target ast.TypeExpression) bool {
	if fn == nil || fn.IsMethodShorthand {
		return fn == nil
	}
	if len(fn.Params) == 0 || fn.Params[0] == nil {
		return true
	}
	written := paramTypeExpr(fn.Params[0])
	if written == nil {
		id, ok := fn.Params[0].Name.(*ast.Identifier)
		return !ok || lexicalSourceName(id.Name) != "self"
	}
	base := written
	if generic, ok := base.(*ast.GenericTypeExpression); ok && generic != nil {
		base = generic.Base
	}
	if name, ok := typeNameOf(base); ok && name == "Self" {
		return false
	}
	return !appliesNominalTarget(expandPlainAliases(written, 0), expandPlainAliases(target, 0))
}

// appliesNominalTarget reports param equal to target, or a constructor target
// applied to further arguments (`Array T` in `methods Array`).
func appliesNominalTarget(param, target ast.TypeExpression) bool {
	if sameNominalType(param, target) {
		return true
	}
	if generic, ok := target.(*ast.GenericTypeExpression); ok && generic != nil {
		if _, bare := param.(*ast.SimpleTypeExpression); bare && sameNominalType(param, generic.Base) {
			// Omitted type arguments are inferred: `Wrap` for `Wrap T`.
			return true
		}
	}
	applied, ok := param.(*ast.GenericTypeExpression)
	if !ok || applied == nil {
		return false
	}
	base, prefix := target, []ast.TypeExpression(nil)
	if generic, ok := target.(*ast.GenericTypeExpression); ok && generic != nil {
		base, prefix = generic.Base, generic.Arguments
	}
	if !sameNominalType(applied.Base, base) || len(applied.Arguments) <= len(prefix) {
		return false
	}
	for i, arg := range prefix {
		if !sameNominalType(applied.Arguments[i], arg) {
			return false
		}
	}
	return true
}

func expandPlainAliases(expr ast.TypeExpression, depth int) ast.TypeExpression {
	if depth > 16 {
		return expr
	}
	switch t := expr.(type) {
	case *ast.SimpleTypeExpression:
		if t != nil && t.Name != nil {
			if target, ok := typeAliases[t.Name.Name]; ok && target != nil {
				return expandPlainAliases(target, depth+1)
			}
		}
	case *ast.GenericTypeExpression:
		if t == nil {
			return expr
		}
		args := make([]ast.TypeExpression, len(t.Arguments))
		for i, arg := range t.Arguments {
			args[i] = expandPlainAliases(arg, depth+1)
		}
		return &ast.GenericTypeExpression{Base: expandPlainAliases(t.Base, depth+1), Arguments: args}
	}
	return expr
}

func sameNominalType(a, b ast.TypeExpression) bool {
	switch x := a.(type) {
	case *ast.SimpleTypeExpression:
		y, ok := b.(*ast.SimpleTypeExpression)
		return ok && x != nil && y != nil && x.Name != nil && y.Name != nil && x.Name.Name == y.Name.Name
	case *ast.GenericTypeExpression:
		y, ok := b.(*ast.GenericTypeExpression)
		if !ok || x == nil || y == nil || len(x.Arguments) != len(y.Arguments) || !sameNominalType(x.Base, y.Base) {
			return false
		}
		for i := range x.Arguments {
			if !sameNominalType(x.Arguments[i], y.Arguments[i]) {
				return false
			}
		}
		return true
	}
	return false
}

func expandMethodShorthand(fn *ast.FunctionDefinition) {
	if fn == nil || !fn.IsMethodShorthand {
		return
	}
	fn.IsMethodShorthand = false
	self := ast.NewFunctionParameter(
		ast.NewIdentifier("self"),
		ast.NewSimpleTypeExpression(ast.NewIdentifier("Self")),
	)
	fn.Params = append([]*ast.FunctionParameter{self}, fn.Params...)
}

func selfCall(call *ast.FunctionCall) *ast.FunctionCall {
	if call == nil {
		return nil
	}
	member, ok := call.Callee.(*ast.ImplicitMemberExpression)
	if !ok || member == nil || member.Member == nil {
		return nil
	}
	copied := *call
	copied.Callee = &ast.MemberAccessExpression{Object: &ast.Identifier{Name: "self"}, Member: member.Member}
	return &copied
}

func (g *gen) emitImplicitMember(expr *ast.ImplicitMemberExpression) (valType, error) {
	if expr == nil || expr.Member == nil {
		return valType{}, g.fail(expr, "implicit member is missing a name")
	}
	bound, ok := g.bindings["self"]
	if !ok || bound.typ.kind != kindStruct {
		return valType{}, g.fail(expr, "#%s requires self", expr.Member.Name)
	}
	g.load(bound.slot, bound.typ)
	access := &ast.MemberAccessExpression{Member: expr.Member}
	return g.emitLoadedMember(access, bound.typ)
}

func (g *gen) implicitMemberType(expr *ast.ImplicitMemberExpression) (valType, error) {
	if expr == nil || expr.Member == nil {
		return valType{}, g.fail(expr, "implicit member is missing a name")
	}
	bound, ok := g.bindings["self"]
	if !ok || bound.typ.kind != kindStruct {
		return valType{}, g.fail(expr, "#%s requires self", expr.Member.Name)
	}
	access := &ast.MemberAccessExpression{Member: expr.Member}
	return g.loadedMemberType(bound.typ, access)
}

func ownerBoundError(subst map[string]valType, self valType, constraints map[string][]string, structs map[string]*structLayout) error {
	for name, classes := range constraints {
		got, ok := subst[name]
		if name == "Self" {
			got = self
			ok = self.kind != kindVoid && self.kind != kindNever
		}
		if !ok {
			return fmt.Errorf("where clause must name a type parameter")
		}
		for _, class := range classes {
			if !typeImplementsClass(got, class, structs) {
				return fmt.Errorf("%s does not implement %s (%s = %s)", got, interfaceLabel(class), name, got)
			}
		}
	}
	return nil
}

func mergeSubst(base, extra map[string]valType) map[string]valType {
	bound := map[string]valType{}
	for name, typ := range base {
		bound[name] = typ
	}
	for name, typ := range extra {
		bound[name] = typ
	}
	return bound
}

func resolveMethodReturn(ret ast.TypeExpression, self valType, structs map[string]*structLayout, ifaces map[string]*ifaceLayout, subst map[string]valType) (valType, error) {
	if ret == nil {
		return valType{kind: kindVoid}, nil
	}
	if simple, ok := ret.(*ast.SimpleTypeExpression); ok && simple.Name != nil && simple.Name.Name == "Self" {
		if self.kind == kindVoid || self.kind == kindNever {
			return valType{}, fmt.Errorf("Self is only valid on a method")
		}
		return self, nil
	}
	return resolveTypeEnv(ret, structs, ifaces, mergeSubst(subst, map[string]valType{"Self": self}))
}

func (g *gen) structMethodType(obj valType, name string, args []ast.Expression, typeArgs []ast.TypeExpression) (valType, bool, error) {
	layout := g.layoutByClass(obj.class)
	if layout == nil {
		return valType{}, false, nil
	}
	method, ok := structMethodTemplateFor(layout.name, name)
	if !ok {
		return valType{}, false, nil
	}
	fn := method.fn
	if len(args) != len(fn.Params)-1 {
		return valType{}, true, g.fail(fn, "method %s expects %d arguments", name, len(fn.Params)-1)
	}
	extra, err := g.methodTypeArgs(method.typeParams, method.constraints, typeArgs, fn.Params, args, fn)
	if err != nil {
		return valType{}, true, err
	}
	self := valType{kind: kindStruct, class: layout.className}
	if err := ownerBoundError(layout.subst, self, method.ownerConstraints, g.structs); err != nil {
		return valType{}, true, g.fail(fn, "%v", err)
	}
	ret, err := resolveMethodReturn(fn.ReturnType, self, g.structs, g.ifaces, mergeSubst(layout.subst, extra))
	if err != nil {
		return valType{}, true, err
	}
	return ret, true, nil
}

func (g *gen) methodTypeArgs(typeParams []string, constraints map[string][]string, typeArgs []ast.TypeExpression, params []*ast.FunctionParameter, args []ast.Expression, at ast.Node) (map[string]valType, error) {
	if len(typeParams) == 0 {
		if len(typeArgs) > 0 {
			return nil, g.fail(at, "this method does not take type arguments")
		}
		return nil, nil
	}
	if len(typeArgs) > 0 && len(typeArgs) != len(typeParams) {
		return nil, g.fail(at, "this method expects %d type arguments", len(typeParams))
	}
	if len(typeArgs) == len(typeParams) {
		extra := make(map[string]valType, len(typeParams))
		for i, name := range typeParams {
			typ, err := g.typeOf(typeArgs[i])
			if err != nil {
				return nil, err
			}
			for _, class := range constraints[name] {
				if !typeImplementsClass(typ, class, g.structs) {
					return nil, g.fail(at, "%s does not implement %s (%s = %s)", typ, interfaceLabel(class), name, typ)
				}
			}
			extra[name] = typ
		}
		return extra, nil
	}
	subst := map[string]valType{}
	if g.fn != nil {
		subst = g.fn.subst
	}
	isParam := map[string]bool{}
	for _, name := range typeParams {
		isParam[name] = true
	}
	bound := map[string]valType{}
	valueParams := params
	if len(params) == len(args)+1 {
		valueParams = params[1:]
	}
	for i, param := range valueParams {
		typ, err := g.inferType(args[i])
		if err != nil {
			return nil, err
		}
		if err := bindTypeExpr(paramTypeExpr(param), typ, bound, isParam, g.structs, g.ifaces, subst); err != nil {
			return nil, g.fail(at, "%v", err)
		}
	}
	extra := map[string]valType{}
	for _, name := range typeParams {
		got, ok := bound[name]
		if !ok {
			return nil, g.fail(at, "%v", &uninferredTypeArgument{name: name, callee: calleeName(at)})
		}
		for _, class := range constraints[name] {
			if !typeImplementsClass(got, class, g.structs) {
				return nil, g.fail(at, "%s does not implement %s (%s = %s)", got, interfaceLabel(class), name, got)
			}
		}
		extra[name] = got
	}
	return extra, nil
}

func (g *gen) ensureStructMethod(layout *structLayout, fn *ast.FunctionDefinition, typeParams []string, extra map[string]valType, ownerConstraints map[string][]string) (unionMethodSpec, error) {
	if structMethodSeen == nil {
		structMethodSeen = map[string]unionMethodSpec{}
	}
	suffix := ""
	for _, name := range typeParams {
		suffix += "_" + variantKey(extra[name])
	}
	key := layout.className + "." + fn.ID.Name + suffix
	if spec, ok := structMethodSeen[key]; ok {
		return spec, nil
	}
	self := valType{kind: kindStruct, class: layout.className}
	if err := ownerBoundError(layout.subst, self, ownerConstraints, g.structs); err != nil {
		return unionMethodSpec{}, g.fail(fn, "%v", err)
	}
	bound := mergeSubst(layout.subst, extra)
	params := make([]valType, 0, len(fn.Params))
	for _, param := range fn.Params {
		_, typ, err := paramType(param, g.structs, self, g.ifaces, bound)
		if err != nil {
			return unionMethodSpec{}, err
		}
		params = append(params, typ)
	}
	ret := valType{kind: kindVoid}
	if fn.ReturnType != nil {
		var err error
		ret, err = resolveMethodReturn(fn.ReturnType, self, g.structs, g.ifaces, bound)
		if err != nil {
			return unionMethodSpec{}, err
		}
	}
	spec := unionMethodSpec{
		jvm:    "m_" + strings.TrimPrefix(layout.className, "able/prog/S_") + "_" + fn.ID.Name + suffix,
		desc:   methodDesc(params, ret),
		ret:    ret,
		params: params,
	}
	structMethodSeen[key] = spec
	sig := &fnSig{
		name:   fn.ID.Name,
		jvm:    spec.jvm,
		params: params,
		ret:    ret,
		desc:   spec.desc,
		fn:     fn,
		self:   self,
		subst:  bound,
	}
	info, err := emitFunction(g.file, g.a.pool, sig, g.fns, g.spawns, g.structs, g.arrays, g.ifaces, g.generics, g.specs)
	if err != nil {
		delete(structMethodSeen, key)
		return unionMethodSpec{}, err
	}
	structMethodInfos = append(structMethodInfos, info)
	return spec, nil
}

func (g *gen) emitStructMethod(obj valType, name string, args []ast.Expression, typeArgs []ast.TypeExpression, at ast.Node) (valType, bool, error) {
	layout := g.layoutByClass(obj.class)
	if layout == nil {
		return valType{}, false, nil
	}
	method, ok := structMethodTemplateFor(layout.name, name)
	if !ok {
		return valType{}, false, nil
	}
	fn := method.fn
	if len(args) != len(fn.Params)-1 {
		return valType{}, true, g.fail(at, "method %s expects %d arguments", name, len(fn.Params)-1)
	}
	extra, err := g.methodTypeArgs(method.typeParams, method.constraints, typeArgs, fn.Params, args, at)
	if err != nil {
		return valType{}, true, err
	}
	spec, err := g.ensureStructMethod(layout, fn, method.typeParams, extra, method.ownerConstraints)
	if err != nil {
		return valType{}, true, err
	}
	for i, arg := range args {
		// Method arguments take their parameter type as the expected type
		// (§7.1.4), as free-function arguments do.
		want := spec.params[i+1]
		typ, err := g.emitExpected(arg, want)
		if err != nil {
			return valType{}, true, err
		}
		typ, err = g.fitUnion(typ, want)
		if err != nil {
			return valType{}, true, err
		}
		if !g.assignable(typ, want) {
			return valType{}, true, g.fail(arg, "argument %d has the wrong type", i+1)
		}
	}
	g.a.invoke(0xb8, programClass, spec.jvm, spec.desc, false)
	return spec.ret, true, nil
}

func (g *gen) staticStructCallType(mem *ast.MemberAccessExpression, call *ast.FunctionCall) (valType, bool, error) {
	defer g.atStaticSite(mem)()
	id, ok := mem.Object.(*ast.Identifier)
	member, okMember := mem.Member.(*ast.Identifier)
	if !ok || !okMember || mem.Safe {
		return valType{}, false, nil
	}
	if b, bound := g.lookupBinding(id.Name); bound && b.typ.kind != kindDefinition {
		return valType{}, false, nil
	}
	if sig, found, err := g.declaredStaticTarget(id.Name, member.Name, call.Arguments, call.TypeArguments); found || err != nil {
		if err != nil {
			return valType{}, true, err
		}
		return sig.ret, true, nil
	}
	if sig, found, err := g.staticInterfaceImpl(id.Name, member.Name, call.Arguments, call.TypeArguments, mem); found || err != nil {
		if err != nil {
			return valType{}, true, err
		}
		return sig.ret, true, nil
	}
	typ, ok, err := g.staticStructMethodType(id.Name, member.Name, call.Arguments, call.TypeArguments, mem)
	if ok || err != nil {
		return typ, ok, err
	}
	return g.staticUnionMethodType(id.Name, member.Name, call.Arguments, call.TypeArguments, mem)
}

func (g *gen) staticStructMethodType(structName, name string, args []ast.Expression, typeArgs []ast.TypeExpression, at ast.Node) (valType, bool, error) {
	if sig, found, err := g.staticMethodTarget(structName, name, args, typeArgs); found || err != nil {
		if err != nil {
			return valType{}, true, err
		}
		return sig.ret, true, nil
	}
	layout := g.namedStruct(structName)
	if layout == nil {
		return g.genericStaticMethodType(structName, name, args, typeArgs, at)
	}
	method, ok := findStructMethod(layout.name, name, true)
	if !ok {
		return valType{}, false, nil
	}
	fn := method.fn
	if len(args) != len(fn.Params) {
		return valType{}, true, g.fail(at, "method %s expects %d arguments", name, len(fn.Params))
	}
	extra, err := g.methodTypeArgs(method.typeParams, method.constraints, typeArgs, fn.Params, args, at)
	if err != nil {
		return valType{}, true, err
	}
	self := valType{kind: kindStruct, class: layout.className}
	if err := ownerBoundError(layout.subst, self, method.ownerConstraints, g.structs); err != nil {
		return valType{}, true, g.fail(at, "%v", err)
	}
	ret, err := resolveMethodReturn(fn.ReturnType, self, g.structs, g.ifaces, mergeSubst(layout.subst, extra))
	if err != nil {
		return valType{}, true, err
	}
	return ret, true, nil
}

func (g *gen) emitStaticStructCall(mem *ast.MemberAccessExpression, name string, args []ast.Expression, typeArgs []ast.TypeExpression) (valType, bool, error) {
	defer g.atStaticSite(mem)()
	id, ok := mem.Object.(*ast.Identifier)
	if !ok || mem.Safe {
		return valType{}, false, nil
	}
	if b, bound := g.lookupBinding(id.Name); bound && b.typ.kind != kindDefinition {
		return valType{}, false, nil
	}
	if typ, found, err := g.emitDeclaredStaticTarget(id.Name, name, args, typeArgs); found || err != nil {
		return typ, found, err
	}
	if sig, found, err := g.staticInterfaceImpl(id.Name, name, args, typeArgs, mem); found || err != nil {
		if err != nil {
			return valType{}, true, err
		}
		for i, arg := range completeCallArguments(sig.params, args) {
			got, err := g.emitExpected(arg, sig.params[i])
			if err != nil {
				return valType{}, true, err
			}
			if err := g.coerce(got, sig.params[i], arg); err != nil {
				return valType{}, true, err
			}
		}
		g.a.invoke(0xb8, programClass, sig.jvm, sig.desc, false)
		return sig.ret, true, nil
	}
	layout := g.namedStruct(id.Name)
	if typ, found, err := g.emitStaticMethodTarget(id.Name, name, args, typeArgs); found || err != nil {
		return typ, found, err
	}
	if layout == nil {
		typ, ok, err := g.emitGenericStaticCall(mem, id.Name, name, args, typeArgs)
		if ok || err != nil {
			return typ, ok, err
		}
		return g.emitStaticUnionCall(id.Name, name, args, typeArgs, mem)
	}
	method, ok := findStructMethod(layout.name, name, true)
	if !ok {
		if _, instance := findStructMethod(layout.name, name, false); instance {
			return valType{}, true, g.fail(mem, "%s.%s needs a value", id.Name, name)
		}
		return valType{}, false, nil
	}
	fn := method.fn
	if len(args) != len(fn.Params) {
		return valType{}, true, g.fail(mem, "method %s expects %d arguments", name, len(fn.Params))
	}
	extra, err := g.methodTypeArgs(method.typeParams, method.constraints, typeArgs, fn.Params, args, mem)
	if err != nil {
		return valType{}, true, err
	}
	spec, err := g.ensureStructMethod(layout, fn, method.typeParams, extra, method.ownerConstraints)
	if err != nil {
		return valType{}, true, err
	}
	for i, arg := range args {
		typ, err := g.emitExpected(arg, spec.params[i])
		if err != nil {
			return valType{}, true, err
		}
		if !g.assignable(typ, spec.params[i]) {
			return valType{}, true, g.fail(arg, "argument %d has the wrong type", i+1)
		}
	}
	g.a.invoke(0xb8, programClass, spec.jvm, spec.desc, false)
	return spec.ret, true, nil
}

func (g *gen) genericStaticMethodType(structName, name string, args []ast.Expression, typeArgs []ast.TypeExpression, at ast.Node) (valType, bool, error) {
	tmpl := structTemplates[structName]
	if tmpl == nil {
		return valType{}, false, nil
	}
	method, ok := findStructMethod(tmpl.name, name, true)
	if !ok {
		if _, instance := findStructMethod(tmpl.name, name, false); instance {
			return valType{}, true, g.fail(at, "%s.%s needs a value", structName, name)
		}
		return valType{}, false, nil
	}
	layout, extra, err := g.prepareStaticGeneric(tmpl, method, args, typeArgs, at)
	if err != nil {
		return valType{}, true, err
	}
	self := valType{kind: kindStruct, class: layout.className}
	if err := ownerBoundError(layout.subst, self, method.ownerConstraints, g.structs); err != nil {
		return valType{}, true, g.fail(at, "%v", err)
	}
	ret, err := resolveMethodReturn(method.fn.ReturnType, self, g.structs, g.ifaces, mergeSubst(layout.subst, extra))
	if err != nil {
		return valType{}, true, err
	}
	return ret, true, nil
}

func (g *gen) emitGenericStaticCall(mem *ast.MemberAccessExpression, structName, name string, args []ast.Expression, typeArgs []ast.TypeExpression) (valType, bool, error) {
	tmpl := structTemplates[structName]
	if tmpl == nil {
		return valType{}, false, nil
	}
	method, ok := findStructMethod(tmpl.name, name, true)
	if !ok {
		if _, instance := findStructMethod(tmpl.name, name, false); instance {
			return valType{}, true, g.fail(mem, "%s.%s needs a value", structName, name)
		}
		return valType{}, false, nil
	}
	layout, extra, err := g.prepareStaticGeneric(tmpl, method, args, typeArgs, mem)
	if err != nil {
		return valType{}, true, err
	}
	spec, err := g.ensureStructMethod(layout, method.fn, method.typeParams, extra, method.ownerConstraints)
	if err != nil {
		return valType{}, true, err
	}
	for i, arg := range args {
		typ, err := g.emitExpected(arg, spec.params[i])
		if err != nil {
			return valType{}, true, err
		}
		if !g.assignable(typ, spec.params[i]) {
			return valType{}, true, g.fail(arg, "argument %d has the wrong type", i+1)
		}
	}
	g.a.invoke(0xb8, programClass, spec.jvm, spec.desc, false)
	return spec.ret, true, nil
}

func (g *gen) prepareStaticGeneric(tmpl *structTemplate, method structMethodTemplate, args []ast.Expression, typeArgs []ast.TypeExpression, at ast.Node) (*structLayout, map[string]valType, error) {
	fn := method.fn
	if fn == nil || fn.ID == nil || len(args) != len(fn.Params) {
		count := 0
		if fn != nil {
			count = len(fn.Params)
		}
		return nil, nil, g.fail(at, "method expects %d arguments", count)
	}
	owner := map[string]bool{}
	for _, name := range tmpl.typeParams {
		owner[name] = true
	}
	methodParams := make([]string, 0, len(method.typeParams))
	for _, name := range method.typeParams {
		if !owner[name] {
			methodParams = append(methodParams, name)
		}
	}
	all := append(append([]string{}, tmpl.typeParams...), methodParams...)
	extra, err := g.methodTypeArgs(all, method.constraints, typeArgs, fn.Params, args, at)
	if err != nil {
		return nil, nil, err
	}
	if extra == nil {
		extra = map[string]valType{}
	}
	structArgs := make([]valType, len(tmpl.typeParams))
	for i, name := range tmpl.typeParams {
		structArgs[i] = extra[name]
	}
	layout, err := instantiateStruct(tmpl, structArgs, g.structs, g.ifaces)
	if err != nil {
		return nil, nil, g.fail(at, "%v", err)
	}
	methodExtra := map[string]valType{}
	for _, name := range methodParams {
		methodExtra[name] = extra[name]
	}
	return layout, methodExtra, nil
}
