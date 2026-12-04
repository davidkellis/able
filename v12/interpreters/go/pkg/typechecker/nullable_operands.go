package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Able has no flow narrowing, so an operator never sees through `?T`: the
// operand must be unwrapped first. Equality (`x == nil`, `opt == 5`) is a
// member comparison (spec 14.1.5) and stays legal, as do the truthiness
// operators `&&`, `||`, and `!`.
var nullableOperandAllowedOperators = map[string]bool{
	"==": true, "!=": true, "&&": true, "||": true, "|>": true, "|>>": true,
}

// isNullableOperandType reports whether t admits nil alongside other values:
// `?T`, or a union with a nil member.
func isNullableOperandType(t Type) bool {
	switch v := expandAliasForUnion(normalizeSpecialType(t)).(type) {
	case NullableType:
		return true
	case UnionLiteralType:
		for _, member := range v.Members {
			if isNilType(member) {
				return true
			}
		}
	}
	return false
}

func nullableOperandDiagnostic(operator string, operand Type, node ast.Node) Diagnostic {
	return Diagnostic{
		Message: fmt.Sprintf("typechecker: '%s' requires a non-nullable operand (got %s); unwrap it with `!`, `!!`, `as`, `match`, `or`, or an `if v: T = x` condition binding (spec 4.6.2)", operator, typeName(operand)),
		Node:    node,
	}
}

// nullableBinaryOperandDiagnostics rejects a nullable operand on either side
// of an operator other than equality and the truthiness operators.
func nullableBinaryOperandDiagnostics(expr *ast.BinaryExpression, leftType, rightType Type) []Diagnostic {
	if expr == nil || nullableOperandAllowedOperators[expr.Operator] {
		return nil
	}
	var diags []Diagnostic
	for _, operand := range []Type{leftType, rightType} {
		if isNullableOperandType(operand) {
			diags = append(diags, nullableOperandDiagnostic(expr.Operator, operand, binaryDiagnosticNode(expr)))
		}
	}
	return diags
}
