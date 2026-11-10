//go:build js && wasm

package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) contextualNumericLiteralValue(_ *ast.IntegerLiteral) (runtime.Value, bool, error) {
	return nil, false, nil
}

func contextualLiteralUsesI32(_ bytecodeInferenceFacts, _ *ast.IntegerLiteral) bool {
	return true
}

func (i *Interpreter) contextualNumericLiteralCarrier(_ *ast.IntegerLiteral) string {
	return ""
}
