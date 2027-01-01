package graal

import "able/interpreter-go/pkg/ast"

// Results by branch. The consumer of a `?T` or `!T` (`!`, `!!`, `or`, `match`,
// `if x: T = ...`) offers its operand a sink. A producer that knows which
// alternative it yields jumps to that alternative's label with the plain value
// on the stack, so no Outcome is built. The type of an expression whose value
// went to a sink is kindNever: control has left it.

type outcomeSink struct {
	node   ast.Node // the expression the sink is offered to
	want   valType  // the operand's type
	prefix []vinfo  // the operand stack below the value
	locals []vinfo  // what the frames of the labels claim
	leaves []sinkLeaf
	used   bool
}

// resultFlow is the part of a generator that decides where results go.
type resultFlow struct {
	offered   *outcomeSink // see offerSink
	tail      *outcomeSink // the sink offered to the expression being lowered
	expansion *expansion   // set when the body is part of another method
	expanded  bool         // a call in the body was expanded
	// The failure being told from success leaves the function, by `!` or `!!`:
	// a failed operation is an exception to the rule.
	failureLeaves bool
}

type sinkLeaf struct {
	typ    valType
	failed bool
	label  string
}

// newSink describes the consumer of a value of type want at the current
// point, or nil when the value has no alternatives to tell apart.
func (g *gen) newSink(want valType) *outcomeSink {
	if want.kind != kindOption && want.kind != kindResult || want.elem == nil || g.inDynamicRealm() {
		return nil
	}
	return &outcomeSink{want: want, prefix: append([]vinfo(nil), g.a.stack...), locals: append([]vinfo(nil), g.a.locals...)}
}

// mayBranch reports an operand whose producer can use a sink. Only then is
// its type inferred ahead of its code.
func mayBranch(operand ast.Expression) bool {
	switch n := operand.(type) {
	case *ast.FunctionCall, *ast.MatchExpression, *ast.IfExpression, *ast.IndexExpression:
		return true
	case *ast.BlockExpression:
		return len(n.Body) != 0
	}
	return false
}

// offerOutcome offers the consumer's sink to operand while emit lowers it. The
// result is nil when the value is on the stack as usual.
func (g *gen) offerOutcome(operand ast.Expression, infer func(ast.Expression) (valType, error), emit func() (valType, error)) (*outcomeSink, valType, error) {
	if !mayBranch(operand) || g.inDynamicRealm() || g.directDynamicResult(operand) {
		typ, err := emit()
		return nil, typ, err
	}
	var sink *outcomeSink
	if want, err := infer(operand); err == nil {
		sink = g.newSink(want)
	}
	leave := g.offerSink(sink, operand)
	typ, err := emit()
	leave()
	if sink == nil || !sink.used {
		return nil, typ, err
	}
	if err == transferredOperand || err == nil && typ.kind == kindNever {
		return sink, sink.want, nil
	}
	if err == nil {
		err = g.fail(operand, "a result delivered by branch also has a value")
	}
	return nil, typ, err
}

// offerSink makes sink available to the lowering of node alone.
func (g *gen) offerSink(sink *outcomeSink, node ast.Node) func() {
	offered := g.offered
	if sink == nil {
		g.offered = nil
		return func() { g.offered = offered }
	}
	previous := sink.node
	sink.node, g.offered = node, sink
	return func() { sink.node, g.offered = previous, offered }
}

// enterTail makes the sink offered to node the current one. Lowering any
// other expression or statement hides it.
func (g *gen) enterTail(node ast.Node) func() {
	tail, last := g.tail, g.inLastCall
	g.tail, g.inLastCall = nil, node == g.lastCall && node != nil
	if g.offered != nil && g.offered.node == node {
		g.tail = g.offered
	}
	return func() { g.tail, g.inLastCall = tail, last }
}

// offerTail passes the current sink on to the value of block, which has type
// typ and becomes the value of the expression being lowered.
func (g *gen) offerTail(body ast.Expression, typ valType) (*outcomeSink, func()) {
	sink := g.tail
	if sink == nil || !typ.same(sink.want) {
		return nil, func() {}
	}
	node := ast.Node(body)
	if block, ok := body.(*ast.BlockExpression); ok {
		if len(block.Body) == 0 {
			return sink, func() {}
		}
		last := block.Body[len(block.Body)-1]
		if designationRegionOf[last] == nil || designationRegionOf[last] == g.region {
			node = last
		}
	}
	return sink, g.offerSink(sink, node)
}

// deliver sends the value on the stack, of type got, to the alternative of
// want it belongs to.
func (g *gen) deliver(sink *outcomeSink, got, want valType, at ast.Node) error {
	sink.used = true
	if got.kind == kindNever {
		return nil
	}
	if got.kind == kindVoid {
		g.emitUnit()
		got = unitType()
	}
	single := got.kind != kindOption && got.kind != kindResult && got.kind != kindUnion && got.kind != kindFieldValue && got.kind != kindFuture
	if single && want.elem != nil {
		fits := g.outcomeMemberAssignable(got, *want.elem) || at != nil && integerLiteralExpected(got, *want.elem, at)
		switch want.kind {
		case kindOption:
			if got.kind == kindNil {
				return g.deliverLeaf(sink, got, true)
			}
			if fits {
				return g.deliver(sink, got, *want.elem, at)
			}
		case kindResult:
			if isError(got, g.structs) {
				if err := g.emitAsError(got, at); err != nil {
					return err
				}
				g.a.checkcast(errorType().class)
				return g.deliverLeaf(sink, errorType(), true)
			}
			if fits {
				return g.deliver(sink, got, *want.elem, at)
			}
		}
	}
	if err := g.coerce(got, want, at); err != nil {
		if err == transferredOperand {
			return nil
		}
		return err
	}
	return g.dispatchOutcome(want, func(typ valType) error {
		return g.deliverLeaf(sink, typ, false)
	}, func(typ valType) error {
		return g.deliverLeaf(sink, typ, true)
	})
}

func (g *gen) deliverLeaf(sink *outcomeSink, typ valType, failed bool) error {
	g.trimBelow(sink.prefix, typ)
	for _, leaf := range sink.leaves {
		if leaf.failed == failed && leaf.typ.same(typ) && typeKey(leaf.typ) == typeKey(typ) {
			g.a.gotoLabel(leaf.label)
			return nil
		}
	}
	leaf := sinkLeaf{typ: typ, failed: failed, label: g.fresh("outcome_leaf")}
	sink.leaves = append(sink.leaves, leaf)
	g.a.gotoLabel(leaf.label)
	return nil
}

// enterLeaf starts the code of one alternative with its value on the stack.
func (g *gen) enterLeaf(sink *outcomeSink, leaf sinkLeaf) {
	g.a.setStack(append(append([]vinfo(nil), sink.prefix...), leaf.typ.vinfo()))
	g.a.locals = append([]vinfo(nil), sink.locals...)
	g.a.label(leaf.label)
}

// dispatchProduced runs success or failure for each alternative of an operand
// lowered by offerOutcome. It returns the stack below the operand's value.
func (g *gen) dispatchProduced(sink *outcomeSink, typ valType, rule failureRule, success, failure func(valType) error) ([]vinfo, error) {
	if sink == nil {
		prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
		return prefix, g.dispatchAlternatives(typ, rule, g.unionCanFail, success, failure)
	}
	prefix := append([]vinfo(nil), sink.prefix...)
	for _, leaf := range sink.leaves {
		g.enterLeaf(sink, leaf)
		handle := success
		if leaf.failed {
			handle = failure
		}
		if err := handle(leaf.typ); err != nil {
			return prefix, err
		}
	}
	g.a.locals = append([]vinfo(nil), sink.locals...)
	return prefix, nil
}

// watchTail returns a function that reports whether the current sink was used
// since: a transfer earlier in an expanded body may have used it before.
func (g *gen) watchTail() func() bool {
	sink := g.tail
	if sink == nil {
		return func() bool { return false }
	}
	before := sink.used
	sink.used = false
	return func() bool {
		now := sink.used
		sink.used = before || now
		return now
	}
}

func (g *gen) emitIfValue(expr *ast.IfExpression) (valType, error) {
	watched := g.watchTail()
	left, err := g.emitIf(expr, true)
	// A `return` in one branch of an expanded body uses the sink too, while
	// the other branches still have a value.
	delivered := watched() && left
	if err != nil {
		return valType{}, err
	}
	if delivered {
		return valType{kind: kindNever}, nil
	}
	return g.inferType(expr)
}

func (g *gen) emitBlockValue(block *ast.BlockExpression) (valType, error) {
	if g.tail != nil {
		_, leave := g.offerTail(block, g.tail.want)
		defer leave()
	}
	return g.emitValueBlock(block)
}

// dispatchLeaving is dispatchProduced where failure leaves the function.
func (g *gen) dispatchLeaving(sink *outcomeSink, typ valType, rule failureRule, success, failure func(valType) error) ([]vinfo, error) {
	outer := g.failureLeaves
	defer func() { g.failureLeaves = outer }()
	g.failureLeaves = true
	return g.dispatchProduced(sink, typ, rule, success, func(failed valType) error {
		g.failureLeaves = false // it can run code of `ensure`
		defer func() { g.failureLeaves = true }()
		return failure(failed)
	})
}
