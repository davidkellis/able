package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) explicitImplementationFunction(expr ast.Expression, args []ast.Expression, explicit []ast.TypeExpression) (*fnSig, bool, error) {
	member, ok := expr.(*ast.MemberAccessExpression)
	if !ok || member.Safe {
		return nil, false, nil
	}
	if sig, found := g.errorQualifiedFunction(member); found {
		return sig, true, nil
	}
	selection, found, err := g.explicitImplementationSelection(member.Object, member.Member, args)
	if !found || err != nil {
		return nil, found, err
	}
	name, ok := member.Member.(*ast.Identifier)
	if !ok {
		return nil, true, g.fail(member, "implementation member must be a name")
	}
	dictionary, target := selection.dictionary, selection.target
	if selection.qualified {
		for _, methods := range [][]ifaceMethod{dictionary.methods, dictionary.genericMethods} {
			for _, method := range methods {
				if method.name == name.Name && method.static {
					return nil, true, g.fail(expr, "interface statics require a concrete type or named implementation")
				}
			}
		}
	}
	if selection.dynamic {
		return g.qualifiedViewMethod(dictionary, name.Name, target, args, explicit, expr)
	}
	layout := implementationOwnerLayout(target, dictionary, g.structs)
	if layout == nil {
		return nil, true, g.fail(expr, "implementation has no receiver layout")
	}
	// `Base.what(x)` is the method of Base, also if x has a derived
	// interface's implementation, which declares another one.
	selected := name.Name
	if selection.want != nil {
		selected = methodSeenAs(dictionary, selection.want, name.Name)
	}
	specialization := ""
	for _, method := range layout.genericImpls {
		if method.via != dictionary || method.method.name != selected {
			continue
		}
		parameterTypes, err := g.namedMethodArgumentTypes(method.method, args, explicit, target)
		if err != nil {
			return nil, true, err
		}
		template := method.method
		template.ifaceSubst = interfaceSelfBindings(template.owner, target, template.ifaceSubst)
		concrete, err := g.specializeExplicitMethod(template, explicit, parameterTypes, expr)
		if err != nil {
			return nil, true, err
		}
		specialization = concrete.specialization
		break
	}
	if specialization == "" && len(explicit) > 0 {
		return nil, true, g.fail(expr, "method %s does not take type arguments", name.Name)
	}
	for _, method := range layout.methodImpls {
		if method.iface != dictionary || method.method.name != selected || method.method.specialization != specialization {
			continue
		}
		return g.namedMethodAdapter(method, target), true, nil
	}
	return nil, true, g.fail(expr, "selected implementation has no method %s", name.Name)
}

func (g *gen) namedMethodArgumentTypes(method ifaceMethod, args []ast.Expression, explicit []ast.TypeExpression, target valType) ([]valType, error) {
	if types, known, err := g.contextualNamedMethodArguments(method, args, explicit, target); known || err != nil {
		return types, err
	}
	offset := 1
	if method.static {
		offset = 0
	}
	full := len(method.sig.Params)
	types := make([]valType, 0, full)
	for _, arg := range args {
		typ, err := g.inferType(arg)
		if err != nil {
			return nil, err
		}
		types = append(types, typ)
	}
	if len(types) < full && g.hinted && g.hint.kind == kindFunc {
		types = append(types, functionShape(g.hint).params...)
	}
	if len(types) != full {
		return nil, g.fail(method.sig, "generic named method %s needs complete argument type evidence", method.name)
	}
	return types[offset:], nil
}

// This adapter exposes the concrete signature while a default's JVM body can
// receive its captured interface view. That conversion selects this exact site.
func (g *gen) namedMethodAdapter(method boundMethod, target valType) *fnSig {
	key := "explicit_view_" + strings.ReplaceAll(method.iface.className, "/", "_") + "_" + interfaceMethodJVM(method.method)
	if method.sig != nil {
		key = "explicit_" + method.sig.jvm
	}
	if sig := allFunctionSpecs[key]; sig != nil {
		return sig
	}
	params := append([]valType{target}, method.method.params...)
	ret := method.method.ret
	if method.sig != nil {
		params = append([]valType(nil), method.sig.params...)
		ret = method.sig.ret
	}
	if !method.method.static {
		params[0] = target
		if method.method.selfRet {
			ret = target
		}
	}
	definition := &ast.FunctionDefinition{ID: ast.ID(key)}
	for i, typ := range params {
		expr, _ := typeExprOf(typ)
		definition.Params = append(definition.Params, ast.Param(fmt.Sprintf("arg%d", i), expr))
	}
	bound := method
	sig := &fnSig{name: key, jvm: key, params: params, ret: ret, desc: methodDesc(params, ret),
		fn: definition, namedMethod: &bound}
	allFunctionSpecs[key] = sig
	blanketPending = append(blanketPending, sig)
	return sig
}

func emitNamedImplementationAdapter(pool *constPool, fn *fnSig, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) (methodInfo, error) {
	a := newAssembler(pool)
	method := fn.namedMethod
	slot := 0
	for _, typ := range fn.params {
		a.noteLocal(slot, typ.vinfo())
		slot += typ.slots()
	}
	g := &gen{a: a, structs: structs, ifaces: ifaces, scratchObj: slot}
	if method.sig == nil {
		slot = 0
		for _, typ := range fn.params {
			loadNative(a, slot, typ)
			slot += typ.slots()
		}
		a.invokeInterfaceMethod(method.iface, method.method)
		if method.method.selfRet && !method.method.ret.same(fn.ret) {
			a.checkcast(fn.ret.class)
		}
		returnPartialValue(a, fn.ret)
		return a.finish(0x0009, fn.jvm, fn.desc)
	}
	slot = 0
	for i, typ := range fn.params {
		loadNative(a, slot, typ)
		slot += typ.slots()
		if i == 0 && !method.method.static {
			typ.dictionaries = []*ifaceLayout{method.iface}
		}
		if err := g.coerce(typ, method.sig.params[i], fn.fn); err != nil {
			return methodInfo{}, err
		}
	}
	a.invoke(0xb8, programClass, method.sig.jvm, method.sig.desc, false)
	if method.method.selfRet && !method.sig.ret.same(fn.ret) {
		if err := g.unwrapInterfaceSelf(fn.ret, method.sig.params[0], fn.fn); err != nil {
			return methodInfo{}, err
		}
	}
	returnPartialValue(a, fn.ret)
	return a.finish(0x0009, fn.jvm, fn.desc)
}
