package graal

import (
	"errors"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

func waitingForReturn(err error) bool {
	var pending *pendingFunctionReturn
	return errors.As(err, &pending)
}

func (g *gen) functionReturnSeed(fn *fnSig) (valType, bool, error) {
	defer enterFunctionTypes(fn)()
	probe := g.inferenceContext(fn)
	probe.returnInference.typedSeed, probe.returnInference.partners = false, nil
	if err := probe.prescan(fn.fn); err != nil && !waitingForReturn(err) {
		return valType{}, false, err
	}
	var types []valType
	var failure error
	probe.walkFlowSyntax(fn.fn.Body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.LambdaExpression, *ast.FunctionDefinition, *ast.SpawnExpression, *ast.IteratorLiteral:
			return false
		}
		ret, ok := node.(*ast.ReturnStatement)
		if !ok || failure != nil {
			return failure == nil
		}
		if ret.Argument == nil {
			types = append(types, unitType())
		} else {
			values, err := probe.returnSeedExpression(ret.Argument)
			types = append(types, values...)
			failure = err
		}
		return false
	})
	if failure != nil {
		return valType{}, false, failure
	}
	tail, err := probe.returnSeedBlock(fn.fn.Body)
	if err != nil {
		return valType{}, false, err
	}
	types = append(types, tail...)
	if len(types) == 0 {
		return valType{}, false, nil
	}
	if partner, found := probe.returnInference.literalSeed(); found {
		return partner, true, nil
	}
	typ, err := probe.unifyTypes(types, fn.fn.Body)
	if typ.kind == kindUnit {
		typ = valType{kind: kindVoid}
	}
	return typ, err == nil && typ.kind != kindNever, err
}

func (g *gen) returnSeedBlock(block *ast.BlockExpression) ([]valType, error) {
	if block == nil || len(block.Body) == 0 {
		return []valType{unitType()}, nil
	}
	for _, stmt := range block.Body {
		if g.statementTerminates(stmt) {
			return nil, nil // Explicit returns are collected independently.
		}
	}
	if err := g.declareLocalFunctions(block.Body); err != nil {
		return nil, err
	}
	for _, stmt := range block.Body[:len(block.Body)-1] {
		if err := g.scanStmt(stmt); err != nil {
			if waitingForReturn(err) {
				return nil, nil // This tail depends on an unresolved prefix binding.
			}
			return nil, err
		}
	}
	last := block.Body[len(block.Body)-1]
	if expr, ok := last.(ast.Expression); ok {
		return g.returnSeedExpression(expr)
	}
	return []valType{unitType()}, nil
}

func (g *gen) returnSeedExpression(expr ast.Expression) ([]valType, error) {
	typ, err := g.inferHandleType(expr)
	if err == nil {
		if typ.kind == kindNever {
			return nil, nil
		}
		if !typechecker.UntypedNumericExpression(expr) {
			g.returnInference.typedSeed = true
		}
		return []valType{typ}, nil
	}
	if !waitingForReturn(err) {
		return nil, err
	}
	switch node := expr.(type) {
	case *ast.BinaryExpression:
		g.recordRecursivePartners(node)
	case *ast.BlockExpression:
		return g.returnSeedBlock(node)
	case *ast.IfExpression:
		blocks := []*ast.BlockExpression{node.IfBody}
		for _, clause := range node.ElseIfClauses {
			blocks = append(blocks, clause.Body)
		}
		if node.ElseBody != nil {
			blocks = append(blocks, node.ElseBody)
		}
		var types []valType
		for _, block := range blocks {
			values, err := g.returnSeedBlock(block)
			if err != nil {
				return nil, err
			}
			types = append(types, values...)
		}
		if node.ElseBody == nil {
			types = append(types, nilType())
		}
		return types, nil
	case *ast.MatchExpression:
		return g.matchReturnSeed(node)
	}
	return nil, nil
}

// recordRecursivePartners notes the typed operands of an arithmetic result
// that waits on a recursive call: `base` in `base * power(base, n - 1)`.
func (g *gen) recordRecursivePartners(expr *ast.BinaryExpression) {
	switch expr.Operator {
	case "+", "-", "*", "/", "//", "%":
	default:
		return
	}
	for _, operand := range []ast.Expression{expr.Left, expr.Right} {
		if typechecker.UntypedNumericExpression(operand) {
			continue
		}
		typ, err := g.inferHandleType(operand)
		if err == nil {
			g.returnInference.partners = append(g.returnInference.partners, typ)
		} else if inner, ok := operand.(*ast.BinaryExpression); ok && waitingForReturn(err) {
			g.recordRecursivePartners(inner)
		}
	}
}

// literalSeed is the type untyped literal base cases adopt from the operand
// their recursive results are combined with (§6.1.1), when there is just one.
func (s *returnInference) literalSeed() (valType, bool) {
	if s.typedSeed || len(s.partners) == 0 {
		return valType{}, false
	}
	partner := s.partners[0]
	for _, typ := range s.partners {
		if !typ.numeric() || !typ.same(partner) {
			return valType{}, false
		}
	}
	return partner, true
}

// matchReturnSeed collects the arms a match produces without waiting on a
// recursive call (`case nil => n.value` beside `case m => n.value + m.total()`).
// Scanning binds the patterns even when an arm waits.
func (g *gen) matchReturnSeed(node *ast.MatchExpression) ([]valType, error) {
	if err := g.scanMatch(node); err != nil && !waitingForReturn(err) {
		return nil, err
	}
	saved := g.overlay
	defer func() { g.overlay = saved }()
	var types []valType
	for _, clause := range node.Clauses {
		if clause == nil || clause.Body == nil {
			continue
		}
		if _, raised := raiseBlock(clause.Body); raised {
			continue
		}
		g.overlay = saved
		overlay, err := g.overlayOf(clause.Pattern)
		if err != nil {
			if waitingForReturn(err) {
				continue
			}
			return nil, err
		}
		g.overlay = overlay
		leave := g.enterMatchArm(node, clause)
		values, err := g.returnSeedExpression(clause.Body)
		leave()
		if err != nil {
			return nil, err
		}
		types = append(types, values...)
	}
	return types, nil
}
