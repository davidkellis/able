package graal

import "fmt"

// An existential exports only its dynamically safe slots. The captured view,
// rather than a concrete payload or consumer lookup, owns every invocation.
func (g *gen) semanticInterfaceMethods(typ valType) ([]boundMethod, error) {
	if typ.kind != kindInterface || semanticErrorReceiver(typ) {
		return nil, nil
	}
	iface, err := interfaceValueLayout(typ, g.structs, g.ifaces)
	if err != nil || iface == nil {
		return nil, err
	}
	var members []boundMethod
	for _, method := range iface.methods {
		if method.static || method.staticOnly || method.generic || method.specialization != "" {
			continue
		}
		members = append(members, boundMethod{iface: iface, method: interfaceValueMethod(iface, method)})
	}
	return members, nil
}

func (g *gen) semanticInterfaceMembers(pool *constPool, class string, receiver valType, members []boundMethod) ([]methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, stringType().vinfo())
	for i, member := range members {
		next := fmt.Sprintf("interface_member_probe_%d", i)
		a.aload(1)
		a.ldcString(member.method.name)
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
	context := g.callableConversionContext(a, 3)
	context.bindings, context.overlay, context.boxed, context.localVersions = nil, nil, nil, nil
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	locals := append([]vinfo(nil), a.locals...)
	for i, member := range members {
		next := context.fresh("interface_member_next")
		a.aload(2)
		a.ldcString(member.method.name)
		a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
		a.ifBranch(0x99, next)
		ret := member.method.ret
		if member.method.selfRet {
			ret = methodSelfResult(receiver, member)
		}
		candidate := &callableCandidate{bound: &member, params: append([]valType{receiver}, member.method.params...), ret: ret}
		plan := (&partialPlan{params: member.method.params, ret: ret, receiver: receiver, member: candidate,
			captures: []partialCapture{{typ: receiver}}}).finish()
		boundClass := fmt.Sprintf("%s$Member%d", class, i)
		index := len(lambdaClasses)
		lambdaClasses = append(lambdaClasses, namedBytes{name: boundClass})
		body, err := context.emitPartialClass(boundClass, plan)
		if err != nil {
			return nil, err
		}
		lambdaClasses[index].body = body
		a.newObject(boundClass)
		a.dup()
		a.aload(1)
		a.invoke(0xb6, fieldValueClass, "capturedView", "()Ljava/lang/Object;", true)
		context.unbox(receiver)
		a.invoke(0xb7, boundClass, "<init>", methodDesc([]valType{receiver}, valType{kind: kindVoid}), true)
		if err := context.emitSemanticValue(plan.typ); err != nil {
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
	get, err := a.finish(0x0001, "member", methodDesc([]valType{fieldValueType(), stringType()}, fieldValueType()))
	return []methodInfo{has, get}, err
}
