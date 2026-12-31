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
}

// Read the resolver's already-resolved address/RHS expressions. The dynamic
// path keeps operands on the caller stack; native paths retain their plan.
func (g *gen) openIndexCompound(block *ast.BlockExpression) *openIndexCompound {
	read, indexed := indexCompoundReads[block]
	if !indexed {
		return nil
	}
	object := block.Body[read-2].(*ast.AssignmentExpression)
	if !g.inDynamicRealm() && !g.directDynamicResult(object.Right) {
		return nil
	}
	key := block.Body[read-1].(*ast.AssignmentExpression)
	operation := block.Body[read+1].(*ast.AssignmentExpression).Right.(*ast.BinaryExpression)
	target := ast.NewIndexExpression(object.Right, key.Right)
	if !g.openIndexReceiver(target) {
		value, err := g.inferType(object.Right)
		if err != nil || value.kind != kindNever {
			return nil
		}
	}
	rhs := operation.Right
	if read == 3 {
		rhs = block.Body[0].(*ast.AssignmentExpression).Right
	}
	return &openIndexCompound{target: target, rhs: rhs, op: operation.Operator}
}

func (g *gen) scanOpenIndexCompound(plan *openIndexCompound) error {
	for _, expr := range []ast.Expression{plan.rhs, plan.target.Object, plan.target.Index} {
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
	receiver, err := g.emitIndexUpdateOperand(plan.target.Object)
	if err != nil || receiver.kind == kindNever {
		return receiver, err
	}
	if err := g.emitSemanticValue(receiver); err != nil {
		return valType{}, err
	}
	g.a.invoke(0xb6, fieldValueClass, "valueView", "()"+fieldValueType().descriptor(), true)
	if integerLiteralValue(plan.target.Index) != nil && untypedInteger(plan.target.Index) {
		if err := g.emitBoundaryValue(plan.target.Index); err != nil {
			return valType{}, err
		}
	} else {
		key, err := g.emitIndexUpdateOperand(plan.target.Index)
		if err != nil || key.kind == kindNever {
			return key, err
		}
		if err := g.emitSemanticValue(key); err != nil {
			return valType{}, err
		}
	}
	return g.emitKernelOperation(func() (valType, error) {
		g.a.invoke(0xb8, class, "apply", methodDesc([]valType{fieldValueType(), fieldValueType(), fieldValueType()}, fieldValueType()), false)
		return fieldValueType(), nil
	})
}

func (g *gen) openIndexCompoundClass(class string, plan *openIndexCompound, literal bool) ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	params := []valType{fieldValueType(), fieldValueType(), fieldValueType()}
	for i, param := range params {
		a.noteLocal(i, param.vinfo())
	}
	context := g.callableConversionContext(a, 3)
	context.bindings, context.overlay, context.boxed, context.localVersions = map[string]binding{}, nil, nil, nil
	context.hint, context.hinted = valType{}, false
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	a.aload(1)
	a.aload(2)
	a.invoke(0xb6, fieldValueClass, "index", methodDesc([]valType{fieldValueType()}, fieldValueType()), true)
	current := context.allocDynamicCallStage(fieldValueType())
	context.store(current.slot, current.typ)
	a.aload(current.slot)
	a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
	a.instanceof(errorClass)
	compute := context.fresh("index_update_compute")
	a.ifBranch(0x99, compute)
	a.aload(current.slot)
	a.invoke(0xb6, fieldValueClass, "asFailedWrite", "()"+fieldValueType().descriptor(), true)
	a.areturn()
	a.setStack(nil)
	a.label(compute)
	context.bindings["$current"] = current
	context.bindings["$rhs"] = binding{slot: 0, typ: fieldValueType()}
	rhs := ast.Expression(ast.ID("$rhs"))
	if literal {
		rhs = plan.rhs
	}
	operation := ast.Bin(plan.op, ast.ID("$current"), rhs)
	inheritSyntaxSource(plan.rhs, operation)
	value, handled, err := context.emitDynamicArithmetic(operation)
	if err != nil {
		return nil, err
	}
	if !handled {
		return nil, context.fail(operation, "dynamic indexed update operator is not lowered")
	}
	if err := context.emitSemanticValue(value); err != nil {
		return nil, err
	}
	a.aload(1)
	a.aload(2)
	a.invoke(0xb8, fieldValueClass, "assign", methodDesc(params, fieldValueType()), false)
	a.areturn()
	method, err := a.finish(0x0009, "apply", methodDesc(params, fieldValueType()))
	if err != nil {
		return nil, err
	}
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool, methods: []methodInfo{method}}).bytes(), nil
}
