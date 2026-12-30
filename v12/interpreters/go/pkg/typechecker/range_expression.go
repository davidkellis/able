package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (c *Checker) checkRangeExpression(env *Environment, expr *ast.RangeExpression) ([]Diagnostic, Type) {
	if expr == nil {
		return nil, UnknownType{}
	}

	var diags []Diagnostic

	startDiags, startType := c.checkExpression(env, expr.Start)
	diags = append(diags, startDiags...)

	endDiags, endType := c.checkExpression(env, expr.End)
	diags = append(diags, endDiags...)

	isStartInteger := isIntegerType(startType)
	isEndInteger := isIntegerType(endType)

	if startType != nil && !isUnknownType(startType) && !isStartInteger {
		diags = append(diags, Diagnostic{
			Message: "typechecker: range start must be numeric",
			Node:    expr.Start,
		})
	}
	if endType != nil && !isUnknownType(endType) && !isEndInteger {
		diags = append(diags, Diagnostic{
			Message: "typechecker: range end must be numeric",
			Node:    expr.End,
		})
	}

	elementType := Type(UnknownType{})
	startLiteral, endLiteral := untypedNumericExpression(expr.Start), untypedNumericExpression(expr.End)
	if isStartInteger && isEndInteger && startLiteral != endLiteral {
		// A literal bound adopts the type of the other one (spec 6.1.1).
		literal, typed := expr.Start, endType
		if endLiteral {
			literal, typed = expr.End, startType
		}
		elementType = typeWithoutLiteralMetadata(normalizeSpecialType(typed))
		if node, problem := untypedLiteralFit(literal, elementType); problem != "" {
			diags = append(diags, Diagnostic{Message: "typechecker: " + problem, Node: node})
		}
	} else if isStartInteger && isEndInteger && c.mixedIntegerRange(expr, startType, endType) {
		// Bounds of two integer types are promoted as the operands of `+`.
		promoted, problem := resolveIntegerBinaryTypeConcrete(typeWithoutLiteralMetadata(normalizeSpecialType(startType)), typeWithoutLiteralMetadata(normalizeSpecialType(endType)))
		if problem != "" {
			diags = append(diags, Diagnostic{Message: "typechecker: range " + problem, Node: expr})
			promoted = startType
		}
		elementType = promoted
	} else if isStartInteger && isEndInteger {
		if typeAssignable(startType, endType) {
			elementType = startType
		} else if typeAssignable(endType, startType) {
			elementType = endType
		} else {
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: range bounds must share a numeric type, got %s and %s", typeName(startType), typeName(endType)),
				Node:    expr,
			})
		}
	} else if isStartInteger {
		elementType = startType
	} else if isEndInteger {
		elementType = endType
	}

	var bounds []Type
	if isStartInteger && startType != nil && !isUnknownType(startType) {
		bounds = append(bounds, startType)
	}
	if isEndInteger && endType != nil && !isUnknownType(endType) {
		bounds = append(bounds, endType)
	}

	rangeType := RangeType{Element: elementType, Bounds: bounds}
	if !isUnknownType(elementType) {
		c.recordRangeProtocolImplementation(
			expr,
			startType,
			endType,
			elementType,
		)
	}
	c.infer.set(expr, rangeType)
	return diags, rangeType
}

// kernelRangeField types a field of the kernel struct a range is a value of
// (rangeStructName); both have the same fields.
func kernelRangeField(t RangeType, name string) (Type, bool) {
	switch name {
	case "start", "end":
		return typeWithoutLiteralMetadata(t.Element), true
	case "inclusive":
		return PrimitiveType{Kind: PrimitiveBool}, true
	}
	return nil, false
}

// rangeStructName is the kernel struct a range value is: Range holds i32
// bounds, IntegerRange those of every other integer type.
func rangeStructName(typ RangeType) string {
	if suffix, ok := integerSuffixForType(normalizeSpecialType(typ.Element)); ok && suffix != "i32" {
		return "IntegerRange"
	}
	return "Range"
}

// mixedIntegerRange reports range bounds of two different integer
// types where neither bound is an unsuffixed literal expression.
func (c *Checker) mixedIntegerRange(expr *ast.RangeExpression, startType, endType Type) bool {
	if untypedNumericExpression(expr.Start) || untypedNumericExpression(expr.End) {
		return false
	}
	start, ok := integerSuffixForType(normalizeSpecialType(startType))
	if !ok {
		return false
	}
	end, ok := integerSuffixForType(normalizeSpecialType(endType))
	return ok && start != end
}
