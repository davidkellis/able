package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) genericLambdaForShape(typ, want valType, at ast.Node) (*fnSig, error) {
	shape, known := knownFunctionShape(want)
	if !known {
		return nil, g.fail(at, "generic closure does not match callable context")
	}
	sig, err := g.genericLambdaForInputs(typ, shape.params, &shape.ret, at)
	if err != nil {
		return nil, err
	}
	if !equivalentCallableMember(valueType(sig.ret), valueType(shape.ret), g.structs) {
		return nil, g.fail(at, "generic closure result does not match callable context")
	}
	return sig, nil
}

// genericLambdaForInputs instantiates a generic closure for its parameter
// types; a nil ret leaves the result to the instantiation.
func (g *gen) genericLambdaForInputs(typ valType, params []valType, ret *valType, at ast.Node) (*fnSig, error) {
	plan := genericLambdaPlanForType(typ)
	if plan == nil || len(params) != len(plan.template.fn.Params) {
		return nil, g.fail(at, "generic closure does not match callable context")
	}
	// Reuse call inference so the result can bind a parameter absent from the
	// input list, and concrete inputs constrain contexts in the ordinary order.
	saved, hint, hinted := g.overlay, g.hint, g.hinted
	defer func() { g.overlay, g.hint, g.hinted = saved, hint, hinted }()
	call := &ast.FunctionCall{}
	for i, typ := range params {
		name := fmt.Sprintf("$poly_argument_%d", i)
		g.overlay = g.withOverlay(name, binding{typ: typ})
		call.Arguments = append(call.Arguments, ast.ID(name))
	}
	g.hinted = ret != nil
	if ret != nil {
		g.hint = *ret
	}
	types, bound, err := g.specializationArgumentTypes(plan.template, call, plan.ambient)
	if err == nil {
		bound, err = bindCall(plan.template, nil, types, g.structs, g.ifaces, plan.ambient, bound)
	}
	if err != nil {
		return nil, g.fail(at, "%v", err)
	}
	if plan.method != nil && len(types) > 0 {
		bound[methodValueReceiver] = types[0]
	}
	sig, err := g.specializeGenericLambda(plan, bound)
	if err != nil {
		return nil, err
	}
	for i, parameter := range sig.params {
		if !equivalentCallableMember(parameter, params[i], g.structs) {
			return nil, g.fail(at, "generic closure parameter does not match invariant callable context")
		}
	}
	return sig, nil
}

func (g *gen) coerceGenericLambda(typ, want valType, at ast.Node) error {
	sig, err := g.genericLambdaForShape(typ, want, at)
	if err != nil {
		return err
	}
	plan := genericLambdaPlanForType(typ)
	if err := g.emitGenericLambdaSpec(plan, sig); err != nil {
		return err
	}
	key := want.class + dictionarySpecKey(want)
	// Equal JVM signatures can still select different private dictionaries.
	for _, name := range plan.template.typeParams {
		argument := sig.subst[name]
		key += ":" + typeKey(argument) + dictionarySpecKey(argument)
	}
	for _, parameter := range sig.params {
		key += ":" + dictionarySpecKey(parameter)
	}
	key += ":" + dictionarySpecKey(sig.ret)
	class := plan.adapters[key]
	if class == "" {
		class = fmt.Sprintf("%s_adapter_%d", typ.class, len(plan.adapters))
		body, err := g.emitGenericLambdaAdapter(class, plan, sig, want)
		if err != nil {
			return err
		}
		lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
		plan.adapters[key] = class
	}
	// Preserve the already evaluated closure and its cells, even when the
	// source expression has effects or is a mutable binding.
	g.a.newObject(class)
	g.a.dupX1()
	g.a.swap()
	g.a.invoke(0xb7, class, "<init>", methodDesc([]valType{typ}, valType{}), true)
	return nil
}

func (g *gen) emitGenericLambdaAdapter(class string, plan *genericLambdaPlan, sig *fnSig, want valType) ([]byte, error) {
	pool := newConstPool()
	init := newAssembler(pool)
	init.noteLocal(0, vinfo{kind: vtObject, class: class})
	init.noteLocal(1, plan.typ.vinfo())
	init.aload(0)
	init.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	init.aload(0)
	init.aload(1)
	init.putfield(class, "value", plan.typ.descriptor())
	init.retV()
	constructor, err := init.finish(0x0001, "<init>", methodDesc([]valType{plan.typ}, valType{}))
	if err != nil {
		return nil, err
	}
	call := newAssembler(pool)
	call.noteLocal(0, vinfo{kind: vtObject, class: class})
	call.aload(0)
	call.getfield(class, "value", plan.typ.descriptor())
	shape := functionShape(want)
	slot := 1
	for _, param := range shape.params {
		call.noteLocal(slot, param.vinfo())
		slot += param.slots()
	}
	context := g.callableConversionContext(call, slot)
	context.labelN = 0
	slot = 1
	for index, param := range shape.params {
		loadPartialLocal(call, slot, param)
		if err := context.coerce(param, sig.params[index], sig.fn); err != nil {
			return nil, err
		}
		slot += param.slots()
	}
	call.invokeInterface(plan.typ.class, genericLambdaEntryName(sig), methodDesc(sig.params, sig.ret))
	if shape.ret.kind != kindVoid {
		if sig.ret.kind == kindVoid {
			context.emitUnit()
		}
		if err := context.coerce(valueType(sig.ret), shape.ret, sig.fn); err != nil {
			return nil, err
		}
	} else if sig.ret.kind != kindVoid {
		context.discard(sig.ret)
	}
	returnPartialValue(call, shape.ret)
	method, err := call.finish(0x0001, "call", methodDesc(shape.params, shape.ret))
	if err != nil {
		return nil, err
	}
	return g.finishFunctionClass(&classImage{name: class, super: "java/lang/Object", access: 0x0031,
		interfaces: []string{want.class}, fields: []fieldInfo{{access: 0x0012, name: "value", desc: plan.typ.descriptor()}},
		methods: []methodInfo{constructor, method}, pool: pool}, want)
}
