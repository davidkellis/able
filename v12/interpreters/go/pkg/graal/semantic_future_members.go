package graal

import (
	"crypto/sha256"
	"fmt"
)

var futureHandleMethods = []string{"status", "value", "cancel"}

// The producer knows the payload contract. Bind native handle operations before
// any implicit value observation; ordinary members still use the value view.
func emitSemanticFutureMembers(pool *constPool, class string, typ valType) ([]methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, stringType().vinfo())
	context := &gen{a: a}
	for _, name := range futureHandleMethods {
		next := context.fresh("future_member_next")
		a.aload(1)
		a.ldcString(name)
		a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
		a.ifBranch(0x99, next)
		a.iconst(1)
		a.ireturn()
		a.setStack(nil)
		a.label(next)
	}
	a.iconst(0)
	a.ireturn()
	has, err := a.finish(0x0001, "hasMember", "(Ljava/lang/String;)Z")
	if err != nil {
		return nil, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, fieldValueType().vinfo())
	a.noteLocal(2, stringType().vinfo())
	context = &gen{a: a, nextSlot: 3}
	locals := append([]vinfo(nil), a.locals...)
	for _, name := range futureHandleMethods {
		next := context.fresh("future_bound_next")
		a.aload(2)
		a.ldcString(name)
		a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
		a.ifBranch(0x99, next)
		boundClass, function, err := semanticFutureBoundMember(typ, name)
		if err != nil {
			return nil, err
		}
		a.newObject(boundClass)
		a.dup()
		a.aload(1)
		a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
		a.checkcast(typ.class)
		a.invoke(0xb7, boundClass, "<init>", methodDesc([]valType{typ}, valType{kind: kindVoid}), true)
		if err := context.emitSemanticValue(function); err != nil {
			return nil, err
		}
		a.areturn()
		a.setStack(nil)
		a.locals = append([]vinfo(nil), locals...)
		a.label(next)
	}
	a.aconstNull()
	a.checkcast(fieldValueClass)
	a.areturn()
	member, err := a.finish(0x0001, "member", methodDesc([]valType{fieldValueType(), stringType()}, fieldValueType()))
	return []methodInfo{has, member}, err
}

func semanticFutureBoundMember(receiver valType, name string) (string, valType, error) {
	base := &gen{}
	result, err := base.futureMethodType(receiver, name, nil)
	if err != nil {
		return "", valType{}, err
	}
	function := funcType(nil, result)
	key := sha256.Sum256([]byte(name + ":" + typeIdentity(receiver) + dictionarySpecKey(receiver)))
	class := fmt.Sprintf("able/prog/FutureMember_%x", key[:12])
	for _, known := range lambdaClasses {
		if known.name == class {
			return class, function, nil
		}
	}
	index := len(lambdaClasses)
	lambdaClasses = append(lambdaClasses, namedBytes{name: class})
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, receiver.vinfo())
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.aload(0)
	base.a = a
	base.load(1, receiver)
	a.putfield(class, "receiver", receiver.descriptor())
	a.retV()
	init, err := a.finish(0x0001, "<init>", methodDesc([]valType{receiver}, valType{kind: kindVoid}))
	if err != nil {
		return "", valType{}, err
	}
	a = newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	context := base.callableConversionContext(a, 1)
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	a.aload(0)
	a.getfield(class, "receiver", receiver.descriptor())
	value, err := context.emitFutureMethod(receiver, name, nil, nil)
	if err != nil {
		return "", valType{}, err
	}
	if value.kind == kindVoid {
		context.emitUnit()
	}
	context.rawReturn(valueType(value))
	call, err := a.finish(0x0001, "call", methodDesc(nil, valueType(result)))
	if err != nil {
		return "", valType{}, err
	}
	body, err := context.finishFunctionClass(&classImage{name: class, super: "java/lang/Object", access: 0x0031,
		pool: pool, interfaces: []string{function.class}, methods: []methodInfo{init, call},
		fields: []fieldInfo{{access: 0x0012, name: "receiver", desc: receiver.descriptor()}}}, function)
	lambdaClasses[index].body = body
	return class, function, err
}
