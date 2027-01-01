package graal

// A write needs one matching Index/IndexMut contract. Inventory must not demand
// unrelated generic implementations merely because a value is packed.
func (g *gen) semanticIndexSetter(typ valType, getter *callableCandidate) (*callableCandidate, error) {
	if getter == nil {
		return nil, nil
	}
	setter, err := g.semanticProtocolValue(typ, "IndexMut", "set")
	if err != nil || setter == nil {
		return setter, err
	}
	if len(setter.params) != 3 || setter.ret.kind != kindResult || setter.ret.elem == nil ||
		setter.ret.elem.kind != kindUnit || !getter.params[1].same(setter.params[1]) ||
		!getter.ret.elem.same(setter.params[2]) {
		return nil, nil
	}
	return setter, nil
}

func (g *gen) semanticIndexWrite(pool *constPool, typ valType, setter *callableCandidate) (methodInfo, error) {
	a := newAssembler(pool)
	params := []valType{fieldValueType(), fieldValueType(), fieldValueType()}
	a.noteLocal(0, nilType().vinfo())
	for i, param := range params {
		a.noteLocal(i+1, param.vinfo())
	}
	context := g.callableConversionContext(a, 4)
	context.bindings, context.overlay, context.boxed, context.localVersions = map[string]binding{}, nil, nil, nil
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	keyType, valueType := longType(), valType{}
	if setter != nil {
		keyType, valueType = setter.params[1], setter.params[2]
	} else {
		valueType = *typ.elem
	}
	values := make([]binding, 2)
	for i, want := range []valType{keyType, valueType} {
		a.aload(i + 2)
		if i == 0 {
			context.adoptBoundaryInteger(want)
			if err := context.coerce(fieldValueType(), want, nil); err != nil {
				return methodInfo{}, err
			}
		} else {
			if err := context.emitAssignmentConversion(want); err != nil {
				return methodInfo{}, err
			}
			entry := append([]vinfo(nil), a.locals...)
			converted := context.fresh("indexed_value_converted")
			a.dup()
			a.getfield(outcomeClass, "ok", "Z")
			a.ifBranch(0x9a, converted)
			// A value that does not fit the element or setter parameter raises (spec 5.3).
			a.popCat1()
			if err := context.emitTypedMatchError(want, binding{slot: 3, typ: fieldValueType()}); err != nil {
				return methodInfo{}, err
			}
			a.setStack([]vinfo{outcomeType(kindResult, want).vinfo()})
			a.locals = entry
			a.label(converted)
			a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
			context.unbox(want)
		}
		values[i] = context.allocDynamicCallStage(want)
		context.store(values[i].slot, want)
	}
	a.aload(1)
	a.invoke(0xb6, fieldValueClass, "capturedView", "()Ljava/lang/Object;", true)
	context.unbox(typ)
	if setter != nil {
		if err := context.coerce(typ, setter.params[0], nil); err != nil {
			return methodInfo{}, err
		}
	}
	for _, value := range values {
		context.load(value.slot, value.typ)
	}
	if setter != nil {
		if _, _, err := context.invokeMemberCandidate(setter, typ, nil); err != nil {
			return methodInfo{}, err
		}
	} else {
		a.invoke(0xb6, typ.class, "set_result", "(J"+valueType.descriptor()+")"+outcomeType(kindResult, unitType()).descriptor(), true)
	}
	// A failure is marked, as a statement raises it and a stored Error is none.
	outcome := append([]vinfo(nil), a.stack...)
	stored := context.fresh("indexed_value_stored")
	a.dup()
	a.getfield(outcomeClass, "ok", "Z")
	a.ifBranch(0x9a, stored)
	if err := context.emitSemanticValue(outcomeType(kindResult, unitType())); err != nil {
		return methodInfo{}, err
	}
	a.invoke(0xb6, fieldValueClass, "asFailedWrite", "()"+fieldValueType().descriptor(), true)
	a.areturn()
	a.setStack(outcome)
	a.label(stored)
	a.popCat1()
	context.load(values[1].slot, values[1].typ)
	if err := context.emitSemanticValue(valueType); err != nil {
		return methodInfo{}, err
	}
	a.areturn()
	return a.finish(0x0001, "set", methodDesc(params, fieldValueType()))
}
