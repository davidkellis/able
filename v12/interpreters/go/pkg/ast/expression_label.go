package ast

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// maxExpressionLabel is the longest text that ExpressionLabel gives whole.
const maxExpressionLabel = 60

// ExpressionLabel renders an expression as a program writes it, for messages.
// What has a body, and what would be long, is shortened to `...`.
func ExpressionLabel(expr Expression) string {
	text := expressionText(expr)
	if len(text) <= maxExpressionLabel {
		return text
	}
	if call, ok := expr.(*FunctionCall); ok {
		if callee := expressionText(call.Callee); len(callee) < maxExpressionLabel {
			return callee + "(...)"
		}
	}
	return "..."
}

func expressionText(expr Expression) string {
	switch e := expr.(type) {
	case *Identifier:
		return e.Name
	case *StringLiteral:
		return strconv.Quote(e.Value)
	case *CharLiteral:
		return strings.ReplaceAll(strconv.QuoteRune([]rune(e.Value + "\x00")[0]), `\x00`, `\0`)
	case *BooleanLiteral:
		return strconv.FormatBool(e.Value)
	case *NilLiteral:
		return "nil"
	case *IntegerLiteral:
		if e.Value == nil {
			return "..."
		}
		if e.IntegerType != nil {
			return e.Value.String() + "_" + string(*e.IntegerType)
		}
		return e.Value.String()
	case *FloatLiteral:
		text := strconv.FormatFloat(e.Value, 'g', -1, 64)
		if !strings.ContainsAny(text, ".e") {
			text += ".0"
		}
		if e.FloatType != nil {
			text += "_" + string(*e.FloatType)
		}
		return text
	case *ArrayLiteral:
		return "[" + expressionTexts(e.Elements) + "]"
	case *StructLiteral:
		if e.StructType == nil {
			return "{ ... }"
		}
		return e.StructType.Name + " { ... }"
	case *LambdaExpression:
		return "{ ... }"
	case *PlaceholderExpression:
		if e.Index != nil && *e.Index != 1 {
			return fmt.Sprintf("@%d", *e.Index)
		}
		return "@"
	case *ImplicitMemberExpression:
		return "#" + e.Member.Name
	case *MemberAccessExpression:
		dot := "."
		if e.Safe {
			dot = "?."
		}
		return operandText(e.Object) + dot + expressionText(e.Member)
	case *IndexExpression:
		return operandText(e.Object) + "[" + expressionText(e.Index) + "]"
	case *UnaryExpression:
		return string(e.Operator) + operandText(e.Operand)
	case *BinaryExpression:
		return operandText(e.Left) + " " + e.Operator + " " + operandText(e.Right)
	case *PropagationExpression:
		return operandText(e.Expression) + "!"
	case *UnwrapExpression:
		return operandText(e.Expression) + "!!"
	case *FunctionCall:
		arguments := e.Arguments
		trailing := ""
		if e.IsTrailingLambda && len(arguments) > 0 {
			arguments, trailing = arguments[:len(arguments)-1], " { ... }"
			if len(arguments) == 0 {
				return operandText(e.Callee) + trailing
			}
		}
		return operandText(e.Callee) + "(" + expressionTexts(arguments) + ")" + trailing
	}
	return "..."
}

func expressionTexts(list []Expression) string {
	texts := make([]string, len(list))
	for i, expr := range list {
		texts[i] = expressionText(expr)
	}
	return strings.Join(texts, ", ")
}

// operandText is the text of an expression that stands beside an operator.
func operandText(expr Expression) string {
	text := expressionText(expr)
	if binary, ok := expr.(*BinaryExpression); ok && !slices.Contains([]string{"|>", "..", "..."}, binary.Operator) {
		return "(" + text + ")"
	}
	return text
}
