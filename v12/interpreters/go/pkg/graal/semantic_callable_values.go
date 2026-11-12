package graal

import "fmt"

func (g *gen) semanticCallableShape(typ valType, method *callableCandidate) funcShape {
	if method != nil {
		return funcShape{params: method.params[1:], ret: method.ret}
	}
	return functionShape(typ)
}

func (g *gen) semanticCallableViews(pool *constPool, class string, typ valType, method *callableCandidate) ([]methodInfo, error) {
	shape := g.semanticCallableShape(typ, method)
	maximum, minimum := len(shape.params), len(shape.params)
	if maximum > 0 && nullableParameter(shape.params[maximum-1]) {
		minimum--
	}
	var methods []methodInfo
	for arity := 0; arity <= maximum; arity++ {
		var bridge methodInfo
		var err error
		if arity < minimum {
			bridge, err = g.semanticPartialFactory(pool, class, typ, shape, method, arity)
		} else {
			bridge, err = g.semanticCallableBridge(pool, typ, shape, method, arity)
		}
		if err != nil {
			return nil, err
		}
		methods = append(methods, bridge)
		prepared, err := g.semanticPartialFactory(pool, class, typ, shape, method, arity, true)
		if err != nil {
			return nil, err
		}
		methods = append(methods, prepared)
	}
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, vinfo{kind: vtInt})
	a.ldcClass(class)
	a.iload(1)
	a.iconst(0)
	a.iconst(maximum)
	a.invoke(0xb8, "able/prog/OpenCalls", "target", "(Ljava/lang/Class;III)Ljava/lang/invoke/MethodHandle;", false)
	a.areturn()
	target, err := a.finish(0x0001, "callTarget", "(I)Ljava/lang/invoke/MethodHandle;")
	if err != nil {
		return nil, err
	}
	methods = append(methods, target)
	a = newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.noteLocal(1, vinfo{kind: vtInt})
	a.ldcClass(class)
	a.iload(1)
	a.iconst(maximum)
	a.invoke(0xb8, "able/prog/OpenSpawn", "target", "(Ljava/lang/Class;II)Ljava/lang/invoke/MethodHandle;", false)
	a.areturn()
	target, err = a.finish(0x0001, "prepareTarget", "(I)Ljava/lang/invoke/MethodHandle;")
	return append(methods, target), err
}

func (g *gen) semanticCallableBridge(pool *constPool, typ valType, shape funcShape, method *callableCandidate, arity int, comparisons ...string) (methodInfo, error) {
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
	a.aload(0)
	a.invoke(0xb6, fieldValueClass, "capturedView", "()Ljava/lang/Object;", true)
	context.unbox(typ)
	if method != nil {
		if err := context.coerce(typ, method.params[0], nil); err != nil {
			return methodInfo{}, err
		}
	}
	for i, want := range shape.params {
		if i < arity {
			a.aload(i + 1)
			context.adoptBoundaryInteger(want)
			if err := context.coerce(fieldValueType(), want, nil); err != nil {
				return methodInfo{}, err
			}
		} else {
			a.aconstNull()
			a.checkcast("java/lang/Object")
			if err := context.coerce(nilType(), want, nil); err != nil {
				return methodInfo{}, err
			}
		}
	}
	if method == nil {
		if err := context.invokeFunctionValue(typ, nil); err != nil {
			return methodInfo{}, err
		}
	} else if _, _, err := context.invokeMemberCandidate(method, typ, nil); err != nil {
		return methodInfo{}, err
	}
	if len(comparisons) != 0 {
		if err := context.emitSemanticComparisonResult(shape.ret, comparisons[0]); err != nil {
			return methodInfo{}, err
		}
		a.ireturn()
		return a.finish(0x0009, fmt.Sprintf("call$%d", arity), methodDesc(params, boolType()))
	}
	if shape.ret.kind == kindNever {
		emitStateThrow(a, "non-returning callable returned")
	} else {
		ret := shape.ret
		if ret.kind == kindVoid {
			context.emitUnit()
			ret = unitType()
		}
		if err := context.emitSemanticValue(ret); err != nil {
			return methodInfo{}, err
		}
		a.areturn()
	}
	return a.finish(0x0009, fmt.Sprintf("call$%d", arity), methodDesc(params, fieldValueType()))
}
