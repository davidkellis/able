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

func (i *Interpreter) floatLiteralSuffix(literal *ast.FloatLiteral) runtime.FloatType {
	if literal != nil && literal.FloatType != nil {
		return runtime.FloatType(*literal.FloatType)
	}
	return runtime.FloatF64
}

func (ctx *bytecodeLoweringContext) floatLiteralKind(literal *ast.FloatLiteral) runtime.FloatType {
	if literal != nil && literal.FloatType != nil {
		return runtime.FloatType(*literal.FloatType)
	}
	return runtime.FloatF64
}

func (ctx *bytecodeLoweringContext) contextualIntegerCarrier(_ *ast.IntegerLiteral) (string, bool) {
	return "", false
}

func (i *Interpreter) checkedTypeParameter(_ ast.Node) (string, bool) { return "", false }

func (ctx *bytecodeLoweringContext) binaryUsesTypeParameter(_ *ast.BinaryExpression) bool {
	return false
}

func (i *Interpreter) callableUsesGenericLiterals(_ ast.Node) bool { return false }

func (ctx *bytecodeLoweringContext) literalAdoptsTypeParameter(_ ast.Node) bool { return false }
