package ast

import "slices"

// nilFacts are the variables known not to be nil at a point of a function.
type nilFacts struct {
	known []*nilVariable
	left  bool // control does not reach this point
}

func (f nilFacts) with(v *nilVariable) nilFacts {
	if v == nil || v.foreign || f.left || slices.Contains(f.known, v) {
		return f
	}
	return nilFacts{known: append(slices.Clone(f.known), v)}
}

func (f nilFacts) without(drop func(*nilVariable) bool) nilFacts {
	if !slices.ContainsFunc(f.known, drop) {
		return f
	}
	return nilFacts{known: slices.DeleteFunc(slices.Clone(f.known), drop), left: f.left}
}

// join holds what both ways to a point establish.
func (f nilFacts) join(other nilFacts) nilFacts {
	if f.left {
		return other
	}
	if other.left {
		return f
	}
	return f.without(func(v *nilVariable) bool { return !slices.Contains(other.known, v) })
}

// nilFlow follows control through a function and marks the reads.
type nilFlow struct {
	*nilNames
	loops []nilSpan
}

// afterPart is what still holds once a part that may stop anywhere has run.
func (w *nilFlow) afterPart(part Node, in nilFacts) nilFacts {
	span := w.spans[part]
	return in.without(func(v *nilVariable) bool { return v.assignedIn(span) })
}

// captured is what holds whenever a function made at the moment runs: the
// variables that nothing assigns later, a repetition of a loop included.
func (w *nilFlow) captured(at int, in nilFacts) nilFacts {
	return in.without(func(v *nilVariable) bool {
		if slices.ContainsFunc(v.assigned, func(moment int) bool { return moment > at }) {
			return !v.shared // a shared variable is only reported
		}
		return slices.ContainsFunc(w.loops, func(loop nilSpan) bool { return v.declared <= loop.start && v.assignedIn(loop) })
	})
}

func (w *nilFlow) optional(node Expression, in nilFacts) nilFacts {
	if node == nil {
		return in
	}
	return w.visit(node, in)
}

func (w *nilFlow) visitBlock(block *BlockExpression, in nilFacts) nilFacts {
	if block == nil {
		return in
	}
	return w.visit(block, in)
}

func (w *nilFlow) block(body []Statement, in nilFacts, start int) nilFacts {
	entry := in
	for _, stmt := range body {
		if fn, ok := stmt.(*FunctionDefinition); ok {
			w.visitBlock(fn.Body, w.captured(start, entry)) // callable from the start of the block
			continue
		}
		if w.statements[stmt] {
			held := w.captured(w.spans[stmt].start, in)
			after := w.visit(stmt, held)
			in = nilFacts{known: in.known, left: after.left}.without(func(v *nilVariable) bool { return slices.Contains(held.known, v) })
			for _, v := range after.known {
				in = in.with(v)
			}
			continue
		}
		in = w.visit(stmt, in)
	}
	return in
}

func (w *nilFlow) loop(node Node, in nilFacts, body func(nilFacts)) nilFacts {
	after := w.afterPart(node, in)
	w.loops = append(w.loops, w.spans[node])
	body(after)
	w.loops = w.loops[:len(w.loops)-1]
	return after
}

func (w *nilFlow) closure(node Node, in nilFacts, body func(nilFacts)) nilFacts {
	loops := w.loops
	body(w.captured(w.spans[node].start, in))
	w.loops = loops
	return in
}

func (w *nilFlow) visit(node Node, in nilFacts) nilFacts {
	switch n := node.(type) {
	case nil:
		return in
	case *Identifier:
		n.NilCheck = NilUnchecked
		if v := w.variables[n]; v != nil && slices.Contains(in.known, v) {
			n.NilCheck = NilExcluded
			if v.shared {
				n.NilCheck = NilCheckShared
			}
		}
		return in
	case *MemberAccessExpression:
		return w.optional(n.Object, in)
	case *BlockExpression:
		return w.block(n.Body, in, w.spans[n].start)
	case *FunctionDefinition:
		return w.closure(n, in, func(in nilFacts) { w.visitBlock(n.Body, in) })
	case *LambdaExpression:
		return w.closure(n, in, func(in nilFacts) { w.optional(n.Body, in) })
	case *SpawnExpression:
		return w.closure(n, in, func(in nilFacts) { w.optional(n.Expression, in) })
	case *IteratorLiteral:
		return w.closure(n, in, func(in nilFacts) { w.block(n.Body, in, w.spans[n].start) })
	case *UnaryExpression, *BinaryExpression:
		yes, no := w.condition(n.(Expression), in)
		return yes.join(no)
	case *IfExpression:
		yes, no := w.condition(n.IfCondition, in)
		after := w.visitBlock(n.IfBody, yes)
		for _, clause := range n.ElseIfClauses {
			if clause != nil {
				yes, no = w.condition(clause.Condition, no)
				after = after.join(w.visitBlock(clause.Body, yes))
			}
		}
		return after.join(w.visitBlock(n.ElseBody, no))
	case *WhileLoop:
		return w.loop(n, in, func(in nilFacts) {
			yes, _ := w.condition(n.Condition, in)
			w.visitBlock(n.Body, yes)
		})
	case *ForLoop:
		return w.loop(n, w.optional(n.Iterable, in), func(in nilFacts) { w.visitBlock(n.Body, in) })
	case *LoopExpression:
		return w.loop(n, in, func(in nilFacts) { w.visitBlock(n.Body, in) })
	case *BreakpointExpression:
		w.visitBlock(n.Body, in)
		if n.Body == nil {
			return in
		}
		return w.afterPart(n.Body, in)
	case *MatchExpression:
		in = w.optional(n.Subject, in)
		after := w.clauses(n.Clauses, in, nilFacts{left: true})
		if n.Optional {
			after = after.join(in)
		}
		return after
	case *RescueExpression:
		done := w.optional(n.MonitoredExpression, in)
		return w.clauses(n.Clauses, w.afterPart(n, in), done)
	case *EnsureExpression:
		done := w.optional(n.TryExpression, in)
		after := w.visitBlock(n.EnsureBlock, w.afterPart(n, in))
		if n.EnsureBlock != nil {
			done = w.afterPart(n.EnsureBlock, done)
		}
		done.left = done.left || after.left
		return done
	case *OrElseExpression:
		in = w.optional(n.Expression, in)
		return in.join(w.visitBlock(n.Handler, in))
	case *AssignmentExpression:
		return w.assignment(n, in)
	case *ReturnStatement, *RaiseStatement, *RethrowStatement, *BreakStatement, *ContinueStatement:
		eachChild(node, func(child Node) { in = w.visit(child, in) })
		return nilFacts{left: true}
	}
	eachChild(node, func(child Node) { in = w.visit(child, in) })
	return in
}

func (w *nilFlow) clauses(clauses []*MatchClause, in, after nilFacts) nilFacts {
	for _, clause := range clauses {
		if clause == nil {
			continue
		}
		body := in
		if clause.Guard != nil {
			body, _ = w.condition(clause.Guard, in)
		}
		after = after.join(w.optional(clause.Body, body))
	}
	return after
}

func (w *nilFlow) assignment(n *AssignmentExpression, in nilFacts) nilFacts {
	in = w.optional(n.Right, in)
	switch left := n.Left.(type) {
	case *Identifier, *TypedPattern, *ArrayPattern, *StructPattern:
		if id, ok := left.(*Identifier); ok {
			w.visit(id, in) // `x += 1` reads x
		}
		patternNames(left, func(id *Identifier) {
			in = in.without(func(v *nilVariable) bool { return v == w.variables[id] })
		})
	case nil:
	default:
		in = w.visit(left, in)
	}
	return in
}

// condition returns what holds when the condition is true and when it is false.
func (w *nilFlow) condition(node Expression, in nilFacts) (yes, no nilFacts) {
	switch n := node.(type) {
	case nil:
		return in, in
	case *Identifier:
		w.visit(n, in)
		return in.with(w.variables[n]), in
	case *AssignmentExpression:
		in = w.assignment(n, in)
		target := n.Left
		if typed, ok := target.(*TypedPattern); ok {
			if id, ok := typed.Pattern.(*Identifier); ok {
				return in.with(w.variables[id]), in
			}
		}
		if id, ok := target.(*Identifier); ok {
			return in.with(w.variables[id]), in
		}
		return in, in
	case *UnaryExpression:
		if n.Operator == UnaryOperatorNot {
			yes, no = w.condition(n.Operand, in)
			return no, yes
		}
		in = w.optional(n.Operand, in)
		return in, in
	case *BinaryExpression:
		switch n.Operator {
		case "&&":
			yes, no = w.condition(n.Left, in)
			both, rightNo := w.condition(n.Right, yes)
			return both, no.join(rightNo)
		case "||":
			yes, no = w.condition(n.Left, in)
			rightYes, neither := w.condition(n.Right, no)
			return yes.join(rightYes), neither
		}
		in = w.optional(n.Right, w.optional(n.Left, in))
		if id := comparedWithNil(n); id != nil {
			held := in.with(w.variables[id])
			if n.Operator == "==" {
				return in, held
			}
			return held, in
		}
		return in, in
	}
	in = w.visit(node, in)
	return in, in
}
