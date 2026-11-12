package graal

import (
	"crypto/sha256"
	"fmt"
)

// Reuse native partial classes: the selected receiver and converted prefix are
// captured once; the remaining parameters retain their complete callable type.
func (g *gen) semanticPartialFactory(pool *constPool, owner string, typ valType, shape funcShape, method *callableCandidate, arity int, preparing ...bool) (methodInfo, error) {
	prepare := len(preparing) != 0 && preparing[0]
	minimum := len(shape.params)
	if minimum > 0 && nullableParameter(shape.params[minimum-1]) {
		minimum--
	}
	complete := prepare && arity >= minimum
	captured := arity
	if complete {
		captured = len(shape.params)
	}
	a := newAssembler(pool)
	params := make([]valType, arity+1)
	for i := range params {
		params[i] = fieldValueType()
		a.noteLocal(i, fieldValueType().vinfo())
	}
	context := g.callableConversionContext(a, arity+1)
	context.bindings, context.overlay, context.boxed, context.localVersions = map[string]binding{}, nil, nil, nil
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	plan := &partialPlan{params: append([]valType(nil), shape.params[captured:]...), ret: shape.ret,
		function: typ, member: method, receiver: typ}
	plan.typ = funcType(plan.params, plan.ret)
	if method != nil {
		plan.function = valType{}
	}
	a.aload(0)
	a.invoke(0xb6, fieldValueClass, "capturedView", "()Ljava/lang/Object;", true)
	context.unbox(typ)
	receiver := typ
	if method != nil {
		receiver = method.params[0]
		if err := context.coerce(typ, receiver, nil); err != nil {
			return methodInfo{}, err
		}
	}
	bound := context.allocDynamicCallStage(receiver)
	context.store(bound.slot, bound.typ)
	plan.captures = append(plan.captures, partialCapture{typ: receiver, slot: bound})
	for i := 0; i < captured; i++ {
		want := shape.params[i]
		actual := fieldValueType()
		if i < arity {
			a.aload(i + 1)
			context.adoptBoundaryInteger(want)
		} else {
			a.aconstNull()
			a.checkcast("java/lang/Object")
			actual = nilType()
		}
		if err := context.coerce(actual, want, nil); err != nil {
			return methodInfo{}, err
		}
		value := context.allocDynamicCallStage(want)
		context.store(value.slot, value.typ)
		plan.captures = append(plan.captures, partialCapture{typ: want, slot: value})
	}
	identity := fmt.Sprintf("%s:%d", owner, arity)
	if complete {
		// Complete and omitted-nullable calls capture the same native fields.
		identity = owner + ":spawn"
	}
	sum := sha256.Sum256([]byte(identity))
	class := fmt.Sprintf("able/prog/SemanticPartial_%x", sum[:12])
	found := false
	for _, known := range lambdaClasses {
		found = found || known.name == class
	}
	if !found {
		index := len(lambdaClasses)
		lambdaClasses = append(lambdaClasses, namedBytes{name: class})
		body, err := context.emitPartialClass(class, plan)
		if err != nil {
			return methodInfo{}, err
		}
		lambdaClasses[index].body = body
	}
	a.newObject(class)
	a.dup()
	var captures []valType
	for _, capture := range plan.captures {
		context.load(capture.slot.slot, capture.typ)
		captures = append(captures, capture.typ)
	}
	a.invoke(0xb7, class, "<init>", methodDesc(captures, valType{kind: kindVoid}), true)
	if err := context.emitSemanticValue(plan.typ); err != nil {
		return methodInfo{}, err
	}
	name, result := fmt.Sprintf("call$%d", arity), fieldValueType()
	if prepare {
		factory := "result"
		if complete {
			factory = "deferred"
		}
		result = valType{kind: kindInterface, class: "java/util/concurrent/Callable"}
		if complete && method == nil {
			context.load(bound.slot, bound.typ)
			a.invoke(0xb8, "able/prog/OpenSpawn", factory, "("+fieldValueType().descriptor()+"Ljava/lang/Object;)Ljava/util/concurrent/Callable;", false)
		} else {
			a.invoke(0xb8, "able/prog/OpenSpawn", factory, methodDesc([]valType{fieldValueType()}, result), false)
		}
		name = fmt.Sprintf("prepare$%d", arity)
	}
	a.areturn()
	return a.finish(0x0009, name, methodDesc(params, result))
}
