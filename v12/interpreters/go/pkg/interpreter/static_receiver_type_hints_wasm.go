//go:build js && wasm

package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) checkedArrayUnionElementType(_ *ast.ArrayLiteral) ast.TypeExpression {
	return nil
}

func (i *Interpreter) staticReceiverTypeForCall(_ *ast.FunctionCall, _ *runtime.Environment) ast.TypeExpression {
	return nil
}

func (i *Interpreter) staticAssignmentDestinationType(_ ast.AssignmentTarget) ast.TypeExpression {
	return nil
}
