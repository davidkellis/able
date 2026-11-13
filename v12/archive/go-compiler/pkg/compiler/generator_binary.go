package compiler

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

func (g *generator) compileBinaryExpression(ctx *compileContext, expr *ast.BinaryExpression, expected string) ([]string, string, string, bool) {
	if expr == nil {
		ctx.setReason("missing binary expression")
		return nil, "", "", false
	}
	if expr.Operator == "|>" || expr.Operator == "|>>" {
		return g.compilePipeExpression(ctx, expr, expected)
	}
	if expr.Operator == "&&" || expr.Operator == "||" {
		return g.compileLogicalBinaryExpression(ctx, expr, expected)
	}
	// Compile operands once for all non-logical operators. A shift count
	// keeps its own type (spec 6.3.2): it is not converted to the operand's.
	var (
		operandLines     []string
		left, leftType   string
		right, rightType string
		ok               bool
	)
	if isShiftOperator(expr.Operator) {
		operandLines, left, leftType, right, rightType, ok = g.compileShiftOperands(ctx, expr.Left, expr.Right)
	} else {
		operandLines, left, leftType, right, rightType, ok = g.compileBinaryOperands(ctx, expr.Left, expr.Right)
	}
	if !ok {
		return nil, "", "", false
	}
	if expr.Operator == "==" || expr.Operator == "!=" {
		if nilLines, nilExpr, nilType, ok := g.compileRuntimeNilComparison(ctx, expr, left, leftType, right, rightType, expected); ok {
			return append(operandLines, nilLines...), nilExpr, nilType, true
		}
	}
	// If either operand is runtime.Value or any, use runtime binary operation.
	if leftType == "runtime.Value" || rightType == "runtime.Value" || leftType == "any" || rightType == "any" {
		rtLines, rtExpr, rtType, ok := g.compileRuntimeBinaryOperation(ctx, expr.Operator, left, leftType, right, rightType, expected)
		if !ok {
			return nil, "", "", false
		}
		return append(operandLines, rtLines...), rtExpr, rtType, true
	}
	switch expr.Operator {
	case "==", "!=", "<", "<=", ">", ">=":
		if expr.Operator == "==" || expr.Operator == "!=" {
			if cmpExpr, cmpType, ok := g.compileStaticNilComparison(expr, left, leftType, right, rightType, expected); ok {
				return operandLines, cmpExpr, cmpType, true
			}
			if cmpExpr, cmpType, ok := g.compileStaticNullableEqualityComparison(expr, left, leftType, right, rightType, expected); ok {
				return operandLines, cmpExpr, cmpType, true
			}
			if unionLines, unionExpr, unionType, ok := g.compileStaticNativeUnionEqualityComparison(ctx, expr.Operator, left, leftType, right, rightType, expected); ok {
				return append(operandLines, unionLines...), unionExpr, unionType, true
			}
		}
		if leftType != rightType {
			ctx.setReason("comparison operand type mismatch")
			return nil, "", "", false
		}
		if expr.Operator == "==" || expr.Operator == "!=" {
			if !g.isEqualityComparable(leftType) {
				if expected != "" && expected != "bool" {
					ctx.setReason("comparison expression type mismatch")
					return nil, "", "", false
				}
				rtLines, rtExpr, rtType, ok := g.compileRuntimeBinaryOperation(ctx, expr.Operator, left, leftType, right, rightType, "bool")
				if !ok {
					return nil, "", "", false
				}
				return append(operandLines, rtLines...), rtExpr, rtType, true
			}
		} else if !g.isOrderedComparable(leftType) {
			if expected != "" && expected != "bool" {
				ctx.setReason("comparison expression type mismatch")
				return nil, "", "", false
			}
			rtLines, rtExpr, rtType, ok := g.compileRuntimeBinaryOperation(ctx, expr.Operator, left, leftType, right, rightType, "bool")
			if !ok {
				return nil, "", "", false
			}
			return append(operandLines, rtLines...), rtExpr, rtType, true
		}
		if expected != "" && expected != "bool" {
			ctx.setReason("comparison expression type mismatch")
			return nil, "", "", false
		}
		if g.isWideIntegerType(leftType) {
			comparison := fmt.Sprintf("(%s).Compare(%s)", left, right)
			return operandLines, fmt.Sprintf("(%s %s 0)", comparison, expr.Operator), "bool", true
		}
		return operandLines, fmt.Sprintf("(%s %s %s)", left, expr.Operator, right), "bool", true
	case "^":
		if leftType != rightType {
			ctx.setReason("binary operand type mismatch")
			return nil, "", "", false
		}
		if !g.isNumericType(leftType) {
			ctx.setReason("unsupported numeric operator type")
			return nil, "", "", false
		}
		if !g.canCoerceStaticExpr(expected, leftType) {
			ctx.setReason("binary expression type mismatch")
			return nil, "", "", false
		}
		nodeName := g.diagNodeName(expr, "*ast.BinaryExpression", "binary")
		if g.isIntegerType(leftType) {
			opLines, opExpr := g.compilePowExpression(ctx, left, right, leftType, nodeName)
			return append(operandLines, opLines...), opExpr, leftType, true
		}
		if g.isFloatType(leftType) {
			opLines, opExpr := g.compileFloatPowExpression(ctx, left, right, leftType)
			return append(operandLines, opLines...), opExpr, leftType, true
		}
		rtLines, rtExpr, rtType, ok := g.compileRuntimeBinaryOperation(ctx, expr.Operator, left, leftType, right, rightType, leftType)
		if !ok {
			return nil, "", "", false
		}
		return append(operandLines, rtLines...), rtExpr, rtType, true
	case ".&", ".|", ".^", "&", "|":
		if leftType != rightType {
			ctx.setReason("binary operand type mismatch")
			return nil, "", "", false
		}
		if !g.isIntegerType(leftType) {
			ctx.setReason("unsupported bitwise operator type")
			return nil, "", "", false
		}
		if !g.canCoerceStaticExpr(expected, leftType) {
			ctx.setReason("binary expression type mismatch")
			return nil, "", "", false
		}
		op := expr.Operator
		switch op {
		case ".&":
			op = "&"
		case ".|":
			op = "|"
		case ".^":
			op = "^"
		}
		if g.isWideIntegerType(leftType) {
			method := map[string]string{"&": "And", "|": "Or", "^": "Xor"}[op]
			return operandLines, fmt.Sprintf("(%s).%s(%s)", left, method, right), leftType, true
		}
		return operandLines, fmt.Sprintf("(%s %s %s)", left, op, right), leftType, true
	case ".<<", ".>>", "<<", ">>":
		if !g.isIntegerType(leftType) || !g.isIntegerType(rightType) {
			ctx.setReason("unsupported shift operator type")
			return nil, "", "", false
		}
		if !g.canCoerceStaticExpr(expected, leftType) {
			ctx.setReason("binary expression type mismatch")
			return nil, "", "", false
		}
		op := expr.Operator
		if op == ".<<" {
			op = "<<"
		} else if op == ".>>" {
			op = ">>"
		}
		nodeName := g.diagNodeName(expr, "*ast.BinaryExpression", "binary")
		opLines, opExpr := g.compileShiftExpression(ctx, left, right, leftType, rightType, op, nodeName)
		return append(operandLines, opLines...), opExpr, leftType, true
	case "+":
		if leftType != rightType {
			ctx.setReason("binary operand type mismatch")
			return nil, "", "", false
		}
		resultType := leftType
		if !g.isStringType(resultType) && !g.isNumericType(resultType) {
			rtLines, rtExpr, rtType, ok := g.compileRuntimeBinaryOperation(ctx, expr.Operator, left, leftType, right, rightType, expected)
			if !ok {
				return nil, "", "", false
			}
			return append(operandLines, rtLines...), rtExpr, rtType, true
		}
		if !g.canCoerceStaticExpr(expected, resultType) {
			ctx.setReason("binary expression type mismatch")
			return nil, "", "", false
		}
		if g.isIntegerType(resultType) {
			nodeName := g.diagNodeName(expr, "*ast.BinaryExpression", "binary")
			opLines, opExpr := g.compileCheckedIntegerBinaryExpression(ctx, left, right, resultType, expr.Operator, nodeName, expr.Left, expr.Right)
			return append(operandLines, opLines...), opExpr, resultType, true
		}
		if g.isFloatType(resultType) {
			opLines, opExpr := g.compileFloatBinaryExpression(ctx, left, right, expr.Operator)
			return append(operandLines, opLines...), opExpr, resultType, true
		}
		return operandLines, fmt.Sprintf("(%s %s %s)", left, expr.Operator, right), resultType, true
	case "-", "*":
		if leftType != rightType {
			ctx.setReason("binary operand type mismatch")
			return nil, "", "", false
		}
		resultType := leftType
		if !g.isNumericType(resultType) {
			rtLines, rtExpr, rtType, ok := g.compileRuntimeBinaryOperation(ctx, expr.Operator, left, leftType, right, rightType, expected)
			if !ok {
				return nil, "", "", false
			}
			return append(operandLines, rtLines...), rtExpr, rtType, true
		}
		if !g.canCoerceStaticExpr(expected, resultType) {
			ctx.setReason("binary expression type mismatch")
			return nil, "", "", false
		}
		if g.isIntegerType(resultType) {
			nodeName := g.diagNodeName(expr, "*ast.BinaryExpression", "binary")
			opLines, opExpr := g.compileCheckedIntegerBinaryExpression(ctx, left, right, resultType, expr.Operator, nodeName, expr.Left, expr.Right)
			return append(operandLines, opLines...), opExpr, resultType, true
		}
		opLines, opExpr := g.compileFloatBinaryExpression(ctx, left, right, expr.Operator)
		return append(operandLines, opLines...), opExpr, resultType, true
	case "/":
		if leftType != rightType {
			ctx.setReason("binary operand type mismatch")
			return nil, "", "", false
		}
		if !g.isNumericType(leftType) {
			rtLines, rtExpr, rtType, ok := g.compileRuntimeBinaryOperation(ctx, expr.Operator, left, leftType, right, rightType, expected)
			if !ok {
				return nil, "", "", false
			}
			return append(operandLines, rtLines...), rtExpr, rtType, true
		}
		resultType := leftType
		if g.isIntegerType(resultType) {
			resultType = "float64"
		}
		if !g.canCoerceStaticExpr(expected, resultType) {
			ctx.setReason("binary expression type mismatch")
			return nil, "", "", false
		}
		nodeName := g.diagNodeName(expr, "*ast.BinaryExpression", "binary")
		opLines, opExpr := g.compileDivisionExpression(ctx, left, right, leftType, resultType, nodeName)
		return append(operandLines, opLines...), opExpr, resultType, true
	case "//", "%":
		if leftType != rightType {
			ctx.setReason("binary operand type mismatch")
			return nil, "", "", false
		}
		if !g.isIntegerType(leftType) {
			if expr.Operator == "%" {
				rtLines, rtExpr, rtType, ok := g.compileRuntimeBinaryOperation(ctx, expr.Operator, left, leftType, right, rightType, expected)
				if !ok {
					return nil, "", "", false
				}
				return append(operandLines, rtLines...), rtExpr, rtType, true
			}
			ctx.setReason("unsupported integer operator type")
			return nil, "", "", false
		}
		if !g.canCoerceStaticExpr(expected, leftType) {
			ctx.setReason("binary expression type mismatch")
			return nil, "", "", false
		}
		nodeName := g.diagNodeName(expr, "*ast.BinaryExpression", "binary")
		opLines, opExpr := g.compileDivModExpression(ctx, left, right, leftType, expr.Operator, nodeName)
		return append(operandLines, opLines...), opExpr, leftType, true
	case "/%":
		if leftType != rightType {
			ctx.setReason("binary operand type mismatch")
			return nil, "", "", false
		}
		if !g.isIntegerType(leftType) {
			ctx.setReason("unsupported integer operator type")
			return nil, "", "", false
		}
		nodeName := g.diagNodeName(expr, "*ast.BinaryExpression", "binary")
		opLines, opExpr, opType, ok := g.compileDivModResultExpression(ctx, left, right, leftType, expected, nodeName)
		if !ok {
			ctx.setReason("unsupported /% operands")
			return nil, "", "", false
		}
		return append(operandLines, opLines...), opExpr, opType, true
	default:
		ctx.setReason("unsupported operator")
		return nil, "", "", false
	}
}

func (g *generator) compileLogicalBinaryExpression(ctx *compileContext, expr *ast.BinaryExpression, expected string) ([]string, string, string, bool) {
	leftLines, leftExpr, leftType, ok := g.compileExprLines(ctx, expr.Left, "")
	if !ok {
		return nil, "", "", false
	}
	rightLines, rightExpr, rightType, ok := g.compileExprLines(ctx, expr.Right, "")
	if !ok {
		return nil, "", "", false
	}
	if leftType == "bool" && rightType == "bool" {
		if expected != "" && expected != "bool" {
			ctx.setReason("logical expression type mismatch")
			return nil, "", "", false
		}
		resultTemp := ctx.newTemp()
		lines := append([]string{}, leftLines...)
		lines = append(lines, fmt.Sprintf("var %s bool", resultTemp))
		if expr.Operator == "&&" {
			lines = append(lines, fmt.Sprintf("if %s {", leftExpr))
			lines = append(lines, indentLines(rightLines, 1)...)
			lines = append(lines, fmt.Sprintf("\t%s = %s", resultTemp, rightExpr))
			lines = append(lines, "} else {")
			lines = append(lines, fmt.Sprintf("\t%s = false", resultTemp), "}")
		} else {
			lines = append(lines, fmt.Sprintf("if %s {", leftExpr))
			lines = append(lines, fmt.Sprintf("\t%s = true", resultTemp))
			lines = append(lines, "} else {")
			lines = append(lines, indentLines(rightLines, 1)...)
			lines = append(lines, fmt.Sprintf("\t%s = %s", resultTemp, rightExpr), "}")
		}
		return lines, resultTemp, "bool", true
	}
	leftValueLines := make([]string, 0)
	leftVal := leftExpr
	if leftType != "runtime.Value" {
		convLines, converted, ok := g.lowerRuntimeValue(ctx, leftExpr, leftType)
		if !ok {
			ctx.setReason("logical operand unsupported")
			return nil, "", "", false
		}
		leftValueLines = append(leftValueLines, convLines...)
		leftVal = converted
	}
	rightValueLines := make([]string, 0)
	rightVal := rightExpr
	if rightType != "runtime.Value" {
		convLines, converted, ok := g.lowerRuntimeValue(ctx, rightExpr, rightType)
		if !ok {
			ctx.setReason("logical operand unsupported")
			return nil, "", "", false
		}
		rightValueLines = append(rightValueLines, convLines...)
		rightVal = converted
	}
	leftTemp := ctx.newTemp()
	resultTemp := ctx.newTemp()
	lines := append([]string{}, leftLines...)
	lines = append(lines, leftValueLines...)
	lines = append(lines,
		fmt.Sprintf("%s := %s", leftTemp, leftVal),
		fmt.Sprintf("var %s runtime.Value", resultTemp),
	)
	if expr.Operator == "&&" {
		lines = append(lines, fmt.Sprintf("if __able_truthy(%s) {", leftTemp))
		lines = append(lines, indentLines(rightLines, 1)...)
		lines = append(lines, indentLines(rightValueLines, 1)...)
		lines = append(lines, fmt.Sprintf("\t%s = %s", resultTemp, rightVal))
		lines = append(lines, "} else {")
		lines = append(lines, fmt.Sprintf("\t%s = %s", resultTemp, leftTemp), "}")
	} else {
		lines = append(lines, fmt.Sprintf("if __able_truthy(%s) {", leftTemp))
		lines = append(lines, fmt.Sprintf("\t%s = %s", resultTemp, leftTemp))
		lines = append(lines, "} else {")
		lines = append(lines, indentLines(rightLines, 1)...)
		lines = append(lines, indentLines(rightValueLines, 1)...)
		lines = append(lines, fmt.Sprintf("\t%s = %s", resultTemp, rightVal), "}")
	}
	if expected != "" && expected != "runtime.Value" {
		convLines, converted, ok := g.lowerExpectRuntimeValue(ctx, resultTemp, expected)
		if !ok {
			ctx.setReason("logical expression type mismatch")
			return nil, "", "", false
		}
		lines = append(lines, convLines...)
		return lines, converted, expected, true
	}
	return lines, resultTemp, "runtime.Value", true
}

func (g *generator) compilePipeExpression(ctx *compileContext, expr *ast.BinaryExpression, expected string) ([]string, string, string, bool) {
	if expr == nil {
		ctx.setReason("missing pipe expression")
		return nil, "", "", false
	}
	leftLines, leftExpr, leftType, ok := g.compileExprLines(ctx, expr.Left, "")
	if !ok {
		return nil, "", "", false
	}
	subjectConvLines, subjectValue, ok := g.lowerRuntimeValue(ctx, leftExpr, leftType)
	if !ok {
		ctx.setReason("pipe subject unsupported")
		return nil, "", "", false
	}
	subjectTemp := ctx.newTemp()
	lines := append([]string{}, leftLines...)
	lines = append(lines, subjectConvLines...)
	lines = append(lines, fmt.Sprintf("%s := %s", subjectTemp, subjectValue))

	pipeCtx := ctx.child()
	subjectParam := paramInfo{Name: subjectTemp, GoName: subjectTemp, GoType: "runtime.Value"}
	pipeCtx.locals[subjectTemp] = subjectParam
	pipeCtx.implicitReceiver = subjectParam
	pipeCtx.hasImplicitReceiver = true

	if placeholderExpr, placeholderType, ok := g.compilePlaceholderLambda(pipeCtx, expr.Right, ""); ok {
		rhsTemp := ctx.newTemp()
		lines = append(lines, fmt.Sprintf("%s := %s", rhsTemp, placeholderExpr))
		if info := g.nativeCallableInfoForGoType(placeholderType); info != nil && len(info.ParamGoTypes) == 1 {
			return g.finishNativeCallableCall(ctx, lines, rhsTemp, info, []string{subjectTemp}, "", expected)
		}
		rhsConvLines, rhsValue, ok := g.lowerRuntimeValue(ctx, rhsTemp, placeholderType)
		if !ok {
			ctx.setReason("pipe placeholder callable unsupported")
			return nil, "", "", false
		}
		lines = append(lines, rhsConvLines...)
		rhsTemp = ctx.newTemp()
		lines = append(lines, fmt.Sprintf("%s := %s", rhsTemp, rhsValue))
		callTemp := ctx.newTemp()
		argsTemp := ctx.newTemp()
		lines = append(lines, fmt.Sprintf("var %s []runtime.Value", argsTemp))
		lines = append(lines, fmt.Sprintf("switch %s.(type) { case runtime.BoundMethodValue, *runtime.BoundMethodValue, runtime.NativeBoundMethodValue, *runtime.NativeBoundMethodValue: %s = nil; default: %s = []runtime.Value{%s} }", rhsTemp, argsTemp, argsTemp, subjectTemp))
		var callOK bool
		lines, callTemp, callOK = g.appendRuntimeCallControlLines(ctx, lines, fmt.Sprintf("__able_call_value(%s, %s, nil)", rhsTemp, argsTemp))
		if !callOK {
			return nil, "", "", false
		}
		return g.pipeResultLines(ctx, expected, lines, callTemp)
	}

	if call, ok := expr.Right.(*ast.FunctionCall); ok {
		calleeLines, calleeExpr, calleeType, ok := g.compileExprLines(pipeCtx, call.Callee, "")
		if !ok {
			return nil, "", "", false
		}
		lines = append(lines, calleeLines...)
		calleeConvLines, calleeValue, ok := g.lowerRuntimeValue(ctx, calleeExpr, calleeType)
		if !ok {
			ctx.setReason("pipe call target unsupported")
			return nil, "", "", false
		}
		calleeTemp := ctx.newTemp()
		lines = append(lines, calleeConvLines...)
		lines = append(lines, fmt.Sprintf("%s := %s", calleeTemp, calleeValue))
		argTemps := make([]string, 0, len(call.Arguments))
		for _, arg := range call.Arguments {
			argLines, argExpr, argType, ok := g.compileExprLines(pipeCtx, arg, "")
			if !ok {
				return nil, "", "", false
			}
			lines = append(lines, argLines...)
			argConvLines, argValue, ok := g.lowerRuntimeValue(ctx, argExpr, argType)
			if !ok {
				ctx.setReason("pipe call argument unsupported")
				return nil, "", "", false
			}
			argTemp := ctx.newTemp()
			lines = append(lines, argConvLines...)
			lines = append(lines, fmt.Sprintf("%s := %s", argTemp, argValue))
			argTemps = append(argTemps, argTemp)
		}
		argsTemp := ctx.newTemp()
		lines = append(lines, fmt.Sprintf("var %s []runtime.Value", argsTemp))
		lines = append(lines, fmt.Sprintf("switch %s.(type) { case runtime.BoundMethodValue, *runtime.BoundMethodValue, runtime.NativeBoundMethodValue, *runtime.NativeBoundMethodValue: %s = %s; default: %s = %s }", calleeTemp, argsTemp, runtimeValueSlice(argTemps), argsTemp, runtimeValueSliceWithSubject(subjectTemp, argTemps)))
		callTemp := ctx.newTemp()
		callNode := g.diagNodeName(call, "*ast.FunctionCall", "call")
		var callOK bool
		lines, callTemp, callOK = g.appendRuntimeCallControlLines(ctx, lines, fmt.Sprintf("__able_call_value(%s, %s, %s)", calleeTemp, argsTemp, callNode))
		if !callOK {
			return nil, "", "", false
		}
		return g.pipeResultLines(ctx, expected, lines, callTemp)
	}

	rhsLines, rhsExpr, rhsType, ok := g.compileExprLines(pipeCtx, expr.Right, "")
	if !ok {
		return nil, "", "", false
	}
	lines = append(lines, rhsLines...)
	rhsConvLines, rhsValue, ok := g.lowerRuntimeValue(ctx, rhsExpr, rhsType)
	if !ok {
		ctx.setReason("pipe rhs unsupported")
		return nil, "", "", false
	}
	rhsTemp := ctx.newTemp()
	lines = append(lines, rhsConvLines...)
	lines = append(lines, fmt.Sprintf("%s := %s", rhsTemp, rhsValue))
	argsTemp := ctx.newTemp()
	lines = append(lines, fmt.Sprintf("var %s []runtime.Value", argsTemp))
	lines = append(lines, fmt.Sprintf("switch %s.(type) { case runtime.BoundMethodValue, *runtime.BoundMethodValue, runtime.NativeBoundMethodValue, *runtime.NativeBoundMethodValue: %s = nil; default: %s = []runtime.Value{%s} }", rhsTemp, argsTemp, argsTemp, subjectTemp))
	callTemp := ctx.newTemp()
	var callOK bool
	lines, callTemp, callOK = g.appendRuntimeCallControlLines(ctx, lines, fmt.Sprintf("__able_call_value(%s, %s, nil)", rhsTemp, argsTemp))
	if !callOK {
		return nil, "", "", false
	}
	return g.pipeResultLines(ctx, expected, lines, callTemp)
}

func (g *generator) pipeResultLines(ctx *compileContext, expected string, lines []string, resultTemp string) ([]string, string, string, bool) {
	if g.isVoidType(expected) {
		lines = append(lines, fmt.Sprintf("_ = %s", resultTemp))
		return lines, "struct{}{}", "struct{}", true
	}
	if expected != "" && expected != "runtime.Value" {
		convLines, converted, ok := g.lowerExpectRuntimeValue(ctx, resultTemp, expected)
		if !ok {
			ctx.setReason("pipe result type mismatch")
			return nil, "", "", false
		}
		lines = append(lines, convLines...)
		return lines, converted, expected, true
	}
	return lines, resultTemp, "runtime.Value", true
}

func runtimeValueSlice(args []string) string {
	if len(args) == 0 {
		return "nil"
	}
	return "[]runtime.Value{" + strings.Join(args, ", ") + "}"
}

func runtimeValueSliceWithSubject(subject string, args []string) string {
	if len(args) == 0 {
		return "[]runtime.Value{" + subject + "}"
	}
	all := append([]string{subject}, args...)
	return "[]runtime.Value{" + strings.Join(all, ", ") + "}"
}

func (g *generator) compileRuntimeBinaryOperation(ctx *compileContext, op string, leftExpr string, leftType string, rightExpr string, rightType string, expected string) ([]string, string, string, bool) {
	leftLines, leftVal, ok := g.lowerRuntimeValue(ctx, leftExpr, leftType)
	if !ok {
		ctx.setReason("binary operand unsupported")
		return nil, "", "", false
	}
	rightLines, rightVal, ok := g.lowerRuntimeValue(ctx, rightExpr, rightType)
	if !ok {
		ctx.setReason("binary operand unsupported")
		return nil, "", "", false
	}
	var lines []string
	lines = append(lines, leftLines...)
	lines = append(lines, rightLines...)
	resultTemp := ctx.newTemp()
	controlTemp := ctx.newTemp()
	lines = append(lines, fmt.Sprintf("%s, %s := __able_binary_op(%q, %s, %s)", resultTemp, controlTemp, op, leftVal, rightVal))
	controlLines, ok := g.lowerControlCheck(ctx, controlTemp)
	if !ok {
		return nil, "", "", false
	}
	lines = append(lines, controlLines...)
	expr := resultTemp
	switch op {
	case "==", "!=", "<", "<=", ">", ">=":
		if expected != "" && expected != "bool" {
			ctx.setReason("comparison expression type mismatch")
			return nil, "", "", false
		}
		convLines, converted, ok := g.lowerExpectRuntimeValue(ctx, expr, "bool")
		if !ok {
			ctx.setReason("comparison expression type mismatch")
			return nil, "", "", false
		}
		lines = append(lines, convLines...)
		return lines, converted, "bool", true
	}
	if expected != "" && expected != "runtime.Value" {
		convLines, converted, ok := g.lowerExpectRuntimeValue(ctx, expr, expected)
		if !ok {
			ctx.setReason("binary expression type mismatch")
			return nil, "", "", false
		}
		lines = append(lines, convLines...)
		return lines, converted, expected, true
	}
	return lines, expr, "runtime.Value", true
}

func (g *generator) compileBinaryOperands(ctx *compileContext, leftExpr ast.Expression, rightExpr ast.Expression) ([]string, string, string, string, string, bool) {
	if g.isUntypedNumericLiteral(leftExpr) && g.isUntypedNumericLiteral(rightExpr) {
		if g.isUntypedFloatLiteral(leftExpr) || g.isUntypedFloatLiteral(rightExpr) {
			expected := "float64"
			leftLines, left, leftType, ok := g.compileExprLines(ctx, leftExpr, expected)
			if !ok {
				return nil, "", "", "", "", false
			}
			rightLines, right, rightType, ok := g.compileExprLines(ctx, rightExpr, expected)
			if !ok {
				return nil, "", "", "", "", false
			}
			lines := append([]string{}, leftLines...)
			lines = append(lines, rightLines...)
			return lines, left, leftType, right, rightType, true
		}
	}
	if g.isUntypedNumericLiteral(leftExpr) && !g.isUntypedNumericLiteral(rightExpr) {
		rightLines, right, rightType, ok := g.compileExprLines(ctx, rightExpr, "")
		if !ok {
			return nil, "", "", "", "", false
		}
		leftLines, left, leftType, ok := g.compileExprLines(ctx, leftExpr, rightType)
		if !ok {
			return nil, "", "", "", "", false
		}
		lines := append([]string{}, rightLines...)
		lines = append(lines, leftLines...)
		return lines, left, leftType, right, rightType, true
	}
	if isNilLiteralExpression(leftExpr) && !isNilLiteralExpression(rightExpr) {
		rightLines, right, rightType, ok := g.compileExprLines(ctx, rightExpr, "")
		if !ok {
			return nil, "", "", "", "", false
		}
		leftLines, left, leftType, ok := g.compileExprLines(ctx, leftExpr, rightType)
		if !ok {
			return nil, "", "", "", "", false
		}
		lines := append([]string{}, rightLines...)
		lines = append(lines, leftLines...)
		return lines, left, leftType, right, rightType, true
	}
	leftLines, left, leftType, ok := g.compileExprLines(ctx, leftExpr, "")
	if !ok {
		return nil, "", "", "", "", false
	}
	rightLines, right, rightType, ok := g.compileExprLines(ctx, rightExpr, leftType)
	if !ok {
		return nil, "", "", "", "", false
	}
	lines := append([]string{}, leftLines...)
	lines = append(lines, rightLines...)
	return lines, left, leftType, right, rightType, true
}

func (g *generator) isUntypedFloatLiteral(expr ast.Expression) bool {
	switch lit := expr.(type) {
	case *ast.FloatLiteral:
		return lit != nil && lit.FloatType == nil
	default:
		return false
	}
}

func (g *generator) bitSizeExpr(goType string) string {
	switch goType {
	case "int", "uint":
		return "bridge.NativeIntBits"
	default:
		return fmt.Sprintf("%d", g.intBits(goType))
	}
}

// compileDivisionExpression lowers `/`, which divides as f64 under IEEE-754
// (spec §6.3.2): a zero divisor yields ±Inf or NaN, never an error.
func (g *generator) compileDivisionExpression(ctx *compileContext, left string, right string, operandType string, resultType string, nodeName string) ([]string, string) {
	leftTemp := ctx.newTemp()
	rightTemp := ctx.newTemp()
	resultTemp := ctx.newTemp()
	lines := []string{
		fmt.Sprintf("%s := %s", leftTemp, left),
		fmt.Sprintf("%s := %s", rightTemp, right),
	}
	switch {
	case g.isWideIntegerType(operandType):
		lines = append(lines, fmt.Sprintf("%s := (%s).Float64() / (%s).Float64()", resultTemp, leftTemp, rightTemp))
	case g.isIntegerType(operandType):
		lines = append(lines, fmt.Sprintf("%s := float64(%s) / float64(%s)", resultTemp, leftTemp, rightTemp))
	default:
		lines = append(lines, fmt.Sprintf("%s := (%s / %s)", resultTemp, leftTemp, rightTemp))
	}
	return lines, resultTemp
}

func (g *generator) compileFloatBinaryExpression(ctx *compileContext, left string, right string, op string) ([]string, string) {
	leftTemp := ctx.newTemp()
	rightTemp := ctx.newTemp()
	resultTemp := ctx.newTemp()
	return []string{
		fmt.Sprintf("%s := %s", leftTemp, left),
		fmt.Sprintf("%s := %s", rightTemp, right),
		fmt.Sprintf("%s := (%s %s %s)", resultTemp, leftTemp, op, rightTemp),
	}, resultTemp
}

func (g *generator) compileDivModExpression(ctx *compileContext, left string, right string, operandType string, op string, nodeName string) ([]string, string) {
	if g.isWideIntegerType(operandType) {
		return g.compileWideDivModExpression(ctx, left, right, operandType, op, nodeName)
	}
	if lines, quotient, remainder, ok := g.inlineCheckedSignedDivModPair(ctx, left, right, operandType, nodeName); ok {
		if op == "//" {
			return lines, quotient
		}
		return lines, remainder
	}
	leftTemp := ctx.newTemp()
	rightTemp := ctx.newTemp()
	bitsExpr := g.bitSizeExpr(operandType)
	helper := "__able_divmod_signed"
	cast := "int64"
	if g.isUnsignedIntegerType(operandType) {
		helper = "__able_divmod_unsigned"
		cast = "uint64"
	}
	resultTemp := ctx.newTemp()
	controlTemp := ctx.newTemp()
	lines := []string{
		fmt.Sprintf("%s := %s", leftTemp, left),
		fmt.Sprintf("%s := %s", rightTemp, right),
	}
	if op == "//" {
		lines = append(lines, fmt.Sprintf("%s, _, %s := %s(%s(%s), %s(%s), %s, %s)", resultTemp, controlTemp, helper, cast, leftTemp, cast, rightTemp, bitsExpr, nodeName))
	} else {
		lines = append(lines, fmt.Sprintf("_, %s, %s := %s(%s(%s), %s(%s), %s, %s)", resultTemp, controlTemp, helper, cast, leftTemp, cast, rightTemp, bitsExpr, nodeName))
	}
	controlLines, ok := g.lowerControlCheck(ctx, controlTemp)
	if !ok {
		return nil, ""
	}
	lines = append(lines, controlLines...)
	return lines, fmt.Sprintf("%s(%s)", operandType, resultTemp)
}

func (g *generator) compileDivModResultExpression(ctx *compileContext, left string, right string, operandType string, expected string, nodeName string) ([]string, string, string, bool) {
	suffix, ok := g.integerTypeSuffix(operandType)
	if !ok {
		return nil, "", "", false
	}
	divModTypeExpr := ast.Gen(ast.Ty("DivMod"), ast.Ty(suffix))
	quotTemp := ctx.newTemp()
	remTemp := ctx.newTemp()
	var lines []string
	if inlineLines, quotient, remainder, inlineOK := g.inlineCheckedSignedDivModPair(ctx, left, right, operandType, nodeName); inlineOK {
		lines = append(inlineLines,
			fmt.Sprintf("%s := %s", quotTemp, quotient),
			fmt.Sprintf("%s := %s", remTemp, remainder),
		)
	} else {
		leftTemp := ctx.newTemp()
		rightTemp := ctx.newTemp()
		bitsExpr := g.bitSizeExpr(operandType)
		helper := "__able_divmod_signed"
		cast := "int64"
		if g.isUnsignedIntegerType(operandType) {
			helper = "__able_divmod_unsigned"
			cast = "uint64"
		}
		qTemp := ctx.newTemp()
		rTemp := ctx.newTemp()
		controlTemp := ctx.newTemp()
		lines = []string{
			fmt.Sprintf("%s := %s", leftTemp, left),
			fmt.Sprintf("%s := %s", rightTemp, right),
			fmt.Sprintf("%s, %s, %s := %s(%s(%s), %s(%s), %s, %s)", qTemp, rTemp, controlTemp, helper, cast, leftTemp, cast, rightTemp, bitsExpr, nodeName),
			fmt.Sprintf("%s := %s(%s)", quotTemp, operandType, qTemp),
			fmt.Sprintf("%s := %s(%s)", remTemp, operandType, rTemp),
		}
		controlLines, controlOK := g.lowerControlCheck(ctx, controlTemp)
		if !controlOK {
			return nil, "", "", false
		}
		lines = append(lines, controlLines...)
	}
	quotVal, ok := g.runtimeValueExpr(quotTemp, operandType)
	if !ok {
		return nil, "", "", false
	}
	remVal, ok := g.runtimeValueExpr(remTemp, operandType)
	if !ok {
		return nil, "", "", false
	}
	typeExpr := fmt.Sprintf("ast.Ty(%q)", suffix)
	if expected != "" && expected != "runtime.Value" && expected != "any" {
		if info := g.structInfoByGoName(expected); info != nil {
			quotientField := g.fieldInfo(info, "quotient")
			remainderField := g.fieldInfo(info, "remainder")
			if quotientField != nil && remainderField != nil && quotientField.GoType == operandType && remainderField.GoType == operandType {
				return lines, fmt.Sprintf("&%s{%s: %s, %s: %s}", info.GoName, quotientField.GoName, quotTemp, remainderField.GoName, remTemp), expected, true
			}
		}
	}
	if resultType, ok := g.lowerCarrierType(ctx, divModTypeExpr); ok && resultType != "" && resultType != "runtime.Value" && resultType != "any" {
		if info, ok := g.structInfoForTypeExpr(ctx.packageName, divModTypeExpr); ok && info != nil {
			resultExpr := fmt.Sprintf("&%s{Quotient: %s, Remainder: %s}", info.GoName, quotTemp, remTemp)
			return lines, resultExpr, resultType, true
		}
	}
	return lines, fmt.Sprintf("__able_divmod_result(%s, %s, %s)", quotVal, remVal, typeExpr), "runtime.Value", true
}

func (g *generator) compileShiftExpression(ctx *compileContext, left string, right string, operandType string, countType string, op string, nodeName string) ([]string, string) {
	leftTemp := ctx.newTemp()
	rightTemp := ctx.newTemp()
	bitsExpr := g.bitSizeExpr(operandType)
	lines := []string{
		fmt.Sprintf("%s := %s", leftTemp, left),
		fmt.Sprintf("%s := %s", rightTemp, shiftCountExpr(right, countType, operandType)),
	}
	if g.isWideIntegerType(operandType) {
		method := "ShiftLeft"
		if op == ">>" {
			method = "ShiftRight"
		}
		resultTemp := ctx.newTemp()
		okTemp := ctx.newTemp()
		controlTemp := ctx.newTemp()
		lines = append(lines,
			fmt.Sprintf("%s, %s := (%s).%s(%s)", resultTemp, okTemp, leftTemp, method, rightTemp),
			fmt.Sprintf("var %s *__ableControl", controlTemp),
			fmt.Sprintf("if !%s { %s = __able_raise_shift_out_of_range(0, %s) }", okTemp, controlTemp, nodeName),
		)
		controlLines, ok := g.lowerControlCheck(ctx, controlTemp)
		if !ok {
			return nil, ""
		}
		lines = append(lines, controlLines...)
		return lines, resultTemp
	}
	if g.isUnsignedIntegerType(operandType) {
		helper := "__able_shift_left_unsigned"
		if op == ">>" {
			helper = "__able_shift_right_unsigned"
		}
		resultTemp := ctx.newTemp()
		controlTemp := ctx.newTemp()
		lines = append(lines, fmt.Sprintf("%s, %s := %s(uint64(%s), uint64(%s), %s, %s)", resultTemp, controlTemp, helper, leftTemp, rightTemp, bitsExpr, nodeName))
		controlLines, ok := g.lowerControlCheck(ctx, controlTemp)
		if !ok {
			return nil, ""
		}
		lines = append(lines, controlLines...)
		return lines, fmt.Sprintf("%s(%s)", operandType, resultTemp)
	}
	helper := "__able_shift_left_signed"
	if op == ">>" {
		helper = "__able_shift_right_signed"
	}
	resultTemp := ctx.newTemp()
	controlTemp := ctx.newTemp()
	lines = append(lines, fmt.Sprintf("%s, %s := %s(int64(%s), int64(%s), %s, %s)", resultTemp, controlTemp, helper, leftTemp, rightTemp, bitsExpr, nodeName))
	controlLines, ok := g.lowerControlCheck(ctx, controlTemp)
	if !ok {
		return nil, ""
	}
	lines = append(lines, controlLines...)
	return lines, fmt.Sprintf("%s(%s)", operandType, resultTemp)
}

func (g *generator) compileCheckedIntegerBinaryExpression(ctx *compileContext, left string, right string, operandType string, op string, nodeName string, leftExpr ast.Expression, rightExpr ast.Expression) ([]string, string) {
	if g.isWideIntegerType(operandType) {
		return g.compileCheckedWideIntegerBinaryExpression(ctx, left, right, op, nodeName)
	}
	if inlineLines, inlineExpr, ok := g.inlineCheckedIntegerBinaryExpression(ctx, left, right, operandType, op, nodeName, leftExpr, rightExpr); ok {
		return inlineLines, inlineExpr
	}
	leftTemp := ctx.newTemp()
	rightTemp := ctx.newTemp()
	bitsExpr := g.bitSizeExpr(operandType)
	lines := []string{
		fmt.Sprintf("%s := %s", leftTemp, left),
		fmt.Sprintf("%s := %s", rightTemp, right),
	}
	if g.isUnsignedIntegerType(operandType) {
		helper := "__able_checked_add_unsigned"
		switch op {
		case "-":
			helper = "__able_checked_sub_unsigned"
		case "*":
			helper = "__able_checked_mul_unsigned"
		}
		resultTemp := ctx.newTemp()
		controlTemp := ctx.newTemp()
		lines = append(lines, fmt.Sprintf("%s, %s := %s(uint64(%s), uint64(%s), %s, %s)", resultTemp, controlTemp, helper, leftTemp, rightTemp, bitsExpr, nodeName))
		controlLines, ok := g.lowerControlCheck(ctx, controlTemp)
		if !ok {
			return nil, ""
		}
		lines = append(lines, controlLines...)
		return lines, fmt.Sprintf("%s(%s)", operandType, resultTemp)
	}
	helper := "__able_checked_add_signed"
	switch op {
	case "-":
		helper = "__able_checked_sub_signed"
	case "*":
		helper = "__able_checked_mul_signed"
	}
	resultTemp := ctx.newTemp()
	controlTemp := ctx.newTemp()
	lines = append(lines, fmt.Sprintf("%s, %s := %s(int64(%s), int64(%s), %s, %s)", resultTemp, controlTemp, helper, leftTemp, rightTemp, bitsExpr, nodeName))
	controlLines, ok := g.lowerControlCheck(ctx, controlTemp)
	if !ok {
		return nil, ""
	}
	lines = append(lines, controlLines...)
	return lines, fmt.Sprintf("%s(%s)", operandType, resultTemp)
}

func (g *generator) compilePowExpression(ctx *compileContext, left string, right string, operandType string, nodeName string) ([]string, string) {
	if g.isWideIntegerType(operandType) {
		return g.compileWidePowExpression(ctx, left, right, operandType, nodeName)
	}
	leftTemp := ctx.newTemp()
	rightTemp := ctx.newTemp()
	bitsExpr := g.bitSizeExpr(operandType)
	lines := []string{
		fmt.Sprintf("%s := %s", leftTemp, left),
		fmt.Sprintf("%s := %s", rightTemp, right),
	}
	if g.isUnsignedIntegerType(operandType) {
		resultTemp := ctx.newTemp()
		controlTemp := ctx.newTemp()
		lines = append(lines, fmt.Sprintf("%s, %s := __able_pow_unsigned(uint64(%s), uint64(%s), %s, %s)", resultTemp, controlTemp, leftTemp, rightTemp, bitsExpr, nodeName))
		controlLines, ok := g.lowerControlCheck(ctx, controlTemp)
		if !ok {
			return nil, ""
		}
		lines = append(lines, controlLines...)
		return lines, fmt.Sprintf("%s(%s)", operandType, resultTemp)
	}
	resultTemp := ctx.newTemp()
	controlTemp := ctx.newTemp()
	lines = append(lines, fmt.Sprintf("%s, %s := __able_pow_signed(int64(%s), int64(%s), %s, %s)", resultTemp, controlTemp, leftTemp, rightTemp, bitsExpr, nodeName))
	controlLines, ok := g.lowerControlCheck(ctx, controlTemp)
	if !ok {
		return nil, ""
	}
	lines = append(lines, controlLines...)
	return lines, fmt.Sprintf("%s(%s)", operandType, resultTemp)
}

// shiftCountExpr converts a shift count of any integer type to the form the
// shift of operandType takes: the same 128-bit type for a wide operand, an
// int64 otherwise. A count that cannot be represented becomes out of range,
// so the shift raises ShiftOutOfRangeError as for any other bad count.
func shiftCountExpr(count, countType, operandType string) string {
	switch operandType {
	case "runtime.Int128":
		switch countType {
		case "runtime.Int128", "":
			return count
		case "runtime.Uint128":
			return fmt.Sprintf("runtime.Int128FromBits(%s)", count)
		case "uint", "uint8", "uint16", "uint32", "uint64":
			return fmt.Sprintf("runtime.Int128FromUint64(uint64(%s))", count)
		default:
			return fmt.Sprintf("runtime.Int128FromInt64(int64(%s))", count)
		}
	case "runtime.Uint128":
		switch countType {
		case "runtime.Uint128", "":
			return count
		case "runtime.Int128":
			return fmt.Sprintf("runtime.Uint128FromBits(%s)", count)
		case "uint", "uint8", "uint16", "uint32", "uint64":
			return fmt.Sprintf("runtime.Uint128FromUint64(uint64(%s))", count)
		default:
			return fmt.Sprintf("runtime.Uint128FromInt64(int64(%s))", count)
		}
	}
	switch countType {
	case "runtime.Int128":
		return fmt.Sprintf("func(c runtime.Int128) int64 { if c.IsNegative() || c.High != 0 || c.Low > 1<<62 { return -1 }; return int64(c.Low) }(%s)", count)
	case "runtime.Uint128":
		return fmt.Sprintf("func(c runtime.Uint128) int64 { if c.High != 0 || c.Low > 1<<62 { return -1 }; return int64(c.Low) }(%s)", count)
	}
	return count
}

func isShiftOperator(op string) bool {
	return op == ".<<" || op == ".>>" || op == "<<" || op == ">>"
}

// compileShiftOperands compiles a shift's operand and count, each in its own
// type; an untyped literal operand defaults as it would on its own.
func (g *generator) compileShiftOperands(ctx *compileContext, leftExpr ast.Expression, rightExpr ast.Expression) ([]string, string, string, string, string, bool) {
	leftLines, left, leftType, ok := g.compileExprLines(ctx, leftExpr, "")
	if !ok {
		return nil, "", "", "", "", false
	}
	rightLines, right, rightType, ok := g.compileExprLines(ctx, rightExpr, "")
	if !ok {
		return nil, "", "", "", "", false
	}
	lines := append([]string{}, leftLines...)
	lines = append(lines, rightLines...)
	return lines, left, leftType, right, rightType, true
}
