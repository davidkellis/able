package typechecker

import (
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// operatorImplInterfaces names the operator interface each overloadable
// binary operator dispatches through (spec 14.1).
var operatorImplInterfaces = map[string]string{
	"+": "Add", "-": "Sub", "*": "Mul", "/": "Div", "%": "Rem",
	".&": "BitAnd", ".|": "BitOr", ".^": "BitXor",
}

// adoptOperatorImplOperand types an unsuffixed literal right operand whose
// left operand has a non-primitive type (spec 6.1.1): with exactly one impl
// of the operator interface for that type, the literal adopts the impl's
// operand type; implementations for a type that no number has, such as a
// struct, do not count; with several, it keeps its default type (i32 or f64) when one
// of them takes that, and otherwise the choice is ambiguous.
func (c *Checker) adoptOperatorImplOperand(expr *ast.BinaryExpression, leftType, rightType Type) (Type, []Diagnostic) {
	ifaceName, ok := operatorImplInterfaces[expr.Operator]
	if !ok || !untypedNumericExpression(expr.Right) || untypedNumericExpression(expr.Left) {
		return rightType, nil
	}
	if leftType == nil || isUnknownType(leftType) || isNumericType(leftType) || isStringType(leftType) {
		return rightType, nil
	}
	if _, generic := normalizeSpecialType(leftType).(TypeParameterType); generic {
		return rightType, nil
	}
	operands := c.operatorImplOperandTypes(leftType, ifaceName)
	if len(operands) > 1 {
		operands = operandsForNumbers(operands)
	}
	switch {
	case len(operands) == 1:
		target, ok := primitiveNumericTarget(operands[0])
		if !ok {
			return rightType, nil
		}
		if node, msg := untypedLiteralFit(expr.Right, target); msg != "" {
			return rightType, []Diagnostic{{Message: "typechecker: " + msg, Node: node}}
		}
		return c.adoptUntypedNumeric(expr.Right, target), nil
	case len(operands) > 1:
		names := make([]string, 0, len(operands))
		for _, operand := range operands {
			if !distinctParameters([]Type{operand}, []Type{rightType}) {
				return rightType, nil
			}
			names = append(names, typeName(operand))
		}
		sort.Strings(names)
		return UnknownType{}, []Diagnostic{{
			Message: fmt.Sprintf("typechecker: ambiguous literal operand of '%s': %s implements %s for %s; add a type suffix to the literal", expr.Operator, typeName(leftType), ifaceName, strings.Join(names, ", ")),
			Node:    expr.Right,
		}}
	}
	return rightType, nil
}

// operatorImplOperandTypes lists the distinct operand (first interface
// argument) types of the visible impls of ifaceName for subject.
func (c *Checker) operatorImplOperandTypes(subject Type, ifaceName string) []Type {
	matches, _ := c.collectImplementationMatches(subject, InterfaceType{InterfaceName: ifaceName}, []Type{UnknownType{}, UnknownType{}})
	var operands []Type
	seen := map[string]bool{}
	for _, match := range matches {
		if len(match.actualArgs) == 0 || match.actualArgs[0] == nil || isUnknownType(match.actualArgs[0]) {
			continue
		}
		key := typeName(match.actualArgs[0])
		if seen[key] {
			continue
		}
		seen[key] = true
		operands = append(operands, match.actualArgs[0])
	}
	return operands
}

// operandsForNumbers leaves out the operand types that no number has.
func operandsForNumbers(operands []Type) []Type {
	var fitting []Type
	for _, operand := range operands {
		switch kind := normalizeSpecialType(operand).(type) {
		case StructType, StructInstanceType, ArrayType:
			continue
		case PrimitiveType:
			if kind.Kind == PrimitiveString || kind.Kind == PrimitiveBool || kind.Kind == PrimitiveChar {
				continue
			}
		}
		fitting = append(fitting, operand)
	}
	return fitting
}
