package flow

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

func (lower *lowerer) lowerImplicitMember(
	expression *ast.ImplicitMemberExpression,
) (uint32, error) {
	if expression == nil || expression.Member == nil {
		return 0, fmt.Errorf(
			"semanticabi flow: implicit member requires identifier",
		)
	}
	if lower.implicitReceiver == nil {
		return 0, fmt.Errorf(
			"semanticabi flow: implicit member #%s requires a first parameter",
			expression.Member.Name,
		)
	}
	typeID := lower.dynamicType()
	result := lower.newRegister(typeID)
	return result, lower.emit(
		expression,
		semanticabi.OpGetMemberValue,
		result,
		typeID,
		lower.implicitReceiver.register,
		lower.tables.symbol(expression.Member.Name),
	)
}

func (lower *lowerer) lowerImplicitMemberAssignment(
	assignment *ast.AssignmentExpression,
	member *ast.ImplicitMemberExpression,
	right uint32,
) (uint32, error) {
	if member == nil || member.Member == nil {
		return 0, fmt.Errorf(
			"semanticabi flow: implicit member assignment requires identifier",
		)
	}
	if lower.implicitReceiver == nil {
		return 0, fmt.Errorf(
			"semanticabi flow: implicit member #%s requires a first parameter",
			member.Member.Name,
		)
	}
	if assignment.Operator != ast.AssignmentAssign {
		return 0, fmt.Errorf(
			"semanticabi flow: compound implicit member assignment %q is not admitted",
			assignment.Operator,
		)
	}
	typeID := lower.registerType(right)
	target := lower.tables.callTarget(
		semanticabi.CallTargetBuiltin,
		"",
		lower.implicitReceiver.typeID,
		"set_member|"+member.Member.Name,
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
		lower.implicitReceiver.register,
		right,
	)
}
