package typechecker

import (
	"maps"

	"able/interpreter-go/pkg/ast"
)

// untypedFloatArgument reports an unsuffixed float literal as the call's
// argument at index.
func untypedFloatArgument(call *ast.FunctionCall, index int) bool {
	if call == nil || index >= len(call.Arguments) {
		return false
	}
	arg := ast.Node(call.Arguments[index])
	if unary, ok := arg.(*ast.UnaryExpression); ok && unary.Operator == ast.UnaryOperatorNegate {
		arg = unary.Operand
	}
	literal, ok := arg.(*ast.FloatLiteral)
	return ok && literal.FloatType == nil
}

// floatArgumentType is the type of an unsuffixed float literal given for
// param: the float type the bindings in subst give it, else its own (spec
// 6.1.1 rule 4, 6.1.2).
func (c *Checker) floatArgumentType(param, literal Type, subst map[string]Type) Type {
	if typ, ok := c.numericLiteralContext(substituteType(param, subst)).(FloatType); ok {
		return typ
	}
	return literal
}

// inferFromExpectedReturn binds the parameters that the typed arguments left
// open: from the expected type, then from the float literals. A literal that
// the expected type gives no float type binds its parameter first.
func (c *Checker) inferFromExpectedReturn(fn FunctionType, call *ast.FunctionCall, argTypes []Type, subst map[string]Type, expected Type) []Diagnostic {
	bound := maps.Clone(subst)
	c.bindExpectedReturn(fn, call, bound, expected)
	adopted := true
	for i := range argTypes {
		if untypedFloatArgument(call, i) {
			_, ok := c.numericLiteralContext(substituteType(fn.Params[i], bound)).(FloatType)
			adopted = adopted && ok
		}
	}
	if adopted {
		maps.Copy(subst, bound)
	}
	var diags []Diagnostic
	for i, literal := range argTypes {
		if untypedFloatArgument(call, i) {
			actual := c.floatArgumentType(fn.Params[i], literal, subst)
			diags = append(diags, c.inferTypeArguments(fn.Params[i], actual, subst, call.Arguments[i], i)...)
		}
	}
	if !adopted {
		c.bindExpectedReturn(fn, call, subst, expected)
	}
	return diags
}

func (c *Checker) bindExpectedReturn(fn FunctionType, call *ast.FunctionCall, subst map[string]Type, expected Type) {
	if expected == nil || isUnknownType(expected) {
		return
	}
	for _, param := range fn.TypeParams {
		if param.Name == "" {
			continue
		}
		if bound, ok := subst[param.Name]; ok && !isPendingIntegerLiteral(bound) {
			continue
		}
		expected = c.liftedExpectation(fn, expected, subst)
		if !c.inferThroughExpectedInterface(fn.Return, expected, subst) {
			_ = c.inferTypeArguments(fn.Return, expected, subst, call, -1)
		}
		return
	}
}
