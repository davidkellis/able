package compiler

import (
	"able/interpreter-go/pkg/ast"
	"fmt"
)

func scopeUsesPropagation(ctx *compileContext) bool {
	if ctx == nil {
		return false
	}
	node := ctx.propagationNode
	if node == nil && ctx.function != nil && ctx.function.Definition != nil {
		node = ctx.function.Definition.Body
	}
	if node == nil {
		return false
	}
	found := false
	ast.Walk(node, func(child ast.Node) bool {
		switch child.(type) {
		case *ast.LambdaExpression, *ast.FunctionDefinition:
			return false
		case *ast.PropagationExpression:
			found = true
			return false
		}
		return !found
	})
	return found
}

// Propagation returns a language value. A separate return control lets ensure
// cleanup run and keeps rescue/or from treating this return as a raised error.
func (g *generator) propagationReturnLines(ctx *compileContext, value string, actual ...string) ([]string, bool) {
	if !scopeUsesPropagation(ctx) {
		return g.lowerControlTransfer(ctx, g.raiseControlExpr("nil", value))
	}
	if ctx.controlCaptureVar == "" && ctx.controlMode == "" {
		typ := "runtime.Value"
		if len(actual) > 0 {
			typ = actual[0]
		}
		if typ == ctx.returnType || ctx.returnType == "runtime.Value" {
			return []string{fmt.Sprintf("return %s, nil", value)}, true
		}
		if wrapped, ok := g.nativeUnionWrapExpr(ctx.returnType, typ, value); ok {
			return []string{fmt.Sprintf("return %s, nil", wrapped)}, true
		}
	}
	control := fmt.Sprintf("&__ableControl{Kind: __ableControlReturn, Value: %s}", value)
	return g.lowerCapturedControlTransfer(ctx, control)
}

// Only captured expression controls can carry a local propagation return.
// Ordinary callee controls and raised errors do not need a value conversion.
func (g *generator) lowerCapturedControlTransfer(ctx *compileContext, control string) ([]string, bool) {
	transfer := ctx.child()
	transfer.handlingPropagationReturn = true
	return g.lowerControlTransfer(transfer, control)
}

func (g *generator) propagatedControlReturnLines(ctx *compileContext, control string) ([]string, bool) {
	if g.isVoidType(ctx.returnType) {
		return nil, true // Inferred void entry behavior remains a separate contract.
	}
	failure := ctx.newTemp()
	failed := ctx.newTemp()
	conversion := ctx.child()
	conversion.controlCaptureVar, conversion.controlCaptureLabel = failure, failed
	conversion.controlCaptureBreak = false
	lines, result, ok := g.lowerExpectRuntimeValue(conversion, fmt.Sprintf("__able_control_value(%s)", control), ctx.returnType)
	if !ok {
		ctx.setReason("propagated return cannot use the declared carrier")
		return nil, false
	}
	zero, ok := g.zeroValueExpr(ctx.returnType)
	if !ok {
		return nil, false
	}
	body := []string{fmt.Sprintf("var %s *__ableControl", failure), "{"}
	body = append(body, indentLines(lines, 1)...)
	body = append(body, fmt.Sprintf("\treturn %s, nil", result), "}",
		fmt.Sprintf("if false { goto %s }", failed), failed+":",
		fmt.Sprintf("return %s, %s", zero, failure))
	output := []string{fmt.Sprintf("if %s != nil && %s.Kind == __ableControlReturn {", control, control)}
	output = append(output, indentLines(body, 1)...)
	return append(output, "}"), true
}
