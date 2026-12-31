package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// operatorInterfaces names the interface behind each overloadable arithmetic
// or bitwise operator (spec 14.1.4). `//`, `/%` and `^` have none.
var operatorInterfaces = map[string][2]string{
	"+": {"Add", "add"}, "-": {"Sub", "sub"}, "*": {"Mul", "mul"}, "/": {"Div", "div"}, "%": {"Rem", "rem"},
	".&": {"BitAnd", "bit_and"}, ".|": {"BitOr", "bit_or"}, ".^": {"BitXor", "bit_xor"},
	".<<": {"Shl", "shl"}, ".>>": {"Shr", "shr"},
}

// typeParameterOperator types an operator with a type parameter as an operand:
// only the parameter's constraints can supply its implementation (spec 4.1.5).
func (c *Checker) typeParameterOperator(expr *ast.BinaryExpression, left, right Type) (Type, bool, []Diagnostic) {
	if isUnknownType(left) || isUnknownType(right) || !c.scopedTypeParameter(left) && !c.scopedTypeParameter(right) {
		return nil, false, nil
	}
	result, supported := Type(UnknownType{}), false
	switch expr.Operator {
	case "<", "<=", ">", ">=":
		result = PrimitiveType{Kind: PrimitiveBool}
		if param, ok := normalizeSpecialType(left).(TypeParameterType); ok {
			supported = c.parameterImplements(param, InterfaceType{InterfaceName: "PartialOrd"}, []Type{right}) ||
				sameType(left, right) && c.parameterImplements(param, InterfaceType{InterfaceName: "Ord"}, nil)
			if !supported {
				_, _, supported = c.convertedOperand(param, right, "PartialOrd", "partial_cmp")
			}
		} else if !isPrimitiveOperand(left) {
			supported = c.supportsComparisonInterface(left, right)
		}
	case "//", "/%", "^":
	default:
		iface, ok := operatorInterfaces[expr.Operator]
		if !ok {
			return nil, false, nil
		}
		if param, ok := normalizeSpecialType(left).(TypeParameterType); ok {
			if c.parameterImplements(param, InterfaceType{InterfaceName: iface[0]}, []Type{right, UnknownType{}}) {
				result, supported = c.parameterOperatorResult(param, right, iface[1])
			} else if method, _, ok := c.convertedOperand(param, right, iface[0], iface[1]); ok {
				result, supported = method.Return, true
			}
		} else if !isPrimitiveOperand(left) { // `1 + t`: primitives combine only with primitives
			result, supported = c.resolveBinaryOperatorInterface(left, right, iface[0], iface[1])
		}
	}
	if supported {
		return result, true, nil
	}
	return UnknownType{}, true, []Diagnostic{{
		Message: fmt.Sprintf("typechecker: '%s' %s", expr.Operator, noImplementationMessage(left, right)+c.tiedOperandNote(expr.Operator, left, right)),
		Node:    binaryDiagnosticNode(expr),
	}}
}

func (c *Checker) parameterOperatorResult(param TypeParameterType, right Type, method string) (Type, bool) {
	for _, bound := range c.typeParamConstraints(param.ParameterName) {
		if fn, ok := c.methodFromConstraint(param.ParameterName, bound, method); ok && len(fn.Params) == 1 && c.operandAccepted(right, fn.Params[0]) {
			return fn.Return, true
		}
	}
	if fn, ok, _ := c.lookupParameterBlanketMethod(param, method); ok && fn.Return != nil {
		return fn.Return, true
	}
	return UnknownType{}, false
}

// operandAccepted: a type parameter stands for any type, so it is accepted
// only as itself.
func (c *Checker) operandAccepted(operand, expected Type) bool {
	if c.scopedTypeParameter(operand) || c.scopedTypeParameter(expected) {
		return sameType(operand, expected)
	}
	return typeAssignable(operand, expected)
}

func isPrimitiveOperand(t Type) bool {
	switch normalizeSpecialType(t).(type) {
	case PrimitiveType, IntegerType, FloatType:
		return true
	}
	return false
}

// scopedTypeParameter reports a type parameter of the enclosing declaration.
// Any other is an inference gap.
func (c *Checker) scopedTypeParameter(t Type) bool {
	param, ok := normalizeSpecialType(t).(TypeParameterType)
	return ok && c.typeParamInScope(param.ParameterName)
}
