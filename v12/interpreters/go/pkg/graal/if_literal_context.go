package graal

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

func untypedIfTail(block *ast.BlockExpression) bool {
	tail, ok := ifTailExpression(block)
	return ok && typechecker.UntypedNumericExpression(tail)
}

func ifTailExpression(block *ast.BlockExpression) (ast.Expression, bool) {
	if block == nil || len(block.Body) == 0 {
		return nil, false
	}
	expression, ok := block.Body[len(block.Body)-1].(ast.Expression)
	return expression, ok
}

// A concrete arm supplies numeric context, integer or float, to unsuffixed
// integer tails (spec 6.1.1 siblings). Explicit suffixes and differently
// typed concrete arms retain ordinary union joining.
func (g *gen) ifValueArmTypes(expr *ast.IfExpression, blocks []*ast.BlockExpression) ([]valType, error) {
	types := make([]valType, len(blocks))
	var anchor valType
	consistent := true
	var siblings siblingTypes
	cutoff := g.firstTerminatingIfCondition(expr)
	for i, block := range blocks {
		if cutoff >= 0 && i >= cutoff {
			types[i] = valType{kind: kindNever}
			continue
		}
		if untypedIfTail(block) || g.openEmptyLiteral(resultExpression(block)) {
			continue
		}
		typ, err := g.blockValueType(block)
		if err != nil {
			return nil, err
		}
		types[i] = typ
		siblings.add(typ)
		if typ.kind == kindNever {
			continue
		}
		if anchor.kind == kindVoid {
			anchor = typ
		} else if !anchor.same(typ) {
			consistent = false
		}
	}
	results := make([]ast.Expression, len(blocks))
	for i, block := range blocks {
		results[i] = resultExpression(block)
	}
	consistent = consistent && !(anchor.floating() && typechecker.HindersFloatSiblings(results))
	for i, block := range blocks {
		if cutoff >= 0 && i >= cutoff {
			continue
		}
		if tail := resultExpression(block); g.openEmptyLiteral(tail) {
			if err := g.adoptSiblingType(tail, siblings); err != nil {
				return nil, err
			}
		} else if !untypedIfTail(block) {
			continue
		}
		previous, hinted := g.hint, g.hinted
		if tail, ok := ifTailExpression(block); ok && !hinted && consistent && anchor.numeric() && literalAdopts(anchor, tail) {
			g.hint, g.hinted = anchor, true
		}
		typ, err := g.blockValueType(block)
		g.hint, g.hinted = previous, hinted
		if err != nil {
			return nil, err
		}
		types[i] = typ
	}
	g.adoptFloatSiblings(results, types)
	return types, nil
}
