package graal

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

type openIndexCompound struct {
	target *ast.IndexExpression
	rhs    ast.Expression
	op     string
	first  bool // nobody can tell whether rhs comes before the target (compound_order.go)
}

// Read the resolver's already-resolved address/RHS expressions. The dynamic
// path keeps operands on the caller stack; native paths retain their plan.
func (g *gen) openIndexCompound(block *ast.BlockExpression) *openIndexCompound {
	if !indexCompoundReads[block] {
		return nil
	}
	parts := indexCompoundPartsOf(block)
	object, operation := parts.object, parts.operation.Right.(*ast.BinaryExpression)
	target := ast.NewIndexExpression(object.Right, parts.key.Right)
	if !g.openIndexReceiver(target) {
		value, err := g.inferType(object.Right)
		if err != nil || value.kind != kindNever {
			return nil
		}
	}
	rhs, first := operation.Right, true
	if parts.operand != nil {
		rhs = parts.operand.Right
		first = g.operandFirst(rhs, []ast.Expression{target.Object, target.Index}, true)
	}
	return &openIndexCompound{target: target, rhs: rhs, op: operation.Operator, first: first}
}

func (g *gen) scanOpenIndexCompound(plan *openIndexCompound) error {
	order := []ast.Expression{plan.target.Object, plan.target.Index, plan.rhs}
	if plan.first {
		order = []ast.Expression{plan.rhs, plan.target.Object, plan.target.Index}
	}
	for _, expr := range order {
		if err := g.scanExpr(expr); err != nil {
			return err
		}
	}
	return nil
}

func (g *gen) emitIndexUpdateOperand(expr ast.Expression) (valType, error) {
	if typ, err := g.inferType(expr); err == nil && typ.kind == kindNever {
		return g.emitTransferExpr(expr)
	}
	return g.emitExpectedRaw(expr, fieldValueType())
}

func (g *gen) emitOpenIndexCompound(plan *openIndexCompound) (valType, error) {
	literal := integerLiteralValue(plan.rhs) != nil && untypedInteger(plan.rhs)
	key := plan.op
	if literal {
		key += ":literal=" + integerLiteralValue(plan.rhs).String()
	}
	sum := sha256.Sum256([]byte(key))
	class := fmt.Sprintf("able/prog/IndexUpdate_%x", sum[:12])
	found := false
	for _, known := range lambdaClasses {
		found = found || known.name == class
	}
	if !found {
		body, err := g.openIndexCompoundClass(class, plan, literal)
		if err != nil {
			return valType{}, err
		}
		lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	}
	if !plan.first {
		return g.emitOrderedIndexUpdate(class, plan)
	}
	if literal {
		// The operator supplies a pure constant's resolving numeric context.
		g.a.aconstNull()
		g.a.checkcast(fieldValueClass)
	} else {
		value, err := g.emitIndexUpdateOperand(plan.rhs)
		if err != nil || value.kind == kindNever {
			return value, err
		}
		if err := g.emitSemanticValue(value); err != nil {
			return valType{}, err
		}
	}
	if typ, err := g.emitIndexUpdateTarget(plan.target); err != nil || typ.kind == kindNever {
		return typ, err
	}
	return g.emitKernelOperation(func() (valType, error) {
		g.a.invoke(0xb8, class, "apply", methodDesc([]valType{fieldValueType(), fieldValueType(), fieldValueType()}, fieldValueType()), false)
		return fieldValueType(), nil
	})
}

// emitIndexUpdateTarget leaves the receiver and the key on the stack.
func (g *gen) emitIndexUpdateTarget(target *ast.IndexExpression) (valType, error) {
	receiver, err := g.emitIndexUpdateOperand(target.Object)
	if err != nil || receiver.kind == kindNever {
		return receiver, err
	}
	if err := g.emitSemanticValue(receiver); err != nil {
		return valType{}, err
	}
	if integerLiteralValue(target.Index) != nil && untypedInteger(target.Index) {
		return fieldValueType(), g.emitBoundaryValue(target.Index)
	}
	key, err := g.emitIndexUpdateOperand(target.Index)
	if err != nil || key.kind == kindNever {
		return key, err
	}
	return fieldValueType(), g.emitSemanticValue(key)
}

// emitOrderedIndexUpdate reads the element before the operand is evaluated; a
// failed read is the result, and the operand is left out.
func (g *gen) emitOrderedIndexUpdate(class string, plan *openIndexCompound) (valType, error) {
	if typ, err := g.emitIndexUpdateTarget(plan.target); err != nil || typ.kind == kindNever {
		return typ, err
	}
	pair := []valType{fieldValueType(), fieldValueType()}
	// The staged values leave the frame at the end, so that enclosing loops
	// see consistent locals.
	entry := append([]vinfo(nil), g.a.locals...)
	key, receiver, current := g.allocDynamicCallStage(fieldValueType()), g.allocDynamicCallStage(fieldValueType()), g.allocDynamicCallStage(fieldValueType())
	g.store(key.slot, key.typ)
	g.store(receiver.slot, receiver.typ)
	if _, err := g.emitKernelOperation(func() (valType, error) {
		g.load(receiver.slot, receiver.typ)
		g.load(key.slot, key.typ)
		g.a.invoke(0xb8, class, "read", methodDesc(pair, fieldValueType()), false)
		return fieldValueType(), nil
	}); err != nil {
		return valType{}, err
	}
	g.store(current.slot, current.typ)
	done, failed := g.fresh("index_update_done"), g.fresh("index_update_failed")
	prefix, staged := append([]vinfo(nil), g.a.stack...), append([]vinfo(nil), g.a.locals...)
	g.load(current.slot, current.typ)
	g.a.invoke(0xb6, fieldValueClass, "writeFailed", "()Z", true)
	g.a.ifBranch(0x9a, failed)
	value, err := g.emitIndexUpdateOperand(plan.rhs)
	if err != nil {
		return value, err
	}
	if value.kind != kindNever {
		if err := g.emitSemanticValue(value); err != nil {
			return valType{}, err
		}
		if _, err := g.emitKernelOperation(func() (valType, error) {
			for _, part := range []binding{receiver, key, current} {
				g.load(part.slot, part.typ)
			}
			g.a.invoke(0xb8, class, "update", methodDesc(append(pair, pair...), fieldValueType()), false)
			return fieldValueType(), nil
		}); err != nil {
			return valType{}, err
		}
		g.a.gotoLabel(done)
	}
	g.a.setStack(prefix)
	g.a.locals = staged
	g.a.label(failed)
	g.load(current.slot, current.typ)
	g.a.locals = entry
	if value.kind != kindNever {
		g.a.label(done)
	}
	return fieldValueType(), nil
}

// openIndexCompoundClass has three methods: read(receiver, key) gives the
// element or the failed write, update(rhs, receiver, key, element) computes and
// stores, and apply(rhs, receiver, key) does both.
func (g *gen) openIndexCompoundClass(class string, plan *openIndexCompound, literal bool) ([]byte, error) {
	pool := newConstPool()
	value := fieldValueType()
	method := func(name string, params []valType, body func(a *assembler) error) (methodInfo, error) {
		a := newAssembler(pool)
		for i, param := range params {
			a.noteLocal(i, param.vinfo())
		}
		if err := body(a); err != nil {
			return methodInfo{}, err
		}
		a.areturn()
		return a.finish(0x0009, name, methodDesc(params, value))
	}
	read, err := method("read", []valType{value, value}, func(a *assembler) error {
		a.aload(0)
		a.aload(1)
		a.invoke(0xb6, fieldValueClass, "index", methodDesc([]valType{value}, value), true)
		a.dup()
		a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
		a.instanceof(errorClass)
		a.ifBranch(0x99, "index_update_read")
		a.invoke(0xb6, fieldValueClass, "asFailedWrite", "()"+value.descriptor(), true)
		a.label("index_update_read")
		return nil
	})
	if err != nil {
		return nil, err
	}
	params := []valType{value, value, value, value}
	update, err := method("update", params, func(a *assembler) error {
		context := g.callableConversionContext(a, len(params))
		context.bindings, context.overlay, context.boxed, context.localVersions = map[string]binding{}, nil, nil, nil
		context.hint, context.hinted = valType{}, false
		a.ldcString("")
		a.astore(context.scratchRef, "java/lang/String")
		context.bindings["$current"] = binding{slot: 3, typ: value}
		context.bindings["$rhs"] = binding{slot: 0, typ: value}
		rhs := ast.Expression(ast.ID("$rhs"))
		if literal {
			rhs = plan.rhs
		}
		operation := ast.Bin(plan.op, ast.ID("$current"), rhs)
		inheritSyntaxSource(plan.rhs, operation)
		result, handled, err := context.emitDynamicArithmetic(operation)
		if err != nil {
			return err
		}
		if !handled {
			return context.fail(operation, "dynamic indexed update operator is not lowered")
		}
		if err := context.emitSemanticValue(result); err != nil {
			return err
		}
		a.aload(1)
		a.aload(2)
		a.invoke(0xb8, fieldValueClass, "assign", methodDesc(params[:3], value), false)
		return nil
	})
	if err != nil {
		return nil, err
	}
	apply, err := method("apply", params[:3], func(a *assembler) error {
		a.aload(1)
		a.aload(2)
		a.invoke(0xb8, class, "read", methodDesc(params[:2], value), false)
		a.astore(3, fieldValueClass)
		a.aload(3)
		a.invoke(0xb6, fieldValueClass, "writeFailed", "()Z", true)
		a.ifBranch(0x99, "index_update_compute")
		a.aload(3)
		a.areturn()
		a.setStack(nil)
		a.label("index_update_compute")
		for slot := range params {
			a.aload(slot)
		}
		a.invoke(0xb8, class, "update", methodDesc(params, value), false)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool, methods: []methodInfo{apply, read, update}}).bytes(), nil
}
