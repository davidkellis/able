package graal

import "able/interpreter-go/pkg/ast"

// These operations cannot produce a value if an eager operand transfers control.
// Logical/pipe/placeholder operations retain their own conditional/deferred plans.
func (g *gen) abruptOperationOperands(expr ast.Expression) []ast.Expression {
	var operands []ast.Expression
	switch n := expr.(type) {
	case *ast.BinaryExpression:
		if arithmetic(n.Operator) || isComparison(n.Operator) {
			operands = []ast.Expression{n.Left, n.Right}
		}
	case *ast.UnaryExpression:
		operands = []ast.Expression{n.Operand}
	case *ast.TypeCastExpression:
		operands = []ast.Expression{n.Expression}
	}
	if len(operands) == 0 || g.ownsPlaceholder(expr) {
		return nil
	}
	for _, operand := range operands {
		if g.statementTerminates(operand) {
			return operands
		}
	}
	return nil
}

func (g *gen) scanAbruptOperation(expr ast.Expression) error {
	previous := g.checkingUnreachableOperands
	g.checkingUnreachableOperands = true
	defer func() { g.checkingUnreachableOperands = previous }()
	for _, operand := range g.abruptOperationOperands(expr) {
		if err := g.scanExpr(operand); err != nil {
			return err
		}
	}
	_, err := g.abruptOperationType(expr)
	return err
}

func (g *gen) abruptOperationType(expr ast.Expression) (bool, error) {
	operands := g.abruptOperationOperands(expr)
	if len(operands) == 0 {
		return false, nil
	}
	previous := g.checkingUnreachableOperands
	g.checkingUnreachableOperands = true
	defer func() { g.checkingUnreachableOperands = previous }()
	if cast, ok := expr.(*ast.TypeCastExpression); ok {
		if _, err := g.castType(cast); err != nil {
			return true, err
		}
	}
	// Unreachable siblings still need valid names, types and return contracts.
	for _, operand := range operands {
		if _, err := g.inferType(operand); err != nil {
			return true, err
		}
	}
	return true, g.checkAbruptOperatorContract(expr)
}

func (g *gen) checkAbruptIntegerLiteral(expr ast.Expression) error {
	if g.inDynamicRealm() {
		return nil
	}
	literalExpr := expr
	if unary, ok := expr.(*ast.UnaryExpression); ok && unary.Operator == ast.UnaryOperatorNegate {
		literalExpr = unary.Operand
	}
	literal, ok := literalExpr.(*ast.IntegerLiteral)
	if !ok || literal.IntegerType == nil {
		return nil
	}
	typ, err := g.integerLiteralType(literal)
	if err != nil {
		return err
	}
	value := integerLiteralValue(expr)
	if value == nil || !integerFits(value, typ) {
		return g.fail(expr, "integer literal does not fit in %s", typ.integerName())
	}
	return nil
}

func (g *gen) emitAbruptOperation(expr ast.Expression) (valType, bool, error) {
	operands := g.abruptOperationOperands(expr)
	if len(operands) == 0 {
		return valType{}, false, nil
	}
	if _, err := g.abruptOperationType(expr); err != nil {
		return valType{}, true, err
	}
	for _, operand := range operands {
		if _, err := g.emitExpr(operand); err != nil {
			return valType{}, true, err
		}
	}
	return valType{}, true, g.fail(expr, "terminating operation produced an operand value")
}
