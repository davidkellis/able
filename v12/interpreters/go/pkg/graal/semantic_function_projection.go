package graal

import (
	"crypto/sha256"
	"fmt"
)

// The complete semantic key is checked by the caller. Equivalent function
// interfaces in separate loaders still need a native consumer-side facade.
func (g *gen) semanticFunctionFacade(want valType) (string, error) {
	sum := sha256.Sum256([]byte(typeIdentity(want) + dictionarySpecKey(want) + g.foreignAdapterScope()))
	class := fmt.Sprintf("able/prog/SemanticFunction_%x", sum[:12])
	found := false
	for _, known := range lambdaClasses {
		found = found || known.name == class
	}
	if !found {
		index := len(lambdaClasses)
		lambdaClasses = append(lambdaClasses, namedBytes{name: class})
		body, err := g.semanticFunctionClass(class, want)
		if err != nil {
			return "", err
		}
		lambdaClasses[index].body = body
	}
	return class, nil
}

func (g *gen) projectSemanticFunction(want valType) error {
	class, err := g.semanticFunctionFacade(want)
	if err != nil {
		return err
	}
	g.a.invoke(0xb8, class, "project", methodDesc([]valType{fieldValueType()}, want), false)
	return nil
}

func (g *gen) semanticFunctionClass(class string, want valType) ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, fieldValueType().vinfo())
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.aload(0)
	a.aload(1)
	a.putfield(class, "source", fieldValueType().descriptor())
	a.retV()
	init, err := a.finish(0x0001, "<init>", methodDesc([]valType{fieldValueType()}, valType{kind: kindVoid}))
	if err != nil {
		return nil, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, fieldValueType().vinfo())
	a.aload(0)
	a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
	a.instanceof(want.class)
	a.ifBranch(0x99, "bridge")
	a.aload(0)
	a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
	a.checkcast(want.class)
	a.areturn()
	a.setStack(nil)
	a.label("bridge")
	a.newObject(class)
	a.dup()
	a.aload(0)
	a.invoke(0xb7, class, "<init>", methodDesc([]valType{fieldValueType()}, valType{kind: kindVoid}), true)
	a.areturn()
	project, err := a.finish(0x0009, "project", methodDesc([]valType{fieldValueType()}, want))
	if err != nil {
		return nil, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.aload(0)
	a.getfield(class, "source", fieldValueType().descriptor())
	a.areturn()
	source, err := a.finish(0x0001, "source", "()"+fieldValueType().descriptor())
	if err != nil {
		return nil, err
	}
	shape := functionShape(want)
	a = newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	slot := 1
	for _, param := range shape.params {
		a.noteLocal(slot, param.vinfo())
		slot += param.slots()
	}
	context := g.callableConversionContext(a, slot)
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	a.aload(0)
	a.getfield(class, "source", fieldValueType().descriptor())
	params := []valType{fieldValueType()}
	slot = 1
	for _, param := range shape.params {
		context.load(slot, param)
		if err := context.emitSemanticValue(param); err != nil {
			return nil, err
		}
		params = append(params, fieldValueType())
		slot += param.slots()
	}
	desc := methodDesc(params, fieldValueType())
	if _, err := context.emitKernelOperation(func() (valType, error) {
		a.invokeDynamicIndex(pool.openCallIndex(desc), desc)
		return fieldValueType(), nil
	}); err != nil {
		return nil, err
	}
	if shape.ret.kind == kindNever {
		a.popCat1()
		emitStateThrow(a, "non-returning callable returned")
	} else {
		if err := context.coerce(fieldValueType(), shape.ret, nil); err != nil {
			return nil, err
		}
		returnPartialValue(a, shape.ret)
	}
	call, err := a.finish(0x0001, "call", methodDesc(shape.params, shape.ret))
	if err != nil {
		return nil, err
	}
	return g.finishFunctionClass(&classImage{name: class, super: "java/lang/Object", access: 0x0031,
		pool: pool, interfaces: []string{want.class, "able/prog/OpenCalls$Adapted"},
		fields:  []fieldInfo{{access: 0x0012, name: "source", desc: fieldValueType().descriptor()}},
		methods: []methodInfo{init, project, source, call}}, want)
}
