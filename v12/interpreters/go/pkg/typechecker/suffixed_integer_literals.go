package typechecker

import (
	"math/big"

	"able/interpreter-go/pkg/ast"
)

// suffixedLiteralFitDiagnostics reports a suffixed integer literal outside
// its suffix type (spec §6.1.1). A literal under unary '-' is checked by its
// negated value, so `-128_i8` fits.
func (c *Checker) suffixedLiteralFitDiagnostics(literal *ast.IntegerLiteral) []Diagnostic {
	if literal == nil || literal.IntegerType == nil || literal.Value == nil || c.negatedLiterals[literal] {
		return nil
	}
	return suffixedLiteralFit(literal, literal, literal.Value)
}

func (c *Checker) negatedSuffixedLiteralDiagnostics(expr *ast.UnaryExpression) []Diagnostic {
	if expr == nil || expr.Operator != ast.UnaryOperatorNegate {
		return nil
	}
	literal, ok := expr.Operand.(*ast.IntegerLiteral)
	if !ok || literal == nil || literal.IntegerType == nil || literal.Value == nil {
		return nil
	}
	if !isSignedInteger(string(*literal.IntegerType)) {
		// Unsigned negation is reported on its own.
		return nil
	}
	return suffixedLiteralFit(expr, literal, new(big.Int).Neg(literal.Value))
}

func suffixedLiteralFit(node ast.Node, literal *ast.IntegerLiteral, value *big.Int) []Diagnostic {
	if _, msg := integerLiteralFit(node, value, IntegerType{Suffix: string(*literal.IntegerType)}); msg != "" {
		return []Diagnostic{{Message: "typechecker: " + msg, Node: node}}
	}
	return nil
}

// markNegatedLiteral notes a suffixed literal operand of unary '-', which is
// checked with its sign.
func (c *Checker) markNegatedLiteral(expr *ast.UnaryExpression) {
	if expr == nil || expr.Operator != ast.UnaryOperatorNegate {
		return
	}
	literal, ok := expr.Operand.(*ast.IntegerLiteral)
	if !ok || literal == nil || literal.IntegerType == nil || !isSignedInteger(string(*literal.IntegerType)) {
		return
	}
	if c.negatedLiterals == nil {
		c.negatedLiterals = make(map[*ast.IntegerLiteral]bool)
	}
	c.negatedLiterals[literal] = true
}
