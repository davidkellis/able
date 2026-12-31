package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Fuse only a private generator consumed exactly once by a for in the same
// lexical block. Counting the entire function rejects aliases, captures and
// any observable iterator identity or subsequent next/close operation.
func generatorFusionCandidates(body *ast.BlockExpression) map[*ast.IteratorLiteral]*ast.ForLoop {
	uses, generates := map[string]int{}, false
	ast.Walk(body, func(node ast.Node) bool {
		if _, ok := node.(*ast.IteratorLiteral); ok {
			generates = true
		}
		if id, ok := node.(*ast.Identifier); ok {
			uses[id.Name]++
		}
		return true
	})
	if !generates {
		return nil
	}
	result := map[*ast.IteratorLiteral]*ast.ForLoop{}
	ast.Walk(body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.LambdaExpression, *ast.FunctionDefinition, *ast.IteratorLiteral, *ast.SpawnExpression:
			return false
		}
		block, ok := node.(*ast.BlockExpression)
		if !ok {
			return true
		}
		decls := map[string]*ast.IteratorLiteral{}
		for _, stmt := range block.Body {
			if decl, ok := stmt.(*ast.AssignmentExpression); ok && decl.Operator == ast.AssignmentDeclare {
				name, named := decl.Left.(*ast.Identifier)
				literal, generator := decl.Right.(*ast.IteratorLiteral)
				if named && generator && uses[name.Name] == 2 {
					decls[name.Name] = literal
				}
			}
			if loop, ok := stmt.(*ast.ForLoop); ok {
				name, named := loop.Iterable.(*ast.Identifier)
				if !named {
					continue
				}
				if literal := decls[name.Name]; literal != nil && fusibleGeneratorConsumer(loop) {
					result[literal] = loop
				}
			}
		}
		return true
	})
	return result
}

func fusibleGeneratorConsumer(loop *ast.ForLoop) bool {
	if _, _, err := forPatternName(loop.Pattern); err != nil {
		return false
	}
	valid := true
	ast.Walk(loop.Body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.ReturnStatement, *ast.BreakStatement, *ast.ContinueStatement, *ast.BreakpointExpression,
			*ast.PropagationExpression, *ast.UnwrapExpression, *ast.LambdaExpression, *ast.FunctionDefinition, *ast.SpawnExpression,
			*ast.IteratorLiteral:
			valid = false
		}
		return valid
	})
	return valid
}

func (g *gen) scanFusedGeneratorFor(loop *ast.ForLoop) (bool, error) {
	var literal *ast.IteratorLiteral
	for candidate, consumer := range g.generatorFusions {
		if consumer == loop {
			literal = candidate
			break
		}
	}
	plan := g.generators[literal]
	if plan == nil || !plan.direct {
		return false, nil
	}
	literal = plan.body
	name := fmt.Sprintf("$generator_consume_%d", len(g.forLoops))
	annotation, _ := typeExprOf(*plan.family.typ.elem)
	pattern, named, _ := forPatternName(loop.Pattern)
	if !named {
		pattern = name + "_unused"
	}
	callback := ast.NewLambdaExpression([]*ast.FunctionParameter{ast.Param(pattern, annotation)}, loop.Body, ast.Ty("void"), nil, nil, false)
	driver := generatorLambda(literal, plan.family.typ).Params[0].Name.(*ast.Identifier).Name
	producerBody := make([]ast.Statement, 0, len(literal.Body))
	for _, stmt := range literal.Body {
		call, yield, stop := generatorDriverCall(stmt, driver)
		if yield {
			replacement := ast.NewFunctionCall(ast.ID(name), call.Arguments, nil, false)
			inheritSyntaxSource(call, replacement)
			stmt = replacement
		} else if stop {
			stmt = ast.NewReturnStatement(nil)
		}
		producerBody = append(producerBody, stmt)
	}
	producer := ast.NewLambdaExpression(nil, ast.NewBlockExpression(producerBody), ast.Ty("void"), nil, nil, false)
	block := ast.NewBlockExpression([]ast.Statement{
		ast.NewAssignmentExpression(ast.AssignmentDeclare, ast.ID(name), callback),
		ast.NewFunctionCall(producer, nil, nil, false),
	})
	ast.SetSpan(block, loop.Span())
	if err := g.scanExpr(block); err != nil {
		return true, err
	}
	plan.fused = true
	g.forLoops[loop] = forState{protocol: block, result: g.allocSlot(unitType())}
	return true, nil
}

func (g *gen) markIteratorLoweringCaptures() {
	// Preserve source order when capture cells need allocating parameter slots.
	ast.Walk(g.fn.fn.Body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.LambdaExpression, *ast.FunctionDefinition, *ast.SpawnExpression, *ast.IteratorLiteral:
			return false
		}
		loop, ok := node.(*ast.ForLoop)
		if !ok {
			return true
		}
		state := g.forLoops[loop]
		if state.protocol == nil {
			return true
		}
		for _, lambda := range directLambdas(state.protocol) {
			for _, name := range lambdaFree(lambda) {
				g.markCaptured(name)
			}
		}
		return true
	})
}
