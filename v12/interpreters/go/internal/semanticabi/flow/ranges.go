package flow

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

func (lower *lowerer) lowerRange(expression *ast.RangeExpression) (uint32, error) {
	if expression == nil || expression.Start == nil || expression.End == nil {
		return 0, fmt.Errorf("semanticabi flow: incomplete range expression")
	}
	start, err := lower.lowerExpression(expression.Start)
	if err != nil {
		return 0, err
	}
	end, err := lower.lowerExpression(expression.End)
	if err != nil {
		return 0, err
	}
	name := "exclusive_range"
	flags := semanticabi.CallTargetRangeExclusive
	if expression.Inclusive {
		name = "inclusive_range"
		flags = semanticabi.CallTargetRangeInclusive
	}
	resultType := lower.tables.typeIndex("Array")
	target := lower.tables.callTargetWithFlags(
		semanticabi.CallTargetMember,
		"",
		lower.dynamicType(),
		name,
		2,
		resultType,
		flags,
	)
	result := lower.newRegister(resultType)
	return result, lower.emit(
		expression,
		semanticabi.OpInvoke,
		result,
		target,
		resultType,
		start,
		end,
	)
}
