package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) emitIf(expr *ast.IfExpression, asValue bool) (bool, error) {
	return g.emitIfContinuation(expr, asValue, nil)
}

func (g *gen) emitIfContinuation(expr *ast.IfExpression, asValue bool, finish func(valType) (bool, error)) (bool, error) {
	if expr.IfBody == nil {
		return false, g.fail(expr, "if is missing a body")
	}
	type arm struct {
		cond ast.Expression
		body *ast.BlockExpression
	}
	arms := []arm{{cond: expr.IfCondition, body: expr.IfBody}}
	for _, clause := range expr.ElseIfClauses {
		if clause.Body == nil {
			return false, g.fail(clause, "else-if is missing a body")
		}
		arms = append(arms, arm{cond: clause.Condition, body: clause.Body})
	}
	if expr.ElseBody != nil {
		arms = append(arms, arm{body: expr.ElseBody})
	} else if asValue {
		missing := ast.NewBlockExpression(nil) // void
		if g.missingBranchType(expr).kind == kindNil {
			missing.Body = []ast.Statement{ast.NewNilLiteral()}
		}
		arms = append(arms, arm{body: missing})
	}
	prefix := append([]vinfo(nil), g.a.stack...)
	endLabel := g.fresh("end")
	var unified valType
	unify := false
	if asValue {
		var err error
		unified, err = g.ifValueType(expr)
		if err != nil {
			return false, err
		}
		unify = true
	}
	allTerminated := true
	for i, arm := range arms {
		last := i == len(arms)-1
		nextLabel := ""
		if arm.cond != nil && !(last && expr.ElseBody == nil && i == 0) {
			if !(last && arm.cond == nil) {
				nextLabel = g.fresh("else")
			}
		}
		if arm.cond != nil {
			if last && expr.ElseBody == nil {
				nextLabel = endLabel
			}
			err := g.emitCondition(arm.cond)
			if err == transferredOperand {
				if !allTerminated {
					result := append([]vinfo(nil), prefix...)
					if asValue {
						result = append(result, unified.vinfo())
					}
					g.a.setStack(result)
					g.a.label(endLabel)
				}
				return allTerminated, nil
			}
			if err != nil {
				return false, err
			}
			g.a.ifBranch(0x99, nextLabel)
		}
		var terminated bool
		var err error
		if asValue {
			var produced valType
			previous, hinted := g.hint, g.hinted
			if tail, ok := ifTailExpression(arm.body); ok && unified.numeric() && untypedIfTail(arm.body) && literalAdopts(unified, tail) {
				g.hint, g.hinted = unified, true
			}
			sink, leave := g.offerTail(arm.body, unified)
			produced, err = g.emitValueBlock(arm.body)
			leave()
			g.hint, g.hinted = previous, hinted
			terminated = produced.kind == kindNever
			if err == nil && sink != nil {
				terminated, err = true, g.deliver(sink, produced, unified, arm.body)
			} else if err == nil && unify && !terminated {
				err = g.coerce(produced, unified, arm.body)
			}
		} else {
			terminated, err = g.emitStmtList(arm.body.Body)
		}
		if err == nil && !terminated && finish != nil {
			terminated, err = finish(unified)
		}
		if err != nil {
			return false, err
		}
		allTerminated = allTerminated && terminated
		if nextLabel == endLabel {
			g.a.setStack(prefix)
			g.a.label(endLabel)
			return false, nil
		}
		if !terminated {
			g.a.gotoLabel(endLabel)
		}
		if nextLabel != "" {
			g.a.setStack(prefix)
			g.a.label(nextLabel)
		}
	}
	if !allTerminated {
		result := append([]vinfo(nil), prefix...)
		if asValue {
			result = append(result, unified.vinfo())
		}
		g.a.setStack(result)
		g.a.label(endLabel)
	}
	return allTerminated, nil
}

type loopTarget struct {
	cont   string
	brk    string
	valued bool
	result binding
	depth  int
	prefix []vinfo
}

type loopInfo struct {
	valued bool
	result binding
	euclid *wideEuclidPlan
}

type bpInfo struct {
	name   string
	valued bool
	result binding
	prefix binding
}

type bpTarget struct {
	name   string
	end    string
	valued bool
	result binding
	depth  int
	prefix []vinfo
}

func (g *gen) beginLoop(cont, brk string) {
	g.loopStack = append(g.loopStack, loopTarget{cont: cont, brk: brk, depth: len(g.ensureStack), prefix: append([]vinfo(nil), g.a.stack...)})
}

func (g *gen) endLoop() {
	g.loopStack = g.loopStack[:len(g.loopStack)-1]
}

func (g *gen) findBreakpoint(name string) (bpTarget, bool) {
	for i := len(g.bpStack) - 1; i >= 0; i-- {
		if g.bpStack[i].name == name {
			return g.bpStack[i], true
		}
	}
	return bpTarget{}, false
}

func (g *gen) scanBreak(stmt *ast.BreakStatement) error {
	if stmt.Label != nil {
		if _, ok := g.findBreakpoint(stmt.Label.Name); !ok && stmt.Target == nil {
			return g.fail(stmt, "unknown break label")
		} else if !ok {
			g.noteNonlocalBreakContext(stmt)
		}
	}
	defer g.inBreakContext(stmt)()
	if err := g.scanExpr(stmt.Value); err != nil {
		return err
	}
	if stmt.Value == nil || g.untypedEmptyLiteral(resultExpression(stmt.Value)) {
		return nil // an empty literal takes the type of the other results
	}
	typ, err := g.inferType(stmt.Value)
	if err != nil {
		return err
	}
	g.breakTypes[stmt] = typ
	return nil
}

func (g *gen) scanContinue(stmt *ast.ContinueStatement) error {
	if stmt.Label != nil {
		return g.fail(stmt, "Labeled continue not supported")
	}
	return nil
}

func (g *gen) emitBreak(stmt *ast.BreakStatement) error {
	if stmt.Label != nil {
		target, ok := g.findBreakpoint(stmt.Label.Name)
		if !ok && stmt.Target != nil {
			return g.emitNonlocalBreak(stmt)
		}
		if !ok {
			return g.fail(stmt, "unknown break label")
		}
		return g.finishBreak(stmt, target.valued, target.result, target.end, target.depth, target.prefix)
	}
	if len(g.loopStack) == 0 {
		return g.fail(stmt, "break used outside a loop")
	}
	target := g.loopStack[len(g.loopStack)-1]
	return g.finishBreak(stmt, target.valued, target.result, target.brk, target.depth, target.prefix)
}

func (g *gen) finishBreak(stmt *ast.BreakStatement, valued bool, result binding, end string, depth int, prefix []vinfo) error {
	if valued {
		typ := nilType()
		if stmt.Value == nil {
			g.a.aconstNull()
			g.a.checkcast("java/lang/Object")
		} else {
			var err error
			leave := g.inBreakContext(stmt)
			typ, err = g.emitExpr(stmt.Value)
			leave()
			if err != nil {
				return err
			}
		}
		if err := g.coerce(typ, result.typ, stmt); err != nil {
			return err
		}
		g.store(result.slot, result.typ)
	} else if stmt.Value != nil {
		typ, err := g.emitExpr(stmt.Value)
		if err != nil {
			return err
		}
		g.discard(typ)
	}
	g.trimOperandStack(prefix)
	g.routeEnsureTransfer(ensureTransfer{label: end, depth: depth, prefix: prefix})
	return nil
}

func (g *gen) emitContinue(stmt *ast.ContinueStatement) error {
	if stmt.Label != nil {
		return g.fail(stmt, "Labeled continue not supported")
	}
	if len(g.loopStack) == 0 {
		return g.fail(stmt, "continue used outside a loop")
	}
	target := g.loopStack[len(g.loopStack)-1]
	g.trimOperandStack(target.prefix)
	g.routeEnsureTransfer(ensureTransfer{label: target.cont, depth: target.depth, prefix: target.prefix})
	return nil
}

func (g *gen) emitWhile(loop *ast.WhileLoop) error {
	_, err := g.emitWhileValue(loop, false)
	return err
}

func (g *gen) scanLoop(loop *ast.LoopExpression, asValue bool) error {
	if loop == nil || loop.Body == nil {
		return g.fail(loop, "loop is missing a body")
	}
	if info, ok := g.loops[loop]; ok {
		if !asValue || info.valued {
			return nil
		}
		typ, err := g.loopBreakType(loop)
		if err != nil {
			return err
		}
		info.valued = true
		info.result = g.allocSlot(typ)
		g.loops[loop] = info
		return nil
	}
	g.loops[loop] = loopInfo{}
	g.noteBreakContext(loop.Body, "")
	if err := g.scanStmts(loop.Body.Body); err != nil {
		return err
	}
	typ, err := g.loopBreakType(loop)
	if err != nil {
		return err
	}
	info := g.loops[loop]
	info.result.typ = typ
	info.valued = true
	info.result = g.allocSlot(typ)
	info.euclid = g.planWideEuclid(loop)
	g.loops[loop] = info
	return nil
}

func (g *gen) loopBreakType(loop *ast.LoopExpression) (valType, error) {
	values, err := g.transferValueTypes(loop.Body, "")
	if err != nil {
		return valType{}, err
	}
	return g.joinTransferred(values)
}

func (g *gen) emitLoop(loop *ast.LoopExpression, asValue bool) (valType, error) {
	info, ok := g.loops[loop]
	if !ok || loop == nil || loop.Body == nil {
		return valType{}, g.fail(loop, "loop is missing a body")
	}
	if asValue && !info.valued {
		return valType{}, g.fail(loop, "a loop used as a value needs a break value")
	}
	if g.canEmitWideEuclid(info.euclid) {
		return g.emitWideEuclid(loop, asValue, info)
	}
	defer g.enterLoopStepProof(loop)()
	return g.emitPlainLoop(loop, asValue, info)
}

func (g *gen) emitPlainLoop(loop *ast.LoopExpression, asValue bool, info loopInfo) (valType, error) {
	head := g.fresh("loop")
	end := g.fresh("lend")
	base := append([]vinfo(nil), g.a.stack...)
	release := func() {}
	if plan, ok := g.loopAppendProof(loop); ok {
		var chunk binding
		chunk, release = g.appendChunkSlot()
		g.a.label(head)
		g.emitPrimitiveAppend(plan, chunk, head)
	} else {
		g.a.label(head)
	}
	g.loopStack = append(g.loopStack, loopTarget{
		cont:   head,
		brk:    end,
		valued: asValue && info.valued,
		result: info.result,
		depth:  len(g.ensureStack), prefix: base,
	})
	terminated, err := g.emitStmtList(loop.Body.Body)
	g.endLoop()
	if err != nil {
		return valType{}, err
	}
	if !terminated {
		g.a.gotoLabel(head)
	}
	if info.result.typ.kind == kindNever {
		return valType{kind: kindNever}, nil
	}
	g.a.setStack(base)
	g.a.label(end)
	release()
	if !asValue {
		return valType{kind: kindVoid}, nil
	}
	g.load(info.result.slot, info.result.typ)
	return info.result.typ, nil
}

func (g *gen) scanBreakpoint(expr *ast.BreakpointExpression, asValue bool) error {
	if expr == nil || expr.Body == nil || expr.Label == nil || expr.Label.Name == "" {
		return g.fail(expr, "breakpoint requires a label")
	}
	if info, ok := g.bps[expr]; ok {
		if !asValue || info.valued {
			return nil
		}
		typ, err := g.breakpointType(expr)
		if err != nil {
			return err
		}
		info.valued = true
		info.result = g.allocSlot(typ)
		g.bps[expr] = info
		return nil
	}
	g.bps[expr] = bpInfo{name: expr.Label.Name, prefix: g.breakPrefixSlot(expr)}
	g.noteBreakContext(expr.Body, expr.Label.Name)
	result := g.declareBreakTarget(expr)
	g.bpStack = append(g.bpStack, bpTarget{name: expr.Label.Name})
	err := g.scanStmts(expr.Body.Body)
	g.bpStack = g.bpStack[:len(g.bpStack)-1]
	if err != nil {
		return err
	}
	typ, err := g.breakpointType(expr)
	if err != nil {
		return err
	}
	if result != nil {
		*result = typ
	}
	info := g.bps[expr]
	info.result.typ = typ
	info.valued = true
	info.result = g.allocSlot(typ)
	g.bps[expr] = info
	return nil
}

func (g *gen) breakpointType(expr *ast.BreakpointExpression) (valType, error) {
	values, err := g.transferValueTypes(expr.Body, expr.Label.Name)
	if err != nil {
		return valType{}, err
	}
	if expr.Target != nil {
		direct := len(values.open)
		if err := g.nonlocalBreakTypes(expr.Body, expr.Target.Name, &values); err != nil {
			return valType{}, err
		}
		for _, open := range values.open[direct:] {
			if g.hinted {
				if err := g.adoptSiblingType(open, siblingTypes{g.hint}); err != nil {
					return valType{}, err
				}
			}
		}
	}
	if tail := resultExpression(expr.Body); g.openEmptyLiteral(tail) {
		values.open = append(values.open, tail)
	} else if !g.statementTerminates(expr.Body) {
		typ, err := g.blockValueType(expr.Body)
		if err != nil {
			return valType{}, err
		}
		values.add(typ, tail)
	}
	return g.joinTransferred(values)
}

func (g *gen) emitBreakpoint(expr *ast.BreakpointExpression, asValue bool) (valType, error) {
	info, ok := g.bps[expr]
	if !ok || expr == nil || expr.Body == nil {
		return valType{}, g.fail(expr, "breakpoint requires a label")
	}
	if asValue && !info.valued {
		return valType{}, g.fail(expr, "breakpoint used as a value needs a result")
	}
	end := g.fresh("bp")
	base := append([]vinfo(nil), g.a.stack...)
	var frame *breakFrame
	if expr.Target != nil {
		frame = g.enterBreakTarget(expr)
	}
	g.bpStack = append(g.bpStack, bpTarget{
		name:   info.name,
		end:    end,
		valued: asValue && info.valued,
		result: info.result,
		depth:  frame.outerDepth(g), prefix: base,
	})
	terminated := false
	if asValue {
		typ, err := g.emitValueBlock(expr.Body)
		if err != nil {
			g.bpStack = g.bpStack[:len(g.bpStack)-1]
			return valType{}, err
		}
		terminated = typ.kind == kindNever
		if typ.kind != kindNever {
			if err := g.coerce(typ, info.result.typ, expr); err != nil {
				g.bpStack = g.bpStack[:len(g.bpStack)-1]
				return valType{}, err
			}
			g.store(info.result.slot, info.result.typ)
		}
	} else {
		var err error
		if terminated, err = g.emitStmtList(expr.Body.Body); err != nil {
			g.bpStack = g.bpStack[:len(g.bpStack)-1]
			return valType{}, err
		}
	}
	g.bpStack = g.bpStack[:len(g.bpStack)-1]
	if frame != nil {
		g.leaveBreakTarget(frame, info, asValue, terminated, end)
	}
	if info.result.typ.kind == kindNever {
		return valType{kind: kindNever}, nil
	}
	g.a.setStack(base)
	g.a.label(end)
	if !asValue {
		return valType{kind: kindVoid}, nil
	}
	g.load(info.result.slot, info.result.typ)
	return info.result.typ, nil
}

func (g *gen) fail(node ast.Node, format string, args ...any) error {
	err := g.placedFailure(node, format, args)
	if err == nil && lineOf(node).line == 0 {
		err = fmt.Errorf(format, args...) // placeFailure knows where
	}
	if err == nil {
		err = fmt.Errorf("%s:%d: "+format, append([]any{g.failureFile(node), lineOf(node)}, args...)...)
	}
	if key, dynamic := g.evaluationKey(node); dynamic {
		return &evaluationFailure{key: key, message: fmt.Sprintf(format, args...), located: err.Error()}
	}
	return err
}

func (g *gen) emitStmtList(stmts []ast.Statement) (bool, error) {
	g.initializeLocalFunctions(stmts)
	for i, stmt := range stmts {
		leave := g.enterAccessStepProof(stmts, i)
		terminated, err := g.emitStmt(stmt)
		leave()
		if err != nil || terminated {
			return terminated, err
		}
	}
	return false, nil
}

func isPrint(call *ast.FunctionCall) bool {
	id, ok := call.Callee.(*ast.Identifier)
	return ok && id.Name == "print"
}

func isValueStmt(stmt ast.Statement) bool {
	if declaration, ok := stmt.(*ast.AssignmentExpression); ok {
		if _, named := localFunctionDeclaration(declaration); named {
			return false
		}
	}
	if _, ok := stmt.(*ast.MapLiteral); ok {
		return true
	}
	switch n := stmt.(type) {
	case *ast.CharLiteral:
		return true
	case *ast.IteratorLiteral, *ast.LoopExpression, *ast.BreakpointExpression:
		return true
	case *ast.AssignmentExpression, *ast.Identifier, *ast.IntegerLiteral, *ast.FloatLiteral, *ast.BooleanLiteral, *ast.StringLiteral, *ast.StringInterpolation, *ast.NilLiteral, *ast.UnaryExpression, *ast.LambdaExpression, *ast.SpawnExpression, *ast.AwaitExpression, *ast.IfExpression, *ast.BlockExpression, *ast.StructLiteral, *ast.MemberAccessExpression, *ast.ImplicitMemberExpression, *ast.ArrayLiteral, *ast.IndexExpression, *ast.MatchExpression, *ast.RescueExpression, *ast.EnsureExpression, *ast.PropagationExpression, *ast.UnwrapExpression, *ast.OrElseExpression, *ast.TypeCastExpression, *ast.RangeExpression:
		return true
	case *ast.BinaryExpression:
		return arithmetic(n.Operator) || isComparison(n.Operator) || n.Operator == "&&" || n.Operator == "||" || isPipe(n.Operator)
	case *ast.FunctionCall:
		return !isPrint(n)
	default:
		return false
	}
}

func arithmetic(op string) bool {
	switch op {
	case "+", "-", "*", "/", "//", "%", "/%", "^", ".&", ".|", ".^", ".<<", ".>>":
		return true
	default:
		return false
	}
}

func (g *gen) fresh(kind string) string {
	g.labelN++
	return fmt.Sprintf("%s_%d", kind, g.labelN)
}
