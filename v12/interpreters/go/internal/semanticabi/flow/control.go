package flow

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

func (lower *lowerer) lowerShortCircuit(expression *ast.BinaryExpression) (uint32, error) {
	left, err := lower.lowerExpression(expression.Left)
	if err != nil {
		return 0, err
	}
	// Able's short-circuit operators return the selected operand, so the
	// result is not restricted to bool even though selection uses truthiness.
	result := lower.newRegister(lower.dynamicType())
	origin := lower.current
	rightBlock := lower.newBlock()
	shortBlock := lower.newBlock()
	mergeBlock := lower.newBlock()
	trueBlock, falseBlock := rightBlock, shortBlock
	if expression.Operator == "||" {
		trueBlock, falseBlock = shortBlock, rightBlock
	}
	if err := lower.emitTo(origin, expression, semanticabi.OpBranch, left, trueBlock, falseBlock); err != nil {
		return 0, err
	}
	lower.setCurrent(shortBlock)
	if err := lower.emit(expression, semanticabi.OpMoveValue, result, left); err != nil {
		return 0, err
	}
	if err := lower.emit(expression, semanticabi.OpJump, mergeBlock); err != nil {
		return 0, err
	}
	lower.setCurrent(rightBlock)
	right, err := lower.lowerExpression(expression.Right)
	if err != nil {
		return 0, err
	}
	if err := lower.emit(expression, semanticabi.OpMoveValue, result, right); err != nil {
		return 0, err
	}
	if err := lower.emit(expression, semanticabi.OpJump, mergeBlock); err != nil {
		return 0, err
	}
	lower.setCurrent(mergeBlock)
	return result, nil
}

func (lower *lowerer) lowerIf(expression *ast.IfExpression) (uint32, bool, error) {
	return lower.lowerIfParts(
		expression,
		expression.IfCondition,
		expression.IfBody,
		expression.ElseIfClauses,
		expression.ElseBody,
	)
}

func (lower *lowerer) lowerIfParts(
	node ast.Node,
	conditionExpression ast.Expression,
	body *ast.BlockExpression,
	elseIfClauses []*ast.ElseIfClause,
	elseBody *ast.BlockExpression,
) (uint32, bool, error) {
	condition, err := lower.lowerExpression(conditionExpression)
	if err != nil {
		return 0, false, err
	}
	result := lower.newRegister(lower.dynamicType())
	origin := lower.current
	thenBlock := lower.newBlock()
	elseBlock := lower.newBlock()
	if err := lower.emitTo(origin, node, semanticabi.OpBranch, condition, thenBlock, elseBlock); err != nil {
		return 0, false, err
	}

	fallBlocks := make([]uint32, 0, 2)
	lower.setCurrent(thenBlock)
	thenValue, thenProduced, err := lower.lowerBlock(body)
	if err != nil {
		return 0, false, err
	}
	if !lower.currentBlock().terminated {
		if !thenProduced {
			thenValue, err = lower.emitVoid(body)
			if err != nil {
				return 0, false, err
			}
		}
		if err := lower.emit(body, semanticabi.OpMoveValue, result, thenValue); err != nil {
			return 0, false, err
		}
		fallBlocks = append(fallBlocks, lower.current)
	}

	lower.setCurrent(elseBlock)
	var elseValue uint32
	elseProduced := false
	if len(elseIfClauses) != 0 {
		clause := elseIfClauses[0]
		elseValue, elseProduced, err = lower.lowerIfParts(
			clause,
			clause.Condition,
			clause.Body,
			elseIfClauses[1:],
			elseBody,
		)
	} else if elseBody != nil {
		elseValue, elseProduced, err = lower.lowerBlock(elseBody)
		if err != nil {
			return 0, false, err
		}
	}
	if !lower.currentBlock().terminated {
		if !elseProduced {
			elseValue, err = lower.emitNil(node)
			if err != nil {
				return 0, false, err
			}
		}
		if err := lower.emit(node, semanticabi.OpMoveValue, result, elseValue); err != nil {
			return 0, false, err
		}
		fallBlocks = append(fallBlocks, lower.current)
	}
	if len(fallBlocks) == 0 {
		return 0, false, nil
	}
	merge := lower.newBlock()
	for _, blockID := range fallBlocks {
		if err := lower.emitTo(blockID, node, semanticabi.OpJump, merge); err != nil {
			return 0, false, err
		}
	}
	lower.setCurrent(merge)
	return result, true, nil
}

func (lower *lowerer) lowerLoop(expression *ast.LoopExpression) (uint32, bool, error) {
	origin := lower.current
	result := lower.newRegister(lower.dynamicType())
	header := lower.newBlock()
	if err := lower.emitTo(origin, expression, semanticabi.OpJump, header); err != nil {
		return 0, false, err
	}
	lower.loops = append(lower.loops, loopTarget{
		continueBlock:  header,
		breakBlock:     semanticabi.NoIndex,
		resultRegister: result,
	})
	lower.setCurrent(header)
	_, _, err := lower.lowerBlock(expression.Body)
	if err != nil {
		return 0, false, err
	}
	if !lower.currentBlock().terminated {
		if err := lower.emit(expression, semanticabi.OpJump, header); err != nil {
			return 0, false, err
		}
	}
	target := lower.loops[len(lower.loops)-1]
	lower.loops = lower.loops[:len(lower.loops)-1]
	if target.breakBlock == semanticabi.NoIndex {
		return result, false, nil
	}
	lower.setCurrent(target.breakBlock)
	return result, true, nil
}

func (lower *lowerer) lowerWhile(loop *ast.WhileLoop) (uint32, bool, error) {
	if loop == nil || loop.Condition == nil || loop.Body == nil {
		return 0, false, fmt.Errorf("semanticabi flow: incomplete while loop")
	}
	result := lower.newRegister(lower.dynamicType())
	void, err := lower.emitVoid(loop)
	if err != nil {
		return 0, false, err
	}
	if err := lower.emit(
		loop,
		semanticabi.OpMoveValue,
		result,
		void,
	); err != nil {
		return 0, false, err
	}
	origin := lower.current
	header := lower.newBlock()
	body := lower.newBlock()
	exit := lower.newBlock()
	if err := lower.emitTo(origin, loop, semanticabi.OpJump, header); err != nil {
		return 0, false, err
	}
	lower.setCurrent(header)
	condition, err := lower.lowerExpression(loop.Condition)
	if err != nil {
		return 0, false, err
	}
	if err := lower.emit(
		loop,
		semanticabi.OpBranch,
		condition,
		body,
		exit,
	); err != nil {
		return 0, false, err
	}
	lower.loops = append(lower.loops, loopTarget{
		continueBlock:  header,
		breakBlock:     exit,
		resultRegister: result,
	})
	lower.setCurrent(body)
	_, _, err = lower.lowerBlock(loop.Body)
	if err != nil {
		return 0, false, err
	}
	if !lower.currentBlock().terminated {
		if err := lower.emit(loop, semanticabi.OpJump, header); err != nil {
			return 0, false, err
		}
	}
	lower.loops = lower.loops[:len(lower.loops)-1]
	lower.setCurrent(exit)
	return result, true, nil
}

func (lower *lowerer) lowerFor(loop *ast.ForLoop) (uint32, bool, error) {
	if loop == nil || loop.Iterable == nil || loop.Body == nil {
		return 0, false, fmt.Errorf("semanticabi flow: incomplete for loop")
	}
	name, ok := patternBindingName(loop.Pattern)
	if !ok {
		return 0, false, fmt.Errorf(
			"semanticabi flow: unsupported for pattern %T",
			loop.Pattern,
		)
	}
	iterable, err := lower.lowerExpression(loop.Iterable)
	if err != nil {
		return 0, false, err
	}
	state, _, err := lower.emitLiteral(ast.Int(0))
	if err != nil {
		return 0, false, err
	}
	result := lower.newRegister(lower.dynamicType())
	void, err := lower.emitVoid(loop)
	if err != nil {
		return 0, false, err
	}
	if err := lower.emit(
		loop,
		semanticabi.OpMoveValue,
		result,
		void,
	); err != nil {
		return 0, false, err
	}
	origin := lower.current
	header := lower.newBlock()
	bodyBlock := lower.newBlock()
	exit := lower.newBlock()
	if err := lower.emitTo(origin, loop, semanticabi.OpJump, header); err != nil {
		return 0, false, err
	}
	lower.setCurrent(header)
	elementType := lower.dynamicType()
	element := lower.newRegister(elementType)
	done := lower.newRegister(lower.boolType())
	if err := lower.emit(
		loop,
		semanticabi.OpIteratorNext,
		element,
		done,
		elementType,
		iterable,
		state,
	); err != nil {
		return 0, false, err
	}
	if err := lower.emit(
		loop,
		semanticabi.OpBranch,
		done,
		exit,
		bodyBlock,
	); err != nil {
		return 0, false, err
	}
	lower.loops = append(lower.loops, loopTarget{
		continueBlock:  header,
		breakBlock:     exit,
		resultRegister: result,
	})
	lower.setCurrent(bodyBlock)
	lower.pushScope()
	lower.bind(name, binding{register: element, typeID: elementType})
	_, _, err = lower.lowerBlock(loop.Body)
	lower.popScope()
	if err != nil {
		return 0, false, err
	}
	if !lower.currentBlock().terminated {
		if err := lower.emit(loop, semanticabi.OpJump, header); err != nil {
			return 0, false, err
		}
	}
	lower.loops = lower.loops[:len(lower.loops)-1]
	lower.setCurrent(exit)
	return result, true, nil
}

func (lower *lowerer) lowerEnsure(
	expression *ast.EnsureExpression,
) (uint32, error) {
	tryLambda := ast.NewLambdaExpression(
		nil,
		expression.TryExpression,
		nil,
		nil,
		nil,
		true,
	)
	ensureLambda := ast.NewLambdaExpression(
		nil,
		expression.EnsureBlock,
		nil,
		nil,
		nil,
		true,
	)
	tryValue, err := lower.lowerLambda(tryLambda)
	if err != nil {
		return 0, err
	}
	ensureValue, err := lower.lowerLambda(ensureLambda)
	if err != nil {
		return 0, err
	}
	resultType := lower.dynamicType()
	result := lower.newRegister(resultType)
	return result, lower.emit(
		expression,
		semanticabi.OpInvokeEnsure,
		result,
		resultType,
		tryValue,
		ensureValue,
	)
}

func (lower *lowerer) lowerRescue(
	expression *ast.RescueExpression,
) (uint32, error) {
	tryLambda := ast.NewLambdaExpression(
		nil,
		expression.MonitoredExpression,
		nil,
		nil,
		nil,
		true,
	)
	errorName := "__able_rescued_error"
	handlerBody := ast.NewMatchExpression(
		ast.ID(errorName),
		expression.Clauses,
	)
	handlerLambda := ast.NewLambdaExpression(
		[]*ast.FunctionParameter{
			ast.Param(errorName, ast.Ty("dynamic")),
		},
		handlerBody,
		nil,
		nil,
		nil,
		true,
	)
	tryValue, err := lower.lowerLambda(tryLambda)
	if err != nil {
		return 0, err
	}
	handlerValue, err := lower.lowerLambda(handlerLambda)
	if err != nil {
		return 0, err
	}
	resultType := lower.dynamicType()
	result := lower.newRegister(resultType)
	return result, lower.emit(
		expression,
		semanticabi.OpInvokeRescue,
		result,
		resultType,
		tryValue,
		handlerValue,
	)
}

func (lower *lowerer) lowerBreak(statement *ast.BreakStatement) (uint32, bool, error) {
	if len(lower.loops) == 0 {
		return 0, false, fmt.Errorf("semanticabi flow: break outside loop")
	}
	if statement.Label != nil {
		return 0, false, fmt.Errorf("semanticabi flow: labeled break is not admitted")
	}
	var value uint32
	var err error
	if statement.Value == nil {
		value, err = lower.emitNil(statement)
	} else {
		value, err = lower.lowerExpression(statement.Value)
	}
	if err != nil {
		return 0, false, err
	}
	// Resolve the target after lowering the value. Nested expressions can
	// temporarily grow the loop stack and reallocate its backing slice.
	loop := &lower.loops[len(lower.loops)-1]
	if loop.breakBlock == semanticabi.NoIndex {
		origin := lower.current
		loop.breakBlock = lower.newBlock()
		lower.setCurrent(origin)
	}
	if err := lower.emit(statement, semanticabi.OpMoveValue, loop.resultRegister, value); err != nil {
		return 0, false, err
	}
	return 0, false, lower.emit(statement, semanticabi.OpJump, loop.breakBlock)
}

func (lower *lowerer) lowerContinue(statement *ast.ContinueStatement) (uint32, bool, error) {
	if len(lower.loops) == 0 {
		return 0, false, fmt.Errorf("semanticabi flow: continue outside loop")
	}
	if statement.Label != nil {
		return 0, false, fmt.Errorf("semanticabi flow: labeled continue is not admitted")
	}
	target := lower.loops[len(lower.loops)-1].continueBlock
	return 0, false, lower.emit(statement, semanticabi.OpJump, target)
}

func (lower *lowerer) lowerReturn(statement *ast.ReturnStatement) (uint32, bool, error) {
	var value uint32
	var err error
	if statement.Argument == nil {
		value, err = lower.emitVoid(statement)
	} else {
		value, err = lower.lowerExpression(statement.Argument)
		if err == nil && lower.declaredVoid {
			value, err = lower.emitVoid(statement)
		}
	}
	if err != nil {
		return 0, false, err
	}
	return 0, false, lower.emit(statement, semanticabi.OpReturnValue, value)
}

func (lower *lowerer) lowerRaise(statement *ast.RaiseStatement) (uint32, bool, error) {
	value, err := lower.lowerExpression(statement.Expression)
	if err != nil {
		return 0, false, err
	}
	return 0, false, lower.emit(statement, semanticabi.OpRaiseValue, value)
}

func (lower *lowerer) lowerRethrow(
	statement *ast.RethrowStatement,
) (uint32, bool, error) {
	rescued, ok := lower.lookup("__able_rescued_error")
	if !ok {
		return 0, false, fmt.Errorf("semanticabi flow: rethrow outside rescue")
	}
	return 0, false, lower.emit(
		statement,
		semanticabi.OpRaiseValue,
		rescued.register,
	)
}

func (lower *lowerer) lowerMatch(expression *ast.MatchExpression) (uint32, bool, error) {
	subject, err := lower.lowerExpression(expression.Subject)
	if err != nil {
		return 0, false, err
	}
	if len(expression.Clauses) == 0 {
		return 0, false, fmt.Errorf("semanticabi flow: match has no clauses")
	}
	result := lower.newRegister(lower.dynamicType())
	siteID := uint32(len(lower.image.MatchSites))
	lower.image.MatchSites = append(
		lower.image.MatchSites,
		semanticabi.MatchSiteRecord{},
	)
	clauseStart := uint32(len(lower.image.MatchClauses))
	lower.image.MatchClauses = append(
		lower.image.MatchClauses,
		make([]semanticabi.MatchClauseRecord, len(expression.Clauses))...,
	)
	testBlock := lower.current
	fallBlocks := make([]uint32, 0, len(expression.Clauses))
	for clauseOffset, clause := range expression.Clauses {
		if clause == nil || clause.Pattern == nil || clause.Body == nil {
			return 0, false, fmt.Errorf(
				"semanticabi flow: incomplete match clause %d",
				clauseOffset,
			)
		}
		bindingStart := uint32(len(lower.image.PatternBinds))
		pattern, err := lower.freezePattern(
			clause.Pattern,
			lower.registerType(subject),
		)
		if err != nil {
			return 0, false, err
		}
		bindingCount := uint32(len(lower.image.PatternBinds)) - bindingStart
		condition := lower.newRegister(lower.boolType())
		bindingBlock := lower.newBlock()
		bodyBlock := bindingBlock
		guardBlock := semanticabi.NoIndex
		if clause.Guard != nil {
			guardBlock = bindingBlock
			bodyBlock = lower.newBlock()
		}
		nextBlock := lower.newBlock()
		lower.image.MatchClauses[clauseStart+uint32(clauseOffset)] =
			semanticabi.MatchClauseRecord{
				Function:     0,
				Pattern:      pattern,
				BindingStart: bindingStart,
				BindingCount: bindingCount,
				TestBlock:    testBlock,
				GuardBlock:   guardBlock,
				BodyBlock:    bodyBlock,
				NextBlock:    nextBlock,
			}
		if err := lower.emitTo(
			testBlock,
			clause,
			semanticabi.OpPatternTest,
			condition,
			subject,
			siteID,
			uint32(clauseOffset),
		); err != nil {
			return 0, false, err
		}
		if err := lower.emitTo(
			testBlock,
			clause,
			semanticabi.OpBranch,
			condition,
			bindingBlock,
			nextBlock,
		); err != nil {
			return 0, false, err
		}

		lower.setCurrent(bindingBlock)
		lower.pushScope()
		for offset := uint32(0); offset < bindingCount; offset++ {
			patternBinding := lower.image.PatternBinds[bindingStart+offset]
			bound := binding{
				register: lower.newRegister(patternBinding.Type),
				typeID:   patternBinding.Type,
			}
			lower.bind(lower.image.Strings[patternBinding.Name], bound)
			if err := lower.emit(
				clause.Pattern,
				semanticabi.OpPatternBind,
				bound.register,
				patternBinding.Type,
				siteID,
				uint32(clauseOffset),
				offset,
			); err != nil {
				lower.popScope()
				return 0, false, err
			}
		}
		if clause.Guard != nil {
			guard, err := lower.lowerExpression(clause.Guard)
			if err != nil {
				lower.popScope()
				return 0, false, err
			}
			if lower.currentBlock().terminated {
				lower.popScope()
				return 0, false, fmt.Errorf(
					"semanticabi flow: terminating match guard",
				)
			}
			if err := lower.emit(
				clause.Guard,
				semanticabi.OpBranch,
				guard,
				bodyBlock,
				nextBlock,
			); err != nil {
				lower.popScope()
				return 0, false, err
			}
			lower.setCurrent(bodyBlock)
		}
		bodyValue, produced, err := lower.lowerMatchBody(clause.Body)
		lower.popScope()
		if err != nil {
			return 0, false, err
		}
		if !lower.currentBlock().terminated {
			if !produced {
				bodyValue, err = lower.emitVoid(clause)
				if err != nil {
					return 0, false, err
				}
			}
			if err := lower.emit(clause, semanticabi.OpMoveValue, result, bodyValue); err != nil {
				return 0, false, err
			}
			fallBlocks = append(fallBlocks, lower.current)
		}
		testBlock = nextBlock
	}
	lower.image.MatchSites[siteID] = semanticabi.MatchSiteRecord{
		Function:    0,
		ClauseStart: clauseStart,
		ClauseCount: uint32(len(expression.Clauses)),
	}
	lower.setCurrent(testBlock)
	if err := lower.emit(expression, semanticabi.OpMatchFail); err != nil {
		return 0, false, err
	}
	if len(fallBlocks) == 0 {
		return 0, false, nil
	}
	merge := lower.newBlock()
	for _, blockID := range fallBlocks {
		if err := lower.emitTo(blockID, expression, semanticabi.OpJump, merge); err != nil {
			return 0, false, err
		}
	}
	lower.setCurrent(merge)
	return result, true, nil
}

func (lower *lowerer) lowerMatchBody(expression ast.Expression) (uint32, bool, error) {
	if block, ok := expression.(*ast.BlockExpression); ok {
		return lower.lowerBlock(block)
	}
	value, err := lower.lowerExpression(expression)
	return value, err == nil, err
}
