package typechecker

import (
	"maps"
	"slices"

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

// waitingArgument reports an argument that waits for what fixes the type of
// its numbers: an unsuffixed float, or a collection literal of unsuffixed
// numbers. An unsuffixed integer is marked in its type (isPendingIntegerLiteral).
func (c *Checker) waitingArgument(call *ast.FunctionCall, index int) bool {
	return untypedFloatArgument(call, index) || c.openCollectionArgument(call, index) != nil
}

// openCollectionArgument is the collection literal that the argument is, or
// that declares the local it names and whose type is still open.
func (c *Checker) openCollectionArgument(call *ast.FunctionCall, index int) ast.Expression {
	if call == nil || index >= len(call.Arguments) {
		return nil
	}
	arg := call.Arguments[index]
	if ident, ok := arg.(*ast.Identifier); ok {
		return c.openLiteralLocals[ident]
	}
	if openCollection(arg) || c.openCallArgument(arg) {
		return arg
	}
	return nil
}

// waitingArgumentType is the type that the bindings in subst give a waiting
// argument for param (spec 6.1.1 rule 4). adopted is false for its own type.
func (c *Checker) waitingArgumentType(call *ast.FunctionCall, index int, param, literal Type, subst map[string]Type) (typ Type, adopted bool) {
	if collection := c.openCollectionArgument(call, index); collection != nil {
		if c.openCallScopes[collection] != nil && c.parameterOpen(param, subst) {
			return literal, false
		}
		fixed := maps.Clone(subst)
		maps.DeleteFunc(fixed, func(_ string, typ Type) bool { return isPendingIntegerLiteral(typ) })
		if want := substituteType(param, fixed); c.literalCanAdopt(collection, want, true) {
			return want, true
		}
		return literal, false
	}
	want := substituteType(param, subst)
	if typ, ok := c.numericLiteralContext(want).(FloatType); ok {
		if c.parameterOpen(param, subst) {
			return typ, true
		}
		return want, true // 1.5 beside a `?f32` is one, as a whole number is (literalJoinsUnion)
	}
	return literal, false
}

// waitingArguments orders the waiting arguments: a float in one decides for the
// whole numbers in another, and a typed value inside a call for both.
func (c *Checker) waitingArguments(call *ast.FunctionCall, count int) []int {
	var typed, floats, others []int
	for i := range count {
		if !c.waitingArgument(call, i) {
			continue
		}
		if collection := c.openCollectionArgument(call, i); collection != nil && !MentionsFloatLiteral(collection) {
			if PartlyTypedCall(collection) {
				typed = append(typed, i)
			} else {
				others = append(others, i)
			}
		} else {
			floats = append(floats, i)
		}
	}
	return slices.Concat(typed, floats, others)
}

// inferFromExpectedReturn binds the parameters that the typed arguments left
// open: from the expected type, then from the waiting literals. A literal that
// the expected type gives no type binds its parameter first.
func (c *Checker) inferFromExpectedReturn(fn FunctionType, call *ast.FunctionCall, argTypes []Type, subst map[string]Type, expected Type) []Diagnostic {
	bound := maps.Clone(subst)
	c.bindExpectedReturn(fn, call, bound, expected)
	adopted := true
	waiting := c.waitingArguments(call, len(argTypes))
	for _, i := range waiting {
		_, ok := c.waitingArgumentType(call, i, fn.Params[i], argTypes[i], bound)
		adopted = adopted && ok
	}
	if adopted {
		maps.Copy(subst, bound)
	}
	var diags []Diagnostic
	for _, i := range waiting {
		actual, _ := c.waitingArgumentType(call, i, fn.Params[i], argTypes[i], subst)
		diags = append(diags, c.inferTypeArguments(fn.Params[i], actual, subst, call.Arguments[i], i)...)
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
		expected = c.liftedExpectation(fn, matchingMember(fn.Return, expected), subst)
		if !c.inferThroughExpectedInterface(fn.Return, expected, subst) {
			_ = c.inferTypeArguments(fn.Return, expected, subst, call, -1)
		}
		return
	}
}
