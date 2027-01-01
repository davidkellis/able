package graal

import "able/interpreter-go/pkg/ast"

const unitClass = "able/prog/Unit"

func unitType() valType { return valType{kind: kindUnit, class: unitClass} }
func valueType(typ valType) valType {
	if typ.kind == kindVoid || typ.kind == kindUnit && typ.class == "" {
		return unitType()
	}
	return typ
}
func (g *gen) emitUnit() { g.a.getstatic(unitClass, "INSTANCE", "L"+unitClass+";") }

func (g *gen) emitExpr(expr ast.Expression) (valType, error) {
	typ, err := g.emitTransferExpr(expr)
	if err == nil && typ.kind == kindNever {
		return typ, transferredOperand
	}
	return typ, err
}

func (g *gen) emitTransferExpr(expr ast.Expression) (valType, error) {
	if message, failed := g.evaluationFailureOf(expr); failed {
		defer g.source(expr)()
		return g.emitEvaluationFailure(expr, message)
	}
	defer g.operandFrame(expr)()
	defer g.inWantedType(expr)()
	if receiver := g.nilSafeReceiver(expr); receiver != nil {
		return g.emitTransferExpr(receiver)
	}
	if native, err := g.nativeArrayInterfaceCall(expr); native != nil || err != nil {
		if err != nil {
			return valType{}, err
		}
		return g.emitTransferExpr(native)
	}
	if ranged := g.rangeCall(expr); ranged != nil {
		return g.emitTransferExpr(ranged)
	}
	if value := g.awaited(expr); value != nil {
		return g.emitTransferExpr(value)
	}
	if value := g.applied(expr); value != nil {
		return g.emitTransferExpr(value)
	}
	defer g.source(expr)()
	defer g.inRegion(expr)()
	defer g.enterTail(expr)()
	var typ valType
	var err error
	if plan, planErr := g.prepareUsingMethodCall(expr); plan != nil || planErr != nil {
		err = planErr
		if err == nil {
			typ, err = g.emitUsingMethodCall(plan)
		}
	} else if plan, planErr := g.evaluatedSafeMemberCall(expr); plan != nil || planErr != nil {
		err = planErr
		if err == nil {
			typ, err = g.emitSafeMemberCall(plan)
		}
	} else if plan, planErr := g.wrappedFieldCall(expr); plan != nil || planErr != nil {
		err = planErr
		if err == nil {
			typ, err = g.emitWrappedFieldCall(plan)
		}
	} else if plan, planErr := g.openMemberCall(expr); plan != nil || planErr != nil {
		err = planErr
		if err == nil {
			typ, err = g.emitOpenMemberCall(plan)
		}
	} else if pipe, ok := pipeExpression(expr); ok {
		typ, err = g.emitPipe(pipe)
	} else if plan, planErr := g.partialValue(expr); plan != nil || planErr != nil {
		err = planErr
		if err == nil {
			typ, err = g.emitPartial(plan)
		}
	} else {
		typ, err = g.emitRawExpr(expr)
	}
	if err == transferredOperand {
		return valType{kind: kindNever}, nil
	}
	if err == nil {
		if canonical := canonicalOutcome(typ); canonical.kind != typ.kind {
			err = g.coerce(typ, canonical, expr)
			typ = canonical
		}
	}
	if err == nil && typ.kind == kindVoid {
		g.emitUnit()
		typ = unitType()
	}
	return g.callerEvidence(typ), err
}

func (g *gen) inferTypeOnce(expr ast.Expression) (valType, error) {
	if _, failed := g.evaluationFailureOf(expr); failed {
		return valType{kind: kindNever}, nil
	}
	defer g.inWantedType(expr)()
	// The frames hold for the plans below too: each of them asks for the
	// receiver, and a second request doubles the work at every link of a chain.
	defer g.operandFrame(expr)()
	defer g.receiverFrame(expr)()
	if receiver := g.nilSafeReceiver(expr); receiver != nil {
		return g.inferType(receiver)
	}
	if native, err := g.nativeArrayInterfaceCall(expr); native != nil || err != nil {
		if err != nil {
			return valType{}, err
		}
		return g.inferType(native)
	}
	if ranged := g.rangeCall(expr); ranged != nil {
		return g.inferType(ranged)
	}
	if value := g.awaited(expr); value != nil {
		return g.inferType(value)
	}
	if value := g.applied(expr); value != nil {
		return g.inferType(value)
	}
	defer g.inRegion(expr)()
	var typ valType
	var err error
	if plan, planErr := g.prepareUsingMethodCall(expr); plan != nil || planErr != nil {
		err = planErr
		if err == nil {
			typ = plan.sig.ret
		}
	} else if plan, planErr := g.evaluatedSafeMemberCall(expr); plan != nil || planErr != nil {
		err = planErr
		if err == nil {
			typ, err = g.safeMemberCallType(plan)
		}
	} else if plan, planErr := g.wrappedFieldCall(expr); plan != nil || planErr != nil {
		err = planErr
		if err == nil {
			typ, err = g.wrappedFieldCallType(plan)
		}
	} else if plan, planErr := g.openMemberCall(expr); plan != nil || planErr != nil {
		err = planErr
		if err == nil {
			typ = dynamicValueType()
		}
	} else if pipe, ok := pipeExpression(expr); ok {
		typ, err = g.pipeType(pipe)
	} else if plan, planErr := g.partialValue(expr); plan != nil || planErr != nil {
		err = planErr
		if plan != nil {
			typ = plan.typ
		}
	} else {
		typ, err = g.inferRawType(expr)
	}
	if err == nil && g.flowNever(expr) {
		return valType{kind: kindNever}, nil
	}
	typ = canonicalOutcome(typ)
	if err == nil && typ.kind == kindPolyFunc && g.hinted && g.hint.kind == kindFunc {
		if g.openResultHint {
			sig, err := g.genericLambdaForInputs(typ, functionShape(g.hint).params, nil, expr)
			if err != nil {
				return valType{}, err
			}
			return funcType(sig.params, sig.ret), nil
		}
		_, err = g.genericLambdaForShape(typ, g.hint, expr)
		return g.hint, err
	}
	return g.callerEvidence(valueType(typ)), err
}

func (a *assembler) ifNonNull(label string) {
	a.pop(vtObject)
	a.branch(0xc7, label)
}

func emitUnitClass() ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, unitType().vinfo())
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.retV()
	init, err := a.finish(0x0002, "<init>", "()V")
	if err != nil {
		return nil, err
	}
	a = newAssembler(pool)
	a.newObject(unitClass)
	a.dup()
	a.invoke(0xb7, unitClass, "<init>", "()V", true)
	a.pop(vtObject)
	a.insnIndex(0xb3, pool.fieldRef(unitClass, "INSTANCE", "L"+unitClass+";"))
	a.retV()
	clinit, err := a.finish(0x0008, "<clinit>", "()V")
	if err != nil {
		return nil, err
	}
	return (&classImage{name: unitClass, super: "java/lang/Object", pool: pool,
		fields: []fieldInfo{{access: 0x0019, name: "INSTANCE", desc: "L" + unitClass + ";"}}, methods: []methodInfo{init, clinit}}).bytes(), nil
}
