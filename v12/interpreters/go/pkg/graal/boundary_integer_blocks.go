package graal

import (
	"math/big"

	"able/interpreter-go/pkg/ast"
)

// A block's terminal literal can adopt a parameter context after its prefix
// effects. This is provenance for a boundary, never a constant-folding rule.
func boundaryIntegerLiteral(expr ast.Expression) *big.Int {
	if block, ok := expr.(*ast.BlockExpression); ok {
		if len(block.Body) == 0 {
			return nil
		}
		last, _ := block.Body[len(block.Body)-1].(ast.Expression)
		return boundaryIntegerLiteral(last)
	}
	if expr != nil && untypedInteger(expr) {
		return integerLiteralValue(expr)
	}
	return nil
}

func (g *gen) emitBoundaryIntegerBlock(block *ast.BlockExpression) error {
	typ, err := g.emitValueBlockTail(block, func(last ast.Statement) (valType, error) {
		expr, ok := last.(ast.Expression)
		if !ok {
			return valType{}, g.fail(last, "boundary integer block has no terminal expression")
		}
		return fieldValueType(), g.emitBoundaryValue(expr)
	})
	if err == nil && typ.kind == kindNever {
		return transferredOperand
	}
	return err
}
