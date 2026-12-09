package interpreter

import (
	"math"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func bytecodeMirroredIntegerCompareOperator(operator string) (string, bool) {
	switch operator {
	case "<":
		return ">", true
	case "<=":
		return ">=", true
	case ">":
		return "<", true
	case ">=":
		return "<=", true
	case "==", "!=":
		return operator, true
	default:
		return "", false
	}
}

func bytecodeBinarySlotConstOperands(ctx *bytecodeLoweringContext, expr *ast.BinaryExpression) (int, runtime.IntegerValue, int64, string, bool) {
	if ctx == nil || expr == nil || bytecodeDesignationRegionNode(expr) {
		return 0, runtime.IntegerValue{}, 0, "", false
	}
	if ident, ok := expr.Left.(*ast.Identifier); ok && ident != nil {
		slot, found := ctx.lookupSlot(ident.Name)
		if !found {
			return 0, runtime.IntegerValue{}, 0, "", false
		}
		lit, ok := expr.Right.(*ast.IntegerLiteral)
		if !ok {
			return 0, runtime.IntegerValue{}, 0, "", false
		}
		imm, litVal, ok := bytecodeSlotConstIntegerLiteralImmediate(ctx, lit)
		if !ok {
			return 0, runtime.IntegerValue{}, 0, "", false
		}
		return slot, imm, litVal, expr.Operator, true
	}
	lit, ok := expr.Left.(*ast.IntegerLiteral)
	if !ok {
		return 0, runtime.IntegerValue{}, 0, "", false
	}
	ident, ok := expr.Right.(*ast.Identifier)
	if !ok || ident == nil {
		return 0, runtime.IntegerValue{}, 0, "", false
	}
	slot, found := ctx.lookupSlot(ident.Name)
	if !found {
		return 0, runtime.IntegerValue{}, 0, "", false
	}
	operator, ok := bytecodeMirroredIntegerCompareOperator(expr.Operator)
	if !ok {
		return 0, runtime.IntegerValue{}, 0, "", false
	}
	imm, litVal, ok := bytecodeSlotConstIntegerLiteralImmediate(ctx, lit)
	if !ok {
		return 0, runtime.IntegerValue{}, 0, "", false
	}
	return slot, imm, litVal, operator, true
}

func bytecodeBinarySlotConstInstruction(ctx *bytecodeLoweringContext, expr *ast.BinaryExpression) (bytecodeInstruction, bool) {
	slot, imm, litVal, operator, ok := bytecodeBinarySlotConstOperands(ctx, expr)
	if !ok {
		return bytecodeInstruction{}, false
	}
	switch operator {
	case "+":
		return bytecodeInstruction{
			op:              bytecodeOpBinaryIntAddSlotConst,
			target:          slot,
			value:           imm,
			intImmediate:    imm,
			intImmediateRaw: litVal,
			hasIntImmediate: true,
			hasIntRaw:       true,
			operator:        operator,
			node:            expr,
		}, true
	case "-":
		return bytecodeInstruction{
			op:              bytecodeOpBinaryIntSubSlotConst,
			target:          slot,
			value:           imm,
			intImmediate:    imm,
			intImmediateRaw: litVal,
			hasIntImmediate: true,
			hasIntRaw:       true,
			operator:        operator,
			node:            expr,
		}, true
	case "*":
		return bytecodeInstruction{
			op:              bytecodeOpBinaryIntMulSlotConst,
			target:          slot,
			value:           imm,
			intImmediate:    imm,
			intImmediateRaw: litVal,
			hasIntImmediate: true,
			hasIntRaw:       true,
			operator:        operator,
			node:            expr,
		}, true
	case "%":
		return bytecodeInstruction{
			op:              bytecodeOpBinaryIntModSlotConst,
			target:          slot,
			value:           imm,
			intImmediate:    imm,
			intImmediateRaw: litVal,
			hasIntImmediate: true,
			hasIntRaw:       true,
			operator:        operator,
			node:            expr,
		}, true
	case "<=":
		return bytecodeInstruction{
			op:              bytecodeOpBinaryIntLessEqualSlotConst,
			target:          slot,
			value:           imm,
			intImmediate:    imm,
			intImmediateRaw: litVal,
			hasIntImmediate: true,
			hasIntRaw:       true,
			operator:        operator,
			node:            expr,
		}, true
	case "<", ">", ">=", "==", "!=":
		return bytecodeInstruction{
			op:              bytecodeOpBinaryIntCompareSlotConst,
			target:          slot,
			value:           imm,
			intImmediate:    imm,
			intImmediateRaw: litVal,
			hasIntImmediate: true,
			hasIntRaw:       true,
			operator:        operator,
			node:            expr,
		}, true
	default:
		return bytecodeInstruction{}, false
	}
}

func bytecodeSlotConstIntegerLiteralImmediate(ctx *bytecodeLoweringContext, lit *ast.IntegerLiteral) (runtime.IntegerValue, int64, bool) {
	if lit == nil || lit.Value == nil || !lit.Value.IsInt64() {
		return runtime.IntegerValue{}, 0, false
	}
	litVal := lit.Value.Int64()
	kind := runtime.IntegerI32
	if lit.IntegerType == nil {
		// A literal that adopted another type from its context (spec 6.1.1)
		// is lowered as if it carried that suffix.
		if carrier, ok := ctx.contextualIntegerCarrier(lit); ok {
			if carrier == "" {
				return runtime.IntegerValue{}, 0, false
			}
			kind = runtime.IntegerType(carrier)
			if err := ensureFitsInt64Type(kind, litVal); err != nil {
				return runtime.IntegerValue{}, 0, false
			}
			return runtime.NewSmallInt(litVal, kind), litVal, true
		}
		if litVal < math.MinInt32 || litVal > math.MaxInt32 {
			return runtime.IntegerValue{}, 0, false
		}
		return runtime.NewSmallInt(litVal, kind), litVal, true
	}
	kind = runtime.IntegerType(*lit.IntegerType)
	if _, ok := lookupIntegerInfo(kind); !ok {
		return runtime.IntegerValue{}, 0, false
	}
	if err := ensureFitsInt64Type(kind, litVal); err != nil {
		return runtime.IntegerValue{}, 0, false
	}
	return runtime.NewSmallInt(litVal, kind), litVal, true
}

func bytecodeJumpIfFalseBinarySlotConstInstruction(ctx *bytecodeLoweringContext, expr ast.Expression) (bytecodeInstruction, bool) {
	binary, ok := expr.(*ast.BinaryExpression)
	if !ok || binary == nil || bytecodeDesignationRegionNode(binary) {
		return bytecodeInstruction{}, false
	}
	instr, ok := bytecodeBinarySlotConstInstruction(ctx, binary)
	if !ok {
		return bytecodeInstruction{}, false
	}
	op := bytecodeOpJumpIfIntLessEqualSlotConstFalse
	if instr.op == bytecodeOpBinaryIntCompareSlotConst {
		op = bytecodeOpJumpIfIntCompareSlotConstFalse
	} else if instr.op != bytecodeOpBinaryIntLessEqualSlotConst {
		return bytecodeInstruction{}, false
	}
	return bytecodeInstruction{
		op:              op,
		target:          -1,
		argCount:        instr.target,
		value:           instr.value,
		intImmediate:    instr.intImmediate,
		intImmediateRaw: instr.intImmediateRaw,
		hasIntImmediate: instr.hasIntImmediate,
		hasIntRaw:       instr.hasIntRaw,
		operator:        instr.operator,
		node:            instr.node,
	}, true
}

func bytecodeStoreSlotBinarySlotConstInstruction(ctx *bytecodeLoweringContext, targetName string, expr ast.Expression, node ast.Node) (bytecodeInstruction, bool) {
	if ctx == nil || targetName == "" {
		return bytecodeInstruction{}, false
	}
	binary, ok := expr.(*ast.BinaryExpression)
	if !ok || binary == nil || bytecodeDesignationRegionNode(binary) {
		return bytecodeInstruction{}, false
	}
	left, ok := binary.Left.(*ast.Identifier)
	if !ok || left == nil || left.Name != targetName {
		return bytecodeInstruction{}, false
	}
	instr, ok := bytecodeBinarySlotConstInstruction(ctx, binary)
	if !ok {
		return bytecodeInstruction{}, false
	}
	if ctx.slotKind(instr.target) == bytecodeCellKindI32 {
		return bytecodeInstruction{}, false
	}
	switch instr.op {
	case bytecodeOpBinaryIntAddSlotConst, bytecodeOpBinaryIntSubSlotConst, bytecodeOpBinaryIntMulSlotConst, bytecodeOpBinaryIntModSlotConst:
	default:
		return bytecodeInstruction{}, false
	}
	instr.op = bytecodeOpStoreSlotBinaryIntSlotConst
	instr.name = targetName
	instr.node = node
	return instr, true
}

func bytecodeReturnIfBinarySlotConstInstruction(ctx *bytecodeLoweringContext, condition ast.Expression, body *ast.BlockExpression) (bytecodeInstruction, bool) {
	if ctx == nil || body == nil || len(body.Body) != 1 {
		return bytecodeInstruction{}, false
	}
	ret, ok := body.Body[0].(*ast.ReturnStatement)
	if !ok || ret == nil {
		return bytecodeInstruction{}, false
	}
	instr, ok := bytecodeJumpIfFalseBinarySlotConstInstruction(ctx, condition)
	if !ok {
		return bytecodeInstruction{}, false
	}
	if returnIdent, ok := ret.Argument.(*ast.Identifier); ok && returnIdent != nil {
		returnSlot, found := ctx.lookupSlot(returnIdent.Name)
		if !found {
			return bytecodeInstruction{}, false
		}
		return bytecodeInstruction{
			op:              bytecodeOpReturnIfIntLessEqualSlotConst,
			target:          returnSlot,
			argCount:        instr.argCount,
			value:           instr.value,
			intImmediate:    instr.intImmediate,
			intImmediateRaw: instr.intImmediateRaw,
			hasIntImmediate: instr.hasIntImmediate,
			hasIntRaw:       instr.hasIntRaw,
			operator:        instr.operator,
			node:            ret,
		}, true
	}
	if lit, ok := ret.Argument.(*ast.IntegerLiteral); ok && lit != nil {
		if !contextualLiteralUsesI32(ctx.inferenceFacts, lit) {
			return bytecodeInstruction{}, false
		}
		if imm, _, ok := bytecodeSlotConstIntegerLiteralImmediate(ctx, lit); ok {
			return bytecodeInstruction{
				op:              bytecodeOpReturnConstIfIntLessEqualSlotConst,
				target:          -1,
				argCount:        instr.argCount,
				value:           imm,
				intImmediate:    instr.intImmediate,
				intImmediateRaw: instr.intImmediateRaw,
				hasIntImmediate: instr.hasIntImmediate,
				hasIntRaw:       instr.hasIntRaw,
				operator:        instr.operator,
				node:            ret,
			}, true
		}
	}
	return bytecodeInstruction{}, false
}
