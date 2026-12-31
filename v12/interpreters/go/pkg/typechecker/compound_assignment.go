package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func compoundBinaryOperator(op ast.AssignmentOperator) (string, bool) {
	switch op {
	case ast.AssignmentAdd:
		return "+", true
	case ast.AssignmentSub:
		return "-", true
	case ast.AssignmentMul:
		return "*", true
	case ast.AssignmentDiv:
		return "/", true
	case ast.AssignmentMod:
		return "%", true
	case ast.AssignmentBitAnd:
		return ".&", true
	case ast.AssignmentBitOr:
		return ".|", true
	case ast.AssignmentBitXor:
		return ".^", true
	case ast.AssignmentShiftL:
		return ".<<", true
	case ast.AssignmentShiftR:
		return ".>>", true
	}
	return "", false
}

// checkCompoundAssignment types `target OP= value` as `target = target OP
// value` (spec 6.3.2): the operator is typed with the target's type on the
// left, so a literal value adopts it, and the result must be assignable back
// to the target.
//
// A target without a declared type (an inferred local) takes the result type,
// as plain `=` lets it (local versions); the result is then returned.
func (c *Checker) checkCompoundAssignment(s *ast.AssignmentExpression, targetType, valueType Type, declared bool) ([]Diagnostic, Type) {
	op, ok := compoundBinaryOperator(s.Operator)
	if !ok || targetType == nil || isUnknownType(targetType) || valueType == nil {
		return nil, targetType
	}
	left, ok := s.Left.(ast.Expression)
	if !ok {
		left = ast.NewIdentifier("_")
	}
	operation := ast.NewBinaryExpression(op, left, s.Right)
	ast.SetSpan(operation, s.Span())
	diags, result := c.checkBinaryOperator(operation, targetType, valueType)
	if len(diags) > 0 || result == nil || isUnknownType(result) {
		return diags, targetType
	}
	// A binding keeps its type (spec 5.1.3): the result must fit the target
	// (6.3.2). `declared` is false only for a binding still pending from an
	// unsuffixed literal (6.1.1), which takes the result's type.
	if !declared {
		return diags, result
	}
	if !c.typeAssignableInExpectedContext(result, targetType) {
		hint := ""
		if ident, ok := s.Left.(*ast.Identifier); ok {
			hint = widerAnnotationHint(ident.Name, result, targetType)
		}
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: '%s' produces %s, which cannot be assigned back to %s%s", s.Operator, typeName(result), typeName(targetType), hint),
			Node:    s,
		})
	}
	return diags, targetType
}
