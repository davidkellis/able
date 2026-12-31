package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// An operator never sees through `?T`: the operand must be unwrapped first, or
// be a variable that a condition checked. Equality (`x == nil`, `opt == 5`) is a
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

func (c *Checker) nullableOperandDiagnostic(operator string, operand ast.Expression, typ Type, node ast.Node) Diagnostic {
	advice := nilCheckAdvice(operand)
	if id, ok := operand.(*ast.Identifier); ok && id.NilCheck == ast.NilUnchecked && c.namesPackageVariable(id) {
		advice = fmt.Sprintf("`if value := %s { ... }`", id.Name)
	}
	return Diagnostic{
		Message: fmt.Sprintf("typechecker: '%s' requires a non-nullable operand (got %s): check it with %s, or take the value with `or { ... }`, `!`, `!!` or `match` (spec 4.6.2)", operator, typeName(typ), advice),
		Node:    node,
	}
}

// nullableBinaryOperandDiagnostics rejects a nullable operand on either side
// of an operator other than equality and the truthiness operators.
func (c *Checker) nullableBinaryOperandDiagnostics(expr *ast.BinaryExpression, leftType, rightType Type) []Diagnostic {
	if expr == nil || nullableOperandAllowedOperators[expr.Operator] {
		return nil
	}
	var diags []Diagnostic
	for i, operand := range []ast.Expression{expr.Left, expr.Right} {
		if typ := []Type{leftType, rightType}[i]; isNullableOperandType(typ) {
			diags = append(diags, c.nullableOperandDiagnostic(expr.Operator, operand, typ, binaryDiagnosticNode(expr)))
		}
	}
	return diags
}
