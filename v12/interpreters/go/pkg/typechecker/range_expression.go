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

	if isCharType(startType) || isCharType(endType) {
		return append(diags, c.checkCharRange(expr, startType, endType)...), c.charRange(expr)
	}

	isStartInteger := isIntegerType(startType)
	isEndInteger := isIntegerType(endType)

	if startType != nil && !isUnknownType(startType) && !isStartInteger {
		diags = append(diags, Diagnostic{
			Message: "typechecker: range start must be an integer or a char, got " + typeName(startType),
			Node:    expr.Start,
		})
	}
	if endType != nil && !isUnknownType(endType) && !isEndInteger {
		diags = append(diags, Diagnostic{
			Message: "typechecker: range end must be an integer or a char, got " + typeName(endType),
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

func isCharType(t Type) bool {
	primitive, ok := normalizeSpecialType(t).(PrimitiveType)
	return ok && primitive.Kind == PrimitiveChar
}

// checkCharRange checks the bounds of a range with a `char` bound: nothing
// converts between characters and numbers, so the other is one too.
func (c *Checker) checkCharRange(expr *ast.RangeExpression, start, end Type) []Diagnostic {
	for _, bound := range []struct {
		node ast.Expression
		typ  Type
	}{{expr.Start, start}, {expr.End, end}} {
		if bound.typ != nil && !isUnknownType(bound.typ) && !isCharType(bound.typ) {
			return []Diagnostic{{Message: fmt.Sprintf("typechecker: both ends of a range of characters must be char, got %s", typeName(bound.typ)), Node: bound.node}}
		}
	}
	return nil
}

func (c *Checker) charRange(expr *ast.RangeExpression) Type {
	char := PrimitiveType{Kind: PrimitiveChar}
	typ := RangeType{Element: char, Bounds: []Type{char, char}}
	c.recordRangeProtocolImplementation(expr, char, char, char)
	c.infer.set(expr, typ)
	return typ
}

// checkRangeCall checks `a.up_to(b)` and `a.down_to(b)` with an
// integer or a char `a` as the range they denote; handled is false for every other call.
func (c *Checker) checkRangeCall(env *Environment, call *ast.FunctionCall) (diags []Diagnostic, typ Type, handled bool) {
	member := ast.RangeCallMember(call)
	if member == nil || member.Safe {
		return nil, nil, false
	}
	c.keepReceiverCheck(env, member.Object)
	if receiver := c.receiverChecks[member.Object].typ; isUnknownType(receiver) || !isIntegerType(receiver) && !isCharType(receiver) {
		return nil, nil, false
	}
	delete(c.receiverChecks, member.Object)
	expr := ast.RangeCall(call)
	if expr == nil {
		name := member.Member.(*ast.Identifier).Name
		c.infer.set(call, UnknownType{})
		return []Diagnostic{{Message: "typechecker: " + name + " takes one argument, the last bound of the range", Node: call}}, UnknownType{}, true
	}
	diags, typ = c.checkRangeExpression(env, expr)
	c.infer.set(call.Callee, UnknownType{})
	c.infer.set(call, typ)
	return diags, typ, true
}

// kernelRangeField types a field of the kernel struct a range is a value of
// (rangeStructName); both have the same fields.
func kernelRangeField(t RangeType, name string) (Type, bool) {
	switch name {
	case "start", "end":
		return typeWithoutLiteralMetadata(t.Element), true
	case "inclusive":
		return PrimitiveType{Kind: PrimitiveBool}, true
	case "step":
		return IntegerType{Suffix: "i64"}, true
	}
	return nil, false
}

// rangeStructName is the kernel struct a range value is: Range holds i32
// bounds, IntegerRange those of every other integer type and of char. A type parameter
// stands for all of them: IntegerRange has the general signatures.
func rangeStructName(typ RangeType) string {
	if _, ok := normalizeSpecialType(typ.Element).(TypeParameterType); ok {
		return "IntegerRange"
	}
	if isCharType(typ.Element) {
		return "IntegerRange"
	}
	if suffix, ok := integerSuffixForType(normalizeSpecialType(typ.Element)); ok && suffix != "i32" {
		return "IntegerRange"
	}
	return "Range"
}

// integerRangeElement is the element type of the kernel's `IntegerRange T`
// struct, which only the kernel names: it is a `Range T` value.
func integerRangeElement(t Type) (Type, bool) {
	var def StructType
	var args []Type
	switch value := t.(type) {
	case AppliedType:
		def, _ = value.Base.(StructType)
		args = value.Arguments
	case StructInstanceType:
		def = StructType{StructName: value.StructName, Package: value.Package, Fields: value.Fields}
		args = value.TypeArgs
	}
	if def.StructName != "IntegerRange" || len(args) != 1 ||
		def.Fields["inclusive"] == nil || def.Fields["step"] == nil {
		return nil, false
	}
	return args[0], true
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
