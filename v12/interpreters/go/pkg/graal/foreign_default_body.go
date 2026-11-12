package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Lower a proven forwarding body directly. Looking up ordinary UFCS/inherent
// candidates here would re-select a method instead of using the captured slot.
func (g *gen) emitForeignDefaultBody(pool *constPool, sig *fnSig, template ifaceMethod, iface *ifaceLayout) (methodInfo, error) {
	a := newAssembler(pool)
	bindings := map[string]binding{}
	next := 0
	for index, param := range sig.params {
		name, err := paramIdent(sig.fn.Params[index])
		if err != nil {
			return methodInfo{}, err
		}
		bindings[name] = binding{slot: next, typ: param}
		a.noteLocal(next, param.vinfo())
		next += param.slots()
	}
	context := g.callableConversionContext(a, next)
	context.fn, context.bindings = sig, bindings
	context.file = sourceFile(sig.fn, g.file)
	a.iconst(0)
	a.istore(context.scratchInt)
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	for index := 0; index < tempCount; index++ {
		a.lconst(0)
		a.lstore(context.tempBase + 2*index)
	}
	terminated := false
	for index, stmt := range template.sig.DefaultImpl.Body {
		var expr ast.Expression
		returned := false
		if node, ok := stmt.(*ast.ReturnStatement); ok {
			expr, returned = node.Argument, true
		} else {
			expr, _ = stmt.(ast.Expression)
		}
		last := returned || index == len(template.sig.DefaultImpl.Body)-1
		want := valType{kind: kindVoid}
		if last {
			want = sig.ret
		}
		if expr == nil {
			if want.kind != kindVoid {
				return methodInfo{}, fmt.Errorf("closed default needs a return value")
			}
		} else if err := context.emitForeignDefaultExpression(expr, want, iface); err != nil {
			return methodInfo{}, err
		}
		if last {
			context.rawReturn(sig.ret)
			terminated = true
			break
		}
	}
	if !terminated {
		if sig.ret.kind != kindVoid {
			return methodInfo{}, fmt.Errorf("closed default needs a value")
		}
		a.retV()
	}
	return a.finish(0x0009, sig.jvm, sig.desc)
}

func (g *gen) emitForeignDefaultExpression(expr ast.Expression, want valType, iface *ifaceLayout) error {
	defer g.source(expr)()
	var got valType
	if call, ok := expr.(*ast.FunctionCall); ok {
		name := ""
		switch callee := call.Callee.(type) {
		case *ast.MemberAccessExpression:
			name = callee.Member.(*ast.Identifier).Name
		case *ast.ImplicitMemberExpression:
			name = callee.Member.Name
		}
		var method *ifaceMethod
		slotIndex := 0
		for index, slot := range interfaceBridgeSlots(iface) {
			if slot.name == name && slot.specialization == "" {
				copy := slot
				method, slotIndex = &copy, index
			}
		}
		if method == nil || len(method.params) != len(call.Arguments) {
			return fmt.Errorf("captured default method %s is unavailable", name)
		}
		g.a.aload(0)
		for index, arg := range call.Arguments {
			if err := g.emitForeignDefaultExpression(arg, method.params[index], iface); err != nil {
				return err
			}
		}
		desc := methodDesc(append([]valType{{kind: kindStruct, class: foreignViewClass}}, method.params...), method.ret)
		g.a.invokeDynamicIndex(g.a.pool.foreignInterfaceCallIndex(slotIndex, desc), desc)
		got = method.ret
	} else if id, ok := expr.(*ast.Identifier); ok && id.Name != "void" {
		parameter, present := g.bindings[id.Name]
		if !present || parameter.slot == 0 {
			return fmt.Errorf("closed default references an uncaptured value")
		}
		g.load(parameter.slot, parameter.typ)
		got = parameter.typ
	} else {
		var err error
		got, err = g.emitExpected(expr, want)
		if err != nil {
			return err
		}
	}
	if want.kind == kindVoid {
		g.discard(got)
		return nil
	}
	return g.coerce(got, want, expr)
}
