package compiler

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// compileUnwrapExpression lowers postfix `!!` (spec §11.2.3): the operand is
// boxed as a runtime value; nil raises UnwrapError and an Error raises itself.
func (g *generator) compileUnwrapExpression(ctx *compileContext, expr *ast.UnwrapExpression, expected string) ([]string, string, string, bool) {
	if expr == nil || expr.Expression == nil {
		ctx.setReason("missing unwrap expression")
		return nil, "", "", false
	}
	valueCtx := ctx.child()
	valueCtx.discardResult = false
	valueLines, valueExpr, valueType, ok := g.compileTailExpression(valueCtx, "", expr.Expression)
	if !ok {
		return nil, "", "", false
	}
	lines := append([]string{}, valueLines...)
	boxLines, boxed, ok := g.lowerRuntimeValue(ctx, valueExpr, valueType)
	if !ok {
		ctx.setReason("unwrap operand conversion unsupported")
		return nil, "", "", false
	}
	lines = append(lines, boxLines...)
	valueTemp := ctx.newTemp()
	lines = append(lines, fmt.Sprintf("%s := %s", valueTemp, boxed))
	transferLines, ok := g.lowerControlTransfer(ctx, "control")
	if !ok {
		return nil, "", "", false
	}
	nodeName := g.diagNodeName(expr, "*ast.UnwrapExpression", "unwrap")
	lines = append(lines, fmt.Sprintf("if control := __able_unwrap_or_raise(%s, %s); control != nil {", nodeName, valueTemp))
	lines = append(lines, indentLines(transferLines, 1)...)
	lines = append(lines, "}")
	resultType := expected
	if resultType == "" {
		resultType = "runtime.Value"
	}
	if resultType == "runtime.Value" {
		return lines, valueTemp, resultType, true
	}
	convLines, converted, ok := g.lowerExpectRuntimeValue(ctx, valueTemp, resultType)
	if !ok {
		ctx.setReason("unwrap result type mismatch")
		return nil, "", "", false
	}
	return append(lines, convLines...), converted, resultType, true
}
