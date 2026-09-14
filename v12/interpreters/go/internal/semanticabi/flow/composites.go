package flow

import (
	"fmt"
	"strings"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

func (lower *lowerer) lowerStructLiteral(literal *ast.StructLiteral) (uint32, error) {
	typeName := "dynamic"
	if literal.StructType != nil {
		typeName = literal.StructType.Name
	}
	arguments := make([]uint32, 0, len(literal.FunctionalUpdateSources)+len(literal.Fields))
	for _, source := range literal.FunctionalUpdateSources {
		value, err := lower.lowerExpression(source)
		if err != nil {
			return 0, err
		}
		arguments = append(arguments, value)
	}
	fieldNames := make([]string, 0, len(literal.Fields))
	for index, field := range literal.Fields {
		if field == nil {
			return 0, fmt.Errorf("semanticabi flow: struct literal has empty field %d", index)
		}
		name := fmt.Sprintf("#%d", index)
		if field.Name != nil {
			name = field.Name.Name
		}
		fieldNames = append(fieldNames, name)
		expression := field.Value
		if expression == nil && field.IsShorthand && field.Name != nil {
			expression = field.Name
		}
		if expression == nil {
			return 0, fmt.Errorf("semanticabi flow: struct literal has valueless field %d", index)
		}
		value, err := lower.lowerExpression(expression)
		if err != nil {
			return 0, err
		}
		arguments = append(arguments, value)
	}
	resultType := lower.tables.typeIndex(typeName)
	targetName := fmt.Sprintf(
		"struct_literal|%t|%d|%s",
		literal.IsPositional,
		len(literal.FunctionalUpdateSources),
		strings.Join(fieldNames, "\x1f"),
	)
	target := lower.tables.callTarget(
		semanticabi.CallTargetBuiltin,
		"",
		resultType,
		targetName,
		uint32(len(arguments)),
		resultType,
	)
	result := lower.newRegister(resultType)
	operands := []uint32{result, target, resultType}
	operands = append(operands, arguments...)
	return result, lower.emit(literal, semanticabi.OpInvoke, operands...)
}

func (lower *lowerer) lowerMemberAssignment(assignment *ast.AssignmentExpression, member *ast.MemberAccessExpression, right uint32) (uint32, error) {
	if assignment.Operator != ast.AssignmentAssign {
		return 0, fmt.Errorf("semanticabi flow: compound member assignment %q is not admitted", assignment.Operator)
	}
	receiver, err := lower.lowerExpression(member.Object)
	if err != nil {
		return 0, err
	}
	name, err := requireIdentifier(member.Member)
	if err != nil {
		return 0, err
	}
	typeID := lower.registerType(right)
	target := lower.tables.callTarget(
		semanticabi.CallTargetBuiltin,
		"",
		lower.registerType(receiver),
		"set_member|"+name.Name,
		2,
		typeID,
	)
	result := lower.newRegister(typeID)
	return result, lower.emit(
		assignment,
		semanticabi.OpInvoke,
		result,
		target,
		typeID,
		receiver,
		right,
	)
}
