package graal

import "able/interpreter-go/pkg/ast"

// Self tail calls (spec 7.4.6). A call of the function itself that is its last
// step evaluates the arguments, stores them in the parameters and jumps to the
// start of the body. markTailCalls finds the places by syntax and makes each a
// `return`; the lowering of such a `return` jumps if the call's target turns
// out to be the very method being compiled.

// markTailCalls marks the last steps of a function's body, and of its returns,
// that call its name.
func markTailCalls(name *ast.Identifier, result ast.TypeExpression, body *ast.BlockExpression) {
	if name == nil || body == nil {
		return
	}
	simple, _ := result.(*ast.SimpleTypeExpression)
	m := &tailMarker{name: name.Name, void: simple != nil && simple.Name != nil && simple.Name.Name == "void"}
	m.returns(body)
	m.block(body)
}

type tailMarker struct {
	name string
	void bool
}

// returns marks the `return` statements outside nested functions and outside
// blocks whose cleanup or handler still has to run.
func (m *tailMarker) returns(body *ast.BlockExpression) {
	ast.Walk(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.LambdaExpression, *ast.FunctionDefinition, *ast.IteratorLiteral, *ast.SpawnExpression,
			*ast.EnsureExpression, *ast.RescueExpression:
			return false
		case *ast.BlockExpression:
			for i := 1; m.void && i < len(n.Body); i++ {
				end, returns := n.Body[i].(*ast.ReturnStatement)
				if call, ok := n.Body[i-1].(ast.Expression); ok && returns && end.Argument == nil && m.calls(call) {
					n.Body = append(n.Body[:i-1:i-1], m.jump(call))
				}
			}
		case *ast.ReturnStatement:
			if n.Argument != nil && !n.TailCall {
				if m.calls(n.Argument) {
					n.TailCall = true
				} else {
					n.Argument = m.value(n.Argument)
				}
			}
		}
		return true
	})
}

func (m *tailMarker) block(block *ast.BlockExpression) {
	if block == nil || len(block.Body) == 0 {
		return
	}
	last := len(block.Body) - 1
	if expr, ok := block.Body[last].(ast.Expression); ok {
		if m.calls(expr) {
			block.Body[last] = m.jump(expr)
		} else {
			m.value(expr)
		}
	}
}

// value marks the last steps within an expression in last position, and gives
// what replaces it.
func (m *tailMarker) value(expr ast.Expression) ast.Expression {
	if m.calls(expr) {
		block := ast.NewBlockExpression([]ast.Statement{m.jump(expr)})
		ast.SetSpan(block, expr.Span())
		return block
	}
	switch n := expr.(type) {
	case *ast.BlockExpression:
		m.block(n)
	case *ast.IfExpression:
		m.block(n.IfBody)
		for _, clause := range n.ElseIfClauses {
			m.block(clause.Body)
		}
		m.block(n.ElseBody)
	case *ast.MatchExpression:
		for _, clause := range n.Clauses {
			if clause != nil && clause.Body != nil {
				clause.Body = m.value(clause.Body)
			}
		}
	case *ast.OrElseExpression:
		m.block(n.Handler)
	case *ast.BinaryExpression:
		if (n.Operator == "&&" || n.Operator == "||") && n.Right != nil {
			n.Right = m.value(n.Right)
		}
	}
	return expr
}

func (m *tailMarker) jump(call ast.Expression) ast.Statement {
	statement := ast.NewReturnStatement(call)
	statement.TailCall = true
	ast.SetSpan(statement, call.Span())
	return statement
}

// calls reports a call by the function's own name.
func (m *tailMarker) calls(expr ast.Expression) bool {
	callee := expr
	switch n := expr.(type) {
	case *ast.FunctionCall:
		if ast.ContainsPlaceholder(n) {
			return false
		}
		callee = n.Callee
	case *ast.BinaryExpression:
		if !isPipe(n.Operator) || ast.ContainsPlaceholder(n) {
			return false
		}
		if callee = n.Right; callee != nil {
			if call, ok := callee.(*ast.FunctionCall); ok {
				callee = call.Callee
			}
		}
	default:
		return false
	}
	switch n := callee.(type) {
	case *ast.Identifier:
		return n.Name == m.name
	case *ast.ImplicitMemberExpression:
		return n.Member != nil && n.Member.Name == m.name
	case *ast.MemberAccessExpression:
		id, ok := n.Member.(*ast.Identifier)
		return ok && !n.Safe && id.Name == m.name
	}
	return false
}

// tailCalls is the part of a generator that turns self tail calls into jumps.
type tailCalls struct {
	head       string   // the label at which the body starts
	lastCall   ast.Node // the call in last position that is to be lowered next
	inLastCall bool     // it is being lowered now, its arguments are not
}

func hasTailCall(body *ast.BlockExpression) bool {
	found := false
	ast.Walk(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.LambdaExpression, *ast.SpawnExpression, *ast.FunctionDefinition:
			return false
		case *ast.ReturnStatement:
			found = found || n.TailCall
		}
		return !found
	})
	return found
}

// beginRounds starts the part of the body that a self tail call repeats: it
// includes the first values of the locals, so each round has variables of its
// own that closures of an earlier round do not see.
func (g *gen) beginRounds() {
	if g.fn.fn == nil || g.fn.formatting != nil || g.fn.nextRound == nil && !hasTailCall(g.fn.fn.Body) {
		return
	}
	g.head = g.fresh("round")
	g.a.label(g.head)
}

// offerJump lets the lowering of call, the operand of a marked return, jump.
func (g *gen) offerJump(call ast.Node) func() {
	previous := g.lastCall
	g.lastCall = call
	return func() { g.lastCall = previous }
}

// repeated is the function whose rounds this method runs: its own, or the one
// it is a piece of (split_rounds.go).
func (g *gen) repeated() *fnSig {
	if g.fn.nextRound != nil {
		return g.fn.nextRound.owner
	}
	return g.fn
}

// repeatsSelf reports that the call being lowered is a last step and calls the
// function being compiled.
func (g *gen) repeatsSelf(sig *fnSig) bool {
	own := g.repeated()
	return g.inLastCall && g.head != "" && g.expansion == nil && len(g.ensureStack) == 0 &&
		sig.jvm == own.jvm && sig.desc == own.desc && sig.home == own.home
}

// repeatLocal lowers a call of the local function sig if it repeats it.
func (g *gen) repeatLocal(sig *fnSig, call *ast.FunctionCall) (bool, error) {
	id, ok := call.Callee.(*ast.Identifier)
	if !ok || sig.localName == "" || sig.localName != id.Name || !g.repeatsSelf(sig) ||
		len(completeCallArguments(sig.params, call.Arguments)) != len(sig.params) {
		return false, nil
	}
	if err := g.emitCallArguments(sig, call); err != nil {
		return false, err
	}
	return true, g.repeat(sig.params)
}

// repeat starts the next round with the arguments on the stack.
func (g *gen) repeat(params []valType) error {
	if round := g.fn.nextRound; round != nil && g.fn.jvm != round.owner.jvm {
		return g.leaveRound(round)
	}
	slot := g.paramSlots
	for i := len(params) - 1; i >= 0; i-- {
		slot -= params[i].slots()
		g.storeRaw(slot, params[i])
	}
	g.trimOperandStack(nil)
	g.a.gotoLabel(g.head)
	return nil
}
