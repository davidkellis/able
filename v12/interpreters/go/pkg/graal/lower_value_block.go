package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitValueBlock(block *ast.BlockExpression) (valType, error) {
	return g.emitValueBlockTail(block, g.emitStatementValue)
}

func (g *gen) emitValueBlockTail(block *ast.BlockExpression, tail func(ast.Statement) (valType, error)) (valType, error) {
	defer g.enterSequenceFacts()()
	if plan := g.openIndexCompound(block); plan != nil {
		return g.emitOpenIndexCompound(plan)
	}
	block = g.plannedIndexBlock(block)
	if block == nil || len(block.Body) == 0 {
		g.emitUnit()
		return unitType(), nil
	}
	last := len(block.Body) - 1
	if last == 0 {
		g.initializeLocalFunctions(block.Body)
	}
	terminated, err := g.emitStmtList(block.Body[:last])
	if err != nil {
		return valType{}, err
	}
	if terminated {
		return valType{kind: kindNever}, nil
	}
	for _, stmt := range block.Body[:last] {
		g.noteFallthrough(stmt)
	}
	return tail(block.Body[last])
}
