package graal

import "able/interpreter-go/pkg/ast"

type finiteCallableState struct {
	values map[string]*finiteCallableValue
	writes map[*ast.AssignmentExpression]finiteCallableWrite
	calls  map[*ast.FunctionCall]*finiteCallableCall
}

type finiteCallableValue struct {
	typ     valType
	tag     binding
	targets []*genericLambdaPlan
	refs    []ast.Expression
	writes  []*ast.AssignmentExpression
	calls   []*ast.FunctionCall
	valid   bool
}

type finiteCallableWrite struct {
	value *finiteCallableValue
	tag   int
}

type finiteCallableCall struct {
	value   *finiteCallableValue
	sigs    []*fnSig
	actuals []*fnSig
	args    []binding
}

// Callable identity can be replaced by a private tag only when every write is
// a pure, stateless declaration reference and every read is an immediate call.
// Capture analysis has already run; captured/undefined cells remain objects.
func (g *gen) planFiniteCallables() {
	g.finiteCallables = nil
	if g.fn == nil || g.fn.fn == nil || g.fn.fn.Body == nil || g.fn.inferReturn || g.returnInference != nil || len(g.dynNames) != 0 {
		return
	}
	body := g.fn.fn.Body
	unsafe := false
	ast.Walk(body, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.OrElseExpression, *ast.RescueExpression, *ast.EnsureExpression, *ast.MatchExpression:
			unsafe = true // These scopes can emit separately resolved trees.
		case *ast.BinaryExpression:
			unsafe = unsafe || n.Operator == "|>" || n.Operator == "|>>"
		case *ast.Identifier:
			unsafe = unsafe || n.Name == "eval"
		}
		return !unsafe
	})
	if unsafe {
		return
	}
	discarded := map[*ast.AssignmentExpression]bool{}
	finiteDiscardedWrites(body, g.fn.ret.kind != kindVoid, discarded)
	state := &finiteCallableState{values: map[string]*finiteCallableValue{}, writes: map[*ast.AssignmentExpression]finiteCallableWrite{}, calls: map[*ast.FunctionCall]*finiteCallableCall{}}
	var order []string
	ast.Walk(body, func(node ast.Node) bool {
		assignment, ok := node.(*ast.AssignmentExpression)
		if !ok || assignment.Operator != ast.AssignmentDeclare || !discarded[assignment] {
			return true
		}
		id, ok := assignment.Left.(*ast.Identifier)
		if !ok || state.values[id.Name] != nil {
			return true
		}
		bound, exists := g.lookupBinding(id.Name)
		_, boxed := g.boxed[bound.slot]
		if exists && bound.slot >= g.paramSlots && !boxed && bound.typ.kind == kindPolyFunc {
			state.values[id.Name] = &finiteCallableValue{typ: bound.typ, valid: true}
			order = append(order, id.Name)
		}
		return true
	})
	if len(order) == 0 {
		return
	}
	walkScalarArrayAST(body, nil, false, func(node, parent ast.Node, barrier bool) {
		id, ok := node.(*ast.Identifier)
		if !ok {
			return
		}
		value := state.values[id.Name]
		if value == nil || !value.valid {
			return
		}
		if barrier {
			value.valid = false
			return
		}
		switch use := parent.(type) {
		case *ast.AssignmentExpression:
			if use.Left == id && discarded[use] && (use.Operator == ast.AssignmentDeclare || use.Operator == ast.AssignmentAssign) {
				value.writes = append(value.writes, use)
				return
			}
		case *ast.FunctionCall:
			if use.Callee == id && g.partials[use] == nil {
				value.calls = append(value.calls, use)
				return
			}
		}
		value.valid = false
	})
	for _, name := range order {
		value := state.values[name]
		if !value.valid || len(value.calls) == 0 || !g.prepareFiniteCallable(name, value, state) {
			delete(state.values, name)
		}
	}
	if len(state.values) > 0 {
		g.finiteCallables = state
	}
}

// Only assignments emitted as statements may discard the actual function
// value. In particular a block's observed tail and a returned assignment keep
// the ordinary object representation and RHS result.
func finiteDiscardedWrites(node ast.Node, observed bool, writes map[*ast.AssignmentExpression]bool) {
	switch n := node.(type) {
	case *ast.BlockExpression:
		for index, stmt := range n.Body {
			finiteDiscardedWrites(stmt, observed && index == len(n.Body)-1, writes)
		}
	case *ast.IfExpression:
		finiteDiscardedWrites(n.IfBody, observed, writes)
		for _, clause := range n.ElseIfClauses {
			finiteDiscardedWrites(clause.Body, observed, writes)
		}
		if n.ElseBody != nil {
			finiteDiscardedWrites(n.ElseBody, observed, writes)
		}
	case *ast.AssignmentExpression:
		if !observed {
			writes[n] = true
		}
	}
}
