package graal

import (
	"errors"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) scanStmts(stmts []ast.Statement) error {
	if err := g.declareLocalFunctions(stmts); err != nil {
		return err
	}
	saved, hinted := g.hint, g.hinted
	following := g.followingStmts
	defer func() { g.hint, g.hinted = saved, hinted; g.followingStmts = following }()
	for i, stmt := range stmts {
		g.followingStmts = stmts[i+1:]
		g.noteImmediateSpawnJoin(stmt, g.followingStmts)
		g.hint, g.hinted = saved, hinted
		if hinted && i != len(stmts)-1 {
			g.hinted = false
		}
		if err := g.scanStmt(stmt); err != nil {
			return err
		}
	}
	return nil
}

func (g *gen) scanStmt(stmt ast.Statement) (err error) {
	defer func() { g.locateFailure(err, stmt) }()
	if g.scannedStmts[stmt] {
		return nil
	}
	g.scannedStmts[stmt] = true
	if _, failed := g.evaluationFailureOf(stmt); failed {
		return g.scanEvaluationFailure(stmt)
	}
	defer g.inRegion(stmt)()
	defer func() {
		if err != nil {
			delete(g.scannedStmts, stmt)
		}
	}()
	switch n := stmt.(type) {
	case *ast.AssignmentExpression:
		if g.captureProbedWrite(n) {
			return errWriteProbed
		}
		if lambda, ok := localFunctionDeclaration(n); ok {
			return g.scanLocalFunction(lambda)
		}
		if err := g.checkGlobalWrite(n); err != nil {
			return err
		}
		if g.globalDeclaration(n) {
			return g.scanGlobalDeclaration(n)
		}
		if discardAssign(n) {
			if n.Operator != ast.AssignmentAssign {
				return g.fail(n, "discard assignment cannot declare")
			}
			return g.scanExpr(n.Right)
		}
		if pattern, ok := n.Left.(*ast.ArrayPattern); ok {
			return g.scanArrayAssign(n, pattern)
		}
		if pattern, ok := n.Left.(*ast.StructPattern); ok {
			return g.scanStructAssign(n, pattern)
		}
		if typed, ok := n.Left.(*ast.TypedPattern); ok {
			return g.scanTypedDecl(n, typed)
		}
		if n.Operator != ast.AssignmentDeclare {
			if handled, err := g.scanPendingPatternWrite(n); handled || err != nil {
				return err
			}
			if target, ok := n.Left.(*ast.IndexExpression); ok && n.Operator == ast.AssignmentAssign {
				return g.scanIndexAssignment(target, n.Right)
			}
			if member, ok := n.Left.(*ast.MemberAccessExpression); ok {
				return g.scanFieldAssignmentValue(member, n.Right)
			}
			return g.scanLocalVersionWrite(n)
		}
		id, ok := n.Left.(*ast.Identifier)
		if !ok {
			return g.fail(n, "declaration target must be a name")
		}
		if g.pendingPatternBinding(id.Name) != nil {
			return g.fail(n, "%s", redeclaredMessage([]string{id.Name}))
		}
		if _, exists := g.bindings[id.Name]; exists {
			return g.fail(n, "%s", redeclaredMessage([]string{id.Name}))
		}
		if lambda, ok := n.Right.(*ast.LambdaExpression); ok && len(lambda.GenericParams) == 0 && hasUntypedParameters(lambda.Params) {
			if err := g.noteStoredCallbackInputs(id.Name, lambda, g.followingStmts); err != nil {
				return err
			}
		}
		if g.overlay != nil {
			if _, exists := g.overlay[id.Name]; exists {
				return g.fail(n, "%s", redeclaredMessage([]string{id.Name}))
			}
		}
		if elem, mem, ok, err := g.channelElemFor(id, n.Right); err != nil {
			return err
		} else if ok {
			g.channelElem = &elem
			g.channelNews[mem] = elem
		}
		if context, ok := g.openLiteralContext(id, n.Right); ok {
			previous, hinted := g.hint, g.hinted
			g.hint, g.hinted = context, true
			defer func() { g.hint, g.hinted = previous, hinted }()
		}
		if context, ok := g.nilDeclarationType(id, n.Right); ok {
			previous, hinted := g.hint, g.hinted
			g.hint, g.hinted = context, true
			defer func() { g.hint, g.hinted = previous, hinted }()
		}
		typ, err := g.inferStoredValue(n.Right)
		if context, ok := g.nilDeclarationType(id, n.Right); ok {
			typ = context
		}
		g.channelElem = nil
		if context, ok := g.returnedBindings[id.Name]; err != nil && ok {
			previous, hinted := g.hint, g.hinted
			g.hint, g.hinted = context, true
			defer func() { g.hint, g.hinted = previous, hinted }()
			typ, err = g.inferType(n.Right)
		}
		if err != nil && checkedLaterUse.table != nil {
			// What the checker found out holds; the probes below know less.
			if context, found := g.laterUseContext(id); found {
				if lambda, ok := n.Right.(*ast.LambdaExpression); ok && context.kind == kindFunc {
					if err := g.noteExpectedLambda(lambda, context); err != nil {
						return err
					}
				}
				previous, hinted := g.hint, g.hinted
				g.hint, g.hinted = context, true
				defer func() { g.hint, g.hinted = previous, hinted }()
				typ, err = g.inferType(n.Right)
			}
		}
		if err != nil {
			if context, found := g.arrayWriteContext(id.Name, n.Right, g.followingStmts); found {
				previous, hinted := g.hint, g.hinted
				g.hint, g.hinted = context, true
				defer func() { g.hint, g.hinted = previous, hinted }()
				typ, err = g.inferType(n.Right)
			}
		}
		if err != nil {
			if context, found := g.methodCallContext(id.Name, n.Right, g.followingStmts); found {
				previous, hinted := g.hint, g.hinted
				g.hint, g.hinted = context, true
				defer func() { g.hint, g.hinted = previous, hinted }()
				typ, err = g.inferType(n.Right)
			}
		}
		if err != nil {
			if context, found := g.factoryFieldContext(id.Name, n.Right, g.followingStmts); found {
				previous, hinted := g.hint, g.hinted
				g.hint, g.hinted = context, true
				defer func() { g.hint, g.hinted = previous, hinted }()
				typ, err = g.inferType(n.Right)
			}
		}
		if err != nil {
			if context, found := g.assignedValueContext(id.Name, g.followingStmts); found {
				previous, hinted := g.hint, g.hinted
				g.hint, g.hinted = context, true
				defer func() { g.hint, g.hinted = previous, hinted }()
				typ, err = g.inferType(n.Right)
			}
		}
		if err != nil {
			context, found := g.laterUseContext(id)
			if !found {
				context, found = g.loadedLaterUse(id)
			}
			if found {
				if lambda, ok := n.Right.(*ast.LambdaExpression); ok && context.kind == kindFunc {
					if err := g.noteExpectedLambda(lambda, context); err != nil {
						return err
					}
				}
				previous, hinted := g.hint, g.hinted
				g.hint, g.hinted = context, true
				defer func() { g.hint, g.hinted = previous, hinted }()
				typ, err = g.inferType(n.Right)
			}
		}
		if err != nil {
			if errors.As(err, new(*unresolvedTypeName)) || errors.As(err, new(*uninferredTypeArgument)) || errors.As(err, new(*undeterminedOwner)) {
				if structure, union := g.receiverFactoryOwner(n.Right); structure != nil || union != nil {
					return g.fail(n, "cannot infer the type arguments of %s; annotate the declaration (%s: Type Args := ...)", variableSourceName(id.Name), variableSourceName(id.Name))
				}
			}
			return err
		}
		typ, err = g.sharedLocalType(id.Name, typ)
		if err != nil {
			return err
		}
		g.bindings[id.Name] = binding{slot: g.nextSlot, typ: typ}
		g.nextSlot += typ.slots()
		g.noteVersionDeclaration(id.Name, g.bindings[id.Name], n.Right)
		g.noteNativeMemberOrigin(g.bindings[id.Name], n.Right)
		return g.scanExpr(n.Right)
	case *ast.IfExpression:
		if err := g.scanCondition(n.IfCondition); err != nil {
			return err
		}
		if n.IfBody != nil {
			if err := g.scanBlockArm(n.IfBody); err != nil {
				return err
			}
		}
		for _, clause := range n.ElseIfClauses {
			if err := g.scanCondition(clause.Condition); err != nil {
				return err
			}
			if clause.Body != nil {
				if err := g.scanBlockArm(clause.Body); err != nil {
					return err
				}
			}
		}
		if n.ElseBody != nil {
			return g.scanBlockArm(n.ElseBody)
		}
	case *ast.WhileLoop:
		return g.scanWhile(n)
	case *ast.ForLoop:
		return g.scanFor(n)
	case *ast.LoopExpression:
		return g.scanLoop(n, false)
	case *ast.BreakpointExpression:
		return g.scanBreakpoint(n, false)
	case *ast.BreakStatement:
		return g.scanBreak(n)
	case *ast.ContinueStatement:
		return g.scanContinue(n)
	case *ast.BlockExpression:
		return g.scanPlannedBlock(n)
	case *ast.ReturnStatement:
		saved, hinted := g.hint, g.hinted
		if g.fn.ret.kind != kindVoid {
			g.hint, g.hinted = g.fn.ret, true
		}
		err := g.scanExpr(n.Argument)
		g.hint, g.hinted = saved, hinted
		if err == nil {
			g.noteReturnVersions(n)
		}
		return err
	case *ast.RaiseStatement:
		return g.scanExpr(n.Expression)
	case *ast.DynImportStatement:
		return g.bindDynImport(n)
	default:
		if expr, ok := stmt.(ast.Expression); ok {
			return g.scanExpr(expr)
		}
	}
	return nil
}

func (g *gen) scanExpr(expr ast.Expression) (err error) {
	defer func() { g.locateFailure(err, expr) }()
	if expr == nil {
		return nil
	}
	if _, failed := g.evaluationFailureOf(expr); failed {
		return g.scanEvaluationFailure(expr)
	}
	defer g.operandFrame(expr)()
	defer g.inWantedType(expr)()
	defer g.inRegion(expr)()
	if receiver := g.nilSafeReceiver(expr); receiver != nil {
		return g.scanExpr(receiver)
	}
	if native, err := g.nativeArrayInterfaceCall(expr); native != nil || err != nil {
		if err != nil {
			return err
		}
		return g.scanExpr(native)
	}
	if ranged := g.rangeCall(expr); ranged != nil {
		return g.scanExpr(ranged)
	}
	if value := g.awaited(expr); value != nil {
		return g.scanExpr(value)
	}
	if value := g.applied(expr); value != nil {
		return g.scanExpr(value)
	}
	if plan, err := g.prepareUsingMethodCall(expr); plan != nil || err != nil {
		if err != nil {
			return err
		}
		return g.scanCallArgs(plan.call.Arguments, plan.sig.params)
	}
	if plan, err := g.evaluatedSafeMemberCall(expr); plan != nil || err != nil {
		if err != nil {
			return err
		}
		return g.scanSafeMemberCall(plan)
	}
	if plan, err := g.wrappedFieldCall(expr); plan != nil || err != nil {
		if err != nil {
			return err
		}
		return g.scanWrappedFieldCall(plan)
	}
	if plan, err := g.openMemberCall(expr); plan != nil || err != nil {
		if err != nil {
			return err
		}
		return g.scanOpenMemberCall(plan)
	}
	if pipe, ok := pipeExpression(expr); ok {
		return g.scanPipe(pipe)
	}
	if plan, err := g.partialValue(expr); plan != nil || err != nil {
		if err != nil {
			return err
		}
		return g.scanPartial(plan)
	}
	if _, form := placeholderOperands(expr); form {
		// The subject and clauses are typed in the lambda, not here.
		if lambda, owned, err := g.placeholderLambda(expr); owned || err != nil {
			if err != nil {
				return err
			}
			return g.scanExpr(lambda)
		}
	}
	switch n := expr.(type) {
	case *ast.BinaryExpression:
		defer g.operandContext(n)()
		if len(g.abruptOperationOperands(n)) != 0 {
			return g.scanAbruptOperation(n)
		}
		g.typeComparedLiterals(n)
		if err := g.scanExpr(n.Left); err != nil {
			return err
		}
		if found, err := g.scanOperatorArguments(n); found || err != nil {
			return err
		}
		if err := g.scanExpr(n.Right); err != nil {
			return err
		}
		return g.scanNumericUnion(n)
	case *ast.UnaryExpression:
		if g.checkingUnreachableOperands && n.Operator == ast.UnaryOperatorNegate {
			if _, literal := n.Operand.(*ast.IntegerLiteral); literal {
				return g.checkAbruptIntegerLiteral(n)
			}
		}
		if err := g.scanExpr(n.Operand); err != nil {
			return err
		}
		return g.scanNumericUnaryUnion(n)
	case *ast.IntegerLiteral:
		if g.checkingUnreachableOperands {
			return g.checkAbruptIntegerLiteral(n)
		}
	case *ast.MemberAccessExpression:
		defer g.withoutValueContext()()
		return g.scanExpr(n.Object)
	case *ast.TypeCastExpression:
		if planned := g.planNarrowingCast(n); planned != nil {
			return g.scanExpr(planned)
		}
		if context, ok := g.castOperandContext(n); ok {
			defer func(hint valType, hinted bool) { g.hint, g.hinted = hint, hinted }(g.hint, g.hinted)
			g.hint, g.hinted = context, true
		}
		return g.scanExpr(n.Expression)
	case *ast.FunctionCall:
		callee := n.Callee
		if member, ok := callee.(*ast.MemberAccessExpression); ok {
			callee = member.Object // A direct call does not construct a bound value.
		}
		leave := g.withoutValueContext()
		err := g.scanExpr(callee)
		leave()
		if err != nil {
			return err
		}
		if err := g.scanCallArguments(n); err != nil {
			return err
		}
		return g.scanHashKernelCall(n)
	case *ast.SpawnExpression:
		sig, err := g.spawnFunction(n)
		if err != nil {
			return err
		}
		return g.scanSpawnCall(n, sig)
	case *ast.StructLiteral:
		return g.scanStructLiteral(n)
	case *ast.MapLiteral:
		return g.scanMapLiteral(n)
	case *ast.ArrayLiteral:
		if g.hinted {
			// Each element expects the array's element type, if there is one.
			saved := g.hint
			if array, found := arrayLiteralContext(g.hint); found {
				g.hint = *array.elem
			} else {
				g.hinted = false
			}
			defer func() { g.hint, g.hinted = saved, true }()
		}
		for _, element := range n.Elements {
			if err := g.scanExpr(element); err != nil {
				return err
			}
		}
	case *ast.IndexExpression:
		defer g.withoutValueContext()()
		if err := g.scanExpr(n.Object); err != nil {
			return err
		}
		return g.scanIndexRead(n)
	case *ast.MatchExpression:
		return g.scanMatch(n)
	case *ast.RescueExpression:
		return g.scanRescue(n)
	case *ast.EnsureExpression:
		return g.scanEnsure(n)
	case *ast.PropagationExpression:
		err := g.scanExpr(n.Expression)
		if err == nil {
			g.noteReturnVersions(n)
		}
		return err
	case *ast.UnwrapExpression:
		return g.scanExpr(n.Expression)
	case *ast.AwaitExpression:
		if open := g.openAwaitOf(n); open != nil {
			return g.scanOpenAwait(n, open)
		}
		collection, err := g.awaitCollection(n)
		if err != nil {
			return err
		}
		return g.scanExpr(collection)
	case *ast.StringInterpolation:
		return g.scanInterpolation(n)
	case *ast.LambdaExpression:
		return nil // Its parameters and locals belong to the deferred function.
	case *ast.IteratorLiteral:
		_, err := g.planGenerator(n)
		return err
	case *ast.RangeExpression:
		if err := g.noteRange(n); err != nil {
			return err
		}
		if err := g.scanExpr(n.Start); err != nil {
			return err
		}
		return g.scanExpr(n.End)
	case *ast.LoopExpression:
		return g.scanLoop(n, true)
	case *ast.BreakpointExpression:
		return g.scanBreakpoint(n, true)
	case *ast.OrElseExpression:
		return g.scanOrElse(n)
	case *ast.IfExpression, *ast.BlockExpression, *ast.AssignmentExpression:
		return g.scanStmt(n)
	}
	return nil
}
