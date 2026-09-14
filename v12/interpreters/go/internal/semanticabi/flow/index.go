package flow

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

func (lower *lowerer) lowerIndex(index *ast.IndexExpression) (uint32, error) {
	receiver, err := lower.lowerExpression(index.Object)
	if err != nil {
		return 0, err
	}
	key, err := lower.lowerExpression(index.Index)
	if err != nil {
		return 0, err
	}
	resultType := lower.dynamicType()
	target := lower.indexTarget(
		"get",
		lower.registerType(receiver),
		2,
		resultType,
	)
	result := lower.newRegister(resultType)
	return result, lower.emit(
		index,
		semanticabi.OpIndexValue,
		result,
		target,
		resultType,
		receiver,
		key,
	)
}

func (lower *lowerer) lowerIndexAssignment(
	assignment *ast.AssignmentExpression,
	index *ast.IndexExpression,
	right uint32,
) (uint32, error) {
	if assignment.Operator == ast.AssignmentDeclare {
		return 0, fmt.Errorf("semanticabi flow: cannot use := on index assignment")
	}
	operator, ok := indexAssignmentOperator(assignment.Operator)
	if !ok {
		return 0, fmt.Errorf(
			"semanticabi flow: unsupported index assignment operator %q",
			assignment.Operator,
		)
	}
	receiver, err := lower.lowerExpression(index.Object)
	if err != nil {
		return 0, err
	}
	key, err := lower.lowerExpression(index.Index)
	if err != nil {
		return 0, err
	}
	resultType := lower.registerType(right)
	ownerType := lower.registerType(receiver)
	getTarget := lower.indexTarget("get", ownerType, 2, resultType)
	setTarget := lower.indexTarget("set", ownerType, 3, lower.dynamicType())
	result := lower.newRegister(resultType)
	return result, lower.emit(
		assignment,
		semanticabi.OpIndexAssign,
		result,
		getTarget,
		setTarget,
		resultType,
		lower.tables.symbol(operator),
		receiver,
		key,
		right,
	)
}

func (lower *lowerer) lowerPropagation(
	propagation *ast.PropagationExpression,
) (uint32, error) {
	value, err := lower.lowerExpression(propagation.Expression)
	if err != nil {
		return 0, err
	}
	resultType := lower.registerType(value)
	result := lower.newRegister(resultType)
	return result, lower.emit(
		propagation,
		semanticabi.OpPropagateValue,
		result,
		resultType,
		value,
	)
}

func (lower *lowerer) indexTarget(
	name string,
	ownerType, arity, returnType uint32,
) uint32 {
	flags := semanticabi.CallTargetIndexGet
	if name == "set" {
		flags = semanticabi.CallTargetIndexSet
	}
	return lower.tables.callTargetWithFlags(
		semanticabi.CallTargetMember,
		"",
		ownerType,
		name,
		arity,
		returnType,
		flags,
	)
}

func indexAssignmentOperator(operator ast.AssignmentOperator) (string, bool) {
	switch operator {
	case ast.AssignmentAssign:
		return "", true
	case ast.AssignmentAdd:
		return "+", true
	case ast.AssignmentSub:
		return "-", true
	case ast.AssignmentMul:
		return "*", true
	case ast.AssignmentDiv:
		return "/", true
	case ast.AssignmentMod:
		return "%", true
	case ast.AssignmentBitAnd:
		return ".&", true
	case ast.AssignmentBitOr:
		return ".|", true
	case ast.AssignmentBitXor:
		return ".^", true
	case ast.AssignmentShiftL:
		return ".<<", true
	case ast.AssignmentShiftR:
		return ".>>", true
	default:
		return "", false
	}
}
