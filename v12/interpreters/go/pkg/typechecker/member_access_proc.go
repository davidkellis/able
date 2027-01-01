package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (c *Checker) futureStatusType() Type {
	if c == nil || c.global == nil {
		return StructType{StructName: "FutureStatus"}
	}
	if typ, ok := c.global.Lookup("FutureStatus"); ok && typ != nil {
		return typ
	}
	return StructType{StructName: "FutureStatus"}
}

func (c *Checker) futureMemberFunction(name string, future FutureType, node ast.Node) (Type, []Diagnostic) {
	var diags []Diagnostic
	switch name {
	case "status":
		return FunctionType{
			Params: nil,
			Return: c.futureStatusType(),
		}, diags
	case "value":
		return FunctionType{
			Params: nil,
			Return: futureOutcomeType(future.Result),
		}, diags
	case "cancel":
		return FunctionType{
			Params: nil,
			Return: StructType{StructName: "void"},
		}, diags
	default:
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: a task has no member '%s'%s", name, taskNote(taskOf(node), future)),
			Node:    node,
		})
		return UnknownType{}, diags
	}
}

func taskOf(node ast.Node) ast.Node {
	if member, ok := node.(*ast.MemberAccessExpression); ok {
		return member.Object
	}
	return nil
}

// futureOutcomeType is what value() yields. A task that always raises has no
// result type to report, so its outcome is not claimed either.
func futureOutcomeType(result Type) Type {
	if result == nil || isUnknownType(result) {
		return UnknownType{}
	}
	return futureOutcome(result)
}
