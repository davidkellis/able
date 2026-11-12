package graal

import "fmt"

// A dynamic name is resolved after its supplied argument expressions. Its
// partial then captures the selected native declaration and converted prefix.
func (g *gen) dynamicNamedPartialArguments(pool *constPool, fn *fnSig, owner string) ([]methodInfo, error) {
	minimum := len(fn.params)
	if minimum > 0 && nullableParameter(fn.params[minimum-1]) {
		minimum--
	}
	var methods []methodInfo
	for arity := 0; arity < minimum; arity++ {
		a := newAssembler(pool)
		params := make([]valType, arity)
		for i := range params {
			params[i] = fieldValueType()
			a.noteLocal(i, params[i].vinfo())
		}
		context := g.callableConversionContext(a, arity)
		context.fn, context.subst, context.aliases = fn, fn.subst, aliasesOf(fn)
		context.bindings, context.overlay, context.boxed, context.localVersions = map[string]binding{}, nil, nil, nil
		a.ldcString("")
		a.astore(context.scratchRef, "java/lang/String")
		plan := (&partialPlan{params: append([]valType(nil), fn.params[arity:]...), ret: fn.ret, sig: fn}).finish()
		for i := 0; i < arity; i++ {
			want := fn.params[i]
			_, err := context.emitKernelOperation(func() (valType, error) {
				a.aload(i)
				context.adoptBoundaryInteger(want)
				return want, context.coerce(fieldValueType(), want, fn.fn)
			})
			if err != nil {
				return nil, err
			}
			value := context.allocDynamicCallStage(want)
			context.store(value.slot, value.typ)
			plan.captures = append(plan.captures, partialCapture{typ: want, slot: value})
		}
		class := fmt.Sprintf("%s$Partial$%d", owner, arity)
		body, err := context.emitPartialClass(class, plan)
		if err != nil {
			return nil, err
		}
		lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
		a.newObject(class)
		a.dup()
		var captures []valType
		for _, capture := range plan.captures {
			context.load(capture.slot.slot, capture.typ)
			captures = append(captures, capture.typ)
		}
		a.invoke(0xb7, class, "<init>", methodDesc(captures, valType{kind: kindVoid}), true)
		if err := context.emitSemanticValue(plan.typ); err != nil {
			return nil, err
		}
		a.areturn()
		method, err := a.finish(0x0009, fmt.Sprintf("partial$%d", arity), methodDesc(params, fieldValueType()))
		if err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	return methods, nil
}
