package graal

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Conversion scratch belongs after all existing method locals, including wide
// parameters. Initialize the object scratch before any payload branch joins.
func (g *gen) callableConversionContext(a *assembler, firstFree int) *gen {
	context := *g
	// This method has its own local slots, independent of enclosing captures.
	context.boxed, context.undefinedSlots = nil, nil
	context.a, context.tempBase = a, firstFree
	context.scratchInt = firstFree + tempCount*2
	context.scratchRef, context.scratchObj = context.scratchInt+1, context.scratchInt+2
	context.totalSlots, context.nextSlot = context.scratchObj+1, context.scratchObj+1
	context.holdReady, context.euclidReady, context.powReady = false, false, false
	a.growLocals(context.totalSlots)
	a.aconstNull()
	a.checkcast("java/lang/Object")
	a.astore(context.scratchObj, "java/lang/Object")
	return &context
}

// The stack contains the evaluated receiver and semantic arguments. The common
// primitive path emits only the interface call, with no staging or adapter.
func (g *gen) invokeFunctionValue(typ valType, at ast.Node) error {
	semantic := functionShape(typ)
	abi := callableABIShape(semantic)
	if sameCallableShapeRepresentation(semantic, abi) {
		g.a.invokeInterface(typ.class, "call", methodDesc(abi.params, abi.ret))
		return nil
	}
	parameters := append([]valType{typ}, semantic.params...)
	desc := methodDesc(parameters, semantic.ret)
	key := desc + dictionarySpecKey(typ)
	for _, parameter := range semantic.params {
		key += ":" + typeIdentity(parameter)
	}
	key += ":" + typeIdentity(semantic.ret)
	sum := sha256.Sum256([]byte(key))
	class := fmt.Sprintf("able/prog/CallableInvoke_%x", sum[:12])
	found := false
	for _, known := range lambdaClasses {
		found = found || known.name == class
	}
	if !found {
		body, err := g.emitCallableInvocation(class, typ, semantic, abi, at)
		if err != nil {
			return err
		}
		lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	}
	// A separate inlineable method keeps conversion scratch out of enclosing
	// branch/loop stack maps, including paths that never execute this call.
	g.a.invoke(0xb8, class, "call", desc, false)
	return nil
}

func (g *gen) emitCallableInvocation(class string, typ valType, semantic, abi funcShape, at ast.Node) ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, typ.vinfo())
	slot := 1
	for _, parameter := range semantic.params {
		a.noteLocal(slot, parameter.vinfo())
		slot += parameter.slots()
	}
	context := g.callableConversionContext(a, slot)
	context.labelN = 0
	a.aload(0)
	slot = 1
	for i, parameter := range semantic.params {
		loadPartialLocal(a, slot, parameter)
		if err := context.coerce(parameter, abi.params[i], at); err != nil {
			return nil, err
		}
		slot += parameter.slots()
	}
	a.invokeInterface(typ.class, "call", methodDesc(abi.params, abi.ret))
	if err := context.coerce(abi.ret, semantic.ret, at); err != nil {
		return nil, err
	}
	returnPartialValue(a, semantic.ret)
	method, err := a.finish(0x0009, "call", methodDesc(append([]valType{typ}, semantic.params...), semantic.ret))
	if err != nil {
		return nil, err
	}
	return (&classImage{name: class, super: "java/lang/Object", pool: pool, methods: []methodInfo{method}}).bytes(), nil
}

// Preserve the implementation's semantic method and closure cells. A bridge
// translates the canonical interface into that method's original union layout.
func (g *gen) finishFunctionClass(image *classImage, typ valType) ([]byte, error) {
	semantic := functionShape(typ)
	abi := callableABIShape(semantic)
	if sameCallableShapeRepresentation(semantic, abi) {
		return image.bytes(), nil
	}
	for i := range image.methods {
		if image.methods[i].name == "call" {
			image.methods[i].name = "$semanticCall"
		}
	}
	a := newAssembler(image.pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: image.name})
	slot := 1
	for _, parameter := range abi.params {
		a.noteLocal(slot, parameter.vinfo())
		slot += parameter.slots()
	}
	context := g.callableConversionContext(a, slot)
	context.labelN = 0
	a.aload(0)
	slot = 1
	for i, parameter := range abi.params {
		loadPartialLocal(a, slot, parameter)
		if err := context.coerce(parameter, semantic.params[i], nil); err != nil {
			return nil, err
		}
		slot += parameter.slots()
	}
	a.invoke(0xb6, image.name, "$semanticCall", methodDesc(semantic.params, semantic.ret), true)
	if err := context.coerce(semantic.ret, abi.ret, nil); err != nil {
		return nil, err
	}
	returnPartialValue(a, abi.ret)
	bridge, err := a.finish(0x1041, "call", methodDesc(abi.params, abi.ret))
	if err != nil {
		return nil, err
	}
	image.methods = append(image.methods, bridge)
	return image.bytes(), nil
}
