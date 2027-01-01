package graal

import "able/interpreter-go/pkg/ast"

// Matching a result by branch. Where the subject of a `match` goes to a sink
// (outcome_sink.go), each alternative tries only the clauses that can take it,
// from its first one on. Which clauses those are is settled ahead of the code.

type matchFlow struct {
	leaves []*matchLeaf
	steps  [][]matchStep // for each live clause, the alternatives that try it
	total  int           // the frame's size outside the match
	locals []vinfo       // the locals outside the match
}

type matchLeaf struct {
	typ   valType
	value binding
	next  string // where the alternative tries its next clause
}

type matchStep struct {
	leaf   *matchLeaf
	always bool // the clause takes every value of the alternative
}

// planFlow lists the alternatives of an operand of type typ. It is nil where
// they cannot be told apart or the operand has no use for a sink.
func (g *gen) planFlow(operand ast.Expression, typ valType) *matchFlow {
	if !mayBranch(operand) || g.inDynamicRealm() || g.directDynamicResult(operand) || typ.kind != kindOption && typ.kind != kindResult {
		return nil
	}
	flow := &matchFlow{}
	var add func(valType) bool
	add = func(typ valType) bool {
		switch {
		case typ.kind == kindOption && typ.elem != nil:
			return add(nilType()) && add(*typ.elem)
		case typ.kind == kindResult && typ.elem != nil:
			return add(errorType()) && add(*typ.elem)
		case typ.kind == kindUnion && g.unionCanFail(typ), typ.kind == kindFieldValue, typ.kind == kindFuture, typ.kind == kindVoid, typ.kind == kindNever:
			return false
		}
		for _, leaf := range flow.leaves {
			if leaf.typ.same(typ) {
				return false
			}
		}
		flow.leaves = append(flow.leaves, &matchLeaf{typ: typ})
		return true
	}
	if !add(typ) {
		return nil
	}
	return flow
}

// planMatchFlow returns nil where the clauses need the subject as one value.
func (g *gen) planMatchFlow(expr *ast.MatchExpression, subject valType) *matchFlow {
	flow := g.planFlow(expr.Subject, subject)
	if flow == nil {
		return nil
	}
	pending := flow.leaves
	for _, clause := range g.liveClauses(expr) {
		var steps []matchStep
		var after []*matchLeaf
		for _, leaf := range pending {
			may, always, ok := g.leafMatches(clause.Pattern, leaf.typ)
			if !ok {
				return nil
			}
			if !may {
				after = append(after, leaf)
				continue
			}
			always = always && clause.Guard == nil
			steps = append(steps, matchStep{leaf: leaf, always: always})
			if !always {
				after = append(after, leaf)
			}
		}
		if clause.Guard != nil && len(steps) > 1 {
			return nil // a guard that fails must know which alternative goes on
		}
		flow.steps = append(flow.steps, steps)
		pending = after
	}
	return flow
}

// leafMatches reports whether pattern may take, and takes, every value of one
// alternative; ok is false for a pattern this cannot tell.
func (g *gen) leafMatches(pattern ast.Pattern, leaf valType) (may, always, ok bool) {
	switch p := pattern.(type) {
	case *ast.WildcardPattern:
		return true, true, true
	case *ast.Identifier:
		bound, binds := g.patBind[p]
		if !binds {
			return true, false, true
		}
		return true, true, g.assignable(leaf, bound.typ)
	case *ast.LiteralPattern:
		_, isNil := p.Literal.(*ast.NilLiteral)
		if isNil || leaf.kind == kindNil {
			return isNil && leaf.kind == kindNil, true, true
		}
		return literalMayMatch(p.Literal, leaf), false, true
	case *ast.TypedPattern:
		typ, err := g.testedType(p.TypeAnnotation)
		if err != nil {
			return false, false, false
		}
		typ = valueType(typ)
		_, _, inner := g.leafMatches(p.Pattern, typ)
		whole := g.catchallPattern(p.Pattern)
		if typ.same(leaf) {
			return true, whole, inner
		}
		if g.distinctPlain(typ, leaf) || p.Tests && leaf.numeric() && !numberAmong(leaf, typ) {
			return false, false, true
		}
		return true, false, inner
	}
	return true, false, true
}

// distinctPlain reports two types no value has both of. An Error may view a
// value of any type that implements it (value_error.go).
func (g *gen) distinctPlain(a, b valType) bool {
	if a.same(errorType()) && valueError(b, g.structs) || b.same(errorType()) && valueError(a, g.structs) {
		return false
	}
	plain := func(t valType) bool {
		switch t.kind {
		case kindNil, kindLong, kindFloat, kindDouble, kindBool, kindString, kindArray, kindWide:
			return true
		}
		return t.kind == kindInterface && t.class == errorClass
	}
	return a.kind != b.kind && plain(a) && plain(b) && !numericPatternWidening(b, a) && !numericPatternWidening(a, b)
}

// emitMatchSubject lowers the subject into its slot, or into flow.
func (g *gen) emitMatchSubject(expr *ast.MatchExpression, subject binding) (*matchFlow, error) {
	flow := g.planMatchFlow(expr, subject.typ)
	if flow == nil {
		got, err := g.emitMatchInput(expr)
		if err != nil {
			return nil, err
		}
		if !got.same(subject.typ) {
			return nil, g.fail(expr.Subject, "match subject type changed")
		}
		g.store(subject.slot, subject.typ)
		return nil, nil
	}
	leave := g.withoutValueContext()
	taken, err := g.enterFlow(flow, expr.Subject, subject.typ)
	leave()
	if err != nil {
		return nil, err
	}
	if !taken {
		g.store(subject.slot, subject.typ)
		return nil, nil
	}
	return flow, nil
}

// enterFlow lowers the operand, of type typ, into the alternatives' slots and
// goes on at each one's next label. It is false when the operand's value is on
// the stack after all.
func (g *gen) enterFlow(flow *matchFlow, operand ast.Expression, typ valType) (bool, error) {
	flow.total, flow.locals = g.totalSlots, append([]vinfo(nil), g.a.locals...)
	slot := max(g.totalSlots, g.nextSlot, len(g.a.locals))
	for _, leaf := range flow.leaves {
		leaf.next = g.fresh("match_leaf")
		leaf.value = binding{slot: slot, typ: leaf.typ}
		if leaf.typ.kind == kindNil {
			continue
		}
		g.a.growLocals(slot + leaf.typ.slots())
		slot += leaf.typ.slots()
		g.a.zeroScratch(leaf.value.slot, leaf.typ.vinfo())
	}
	g.totalSlots = slot
	sink, got, err := g.offerOutcome(operand, func(ast.Expression) (valType, error) { return typ, nil }, func() (valType, error) {
		return g.emitExpr(operand)
	})
	if err != nil {
		return false, err
	}
	if !got.same(typ) {
		return false, g.fail(operand, "match subject type changed")
	}
	if sink == nil {
		g.closeMatchFlow(flow)
		return false, nil
	}
	enter := func(typ valType) error {
		for _, leaf := range flow.leaves {
			if !leaf.typ.same(typ) {
				continue
			}
			if typ.kind == kindNil {
				g.discard(typ)
			} else {
				g.storeRaw(leaf.value.slot, typ)
			}
			g.a.gotoLabel(leaf.next)
			return nil
		}
		return g.fail(operand, "match on a result that has no alternative %s", typ.String())
	}
	stack, err := g.dispatchProduced(sink, got, everyFailure, enter, enter)
	g.a.setStack(stack)
	return true, err
}

// closeMatchFlow gives the alternatives' slots back.
func (g *gen) closeMatchFlow(flow *matchFlow) {
	if flow != nil {
		g.totalSlots = flow.total
		g.a.locals = append([]vinfo(nil), flow.locals...)
	}
}

// emitClauseTest tries one clause; next is where its guard goes on. It
// reports whether any alternative can get there.
func (g *gen) emitClauseTest(flow *matchFlow, index int, clause *ast.MatchClause, subject binding, next string, stack []vinfo) (bool, error) {
	if flow == nil {
		g.renewPatternCells(clause.Pattern)
		if rest, ok := g.clauseSubjects[clause]; ok {
			g.load(subject.slot, subject.typ)
			if err := g.emitResidualBinding(subject.typ, rest.typ); err != nil {
				return true, err
			}
			g.store(rest.slot, rest.typ)
			subject = rest
		}
		return true, g.emitPattern(clause.Pattern, subject, next)
	}
	locals := append([]vinfo(nil), g.a.locals...)
	steps := flow.steps[index]
	body := g.fresh("match_body")
	for i, step := range steps {
		leaf := step.leaf
		g.a.setStack(stack)
		g.a.locals = append([]vinfo(nil), locals...)
		g.a.label(leaf.next)
		leaf.next = g.fresh("match_leaf")
		g.renewPatternCells(clause.Pattern)
		if _, literal := clause.Pattern.(*ast.LiteralPattern); !literal || !step.always {
			if err := g.emitPatternOn(clause.Pattern, leaf.typ, leaf.next, func() { g.loadLeaf(leaf) }); err != nil {
				return true, err
			}
		}
		if len(steps) > 1 {
			g.a.gotoLabel(body)
		}
		if i == len(steps)-1 && len(steps) > 1 {
			g.a.setStack(stack)
			g.a.locals = append([]vinfo(nil), locals...)
			g.a.label(body)
		}
	}
	return len(steps) != 0, nil
}

func (g *gen) loadLeaf(leaf *matchLeaf) {
	if leaf.typ.kind == kindNil {
		g.a.aconstNull()
		g.a.checkcast("java/lang/Object")
		return
	}
	g.load(leaf.value.slot, leaf.typ)
}

// passFailedGuard continues, behind the label a failed guard jumps to, with
// the alternative that the clause took.
func (g *gen) passFailedGuard(flow *matchFlow, index int, clause *ast.MatchClause) {
	if flow != nil && clause.Guard != nil && len(flow.steps[index]) == 1 {
		g.a.gotoLabel(flow.steps[index][0].leaf.next)
	}
}

// emitUnmatched starts the code for a value no clause took.
func (g *gen) emitUnmatched(flow *matchFlow, stack, locals []vinfo) {
	if flow == nil {
		return
	}
	taken := map[*matchLeaf]bool{}
	for _, steps := range flow.steps {
		for _, step := range steps {
			taken[step.leaf] = taken[step.leaf] || step.always
		}
	}
	for _, leaf := range flow.leaves {
		if !taken[leaf] {
			g.a.setStack(stack)
			g.a.locals = append([]vinfo(nil), locals...)
			g.a.label(leaf.next)
		}
	}
	g.a.label(g.fresh("match_none"))
}

// conditionFlow plans `if x: T = operand` by branch.
func (g *gen) conditionFlow(expr *ast.AssignmentExpression, pattern ast.Pattern, subject valType, use destructureUse) *matchFlow {
	typed, simple := pattern.(*ast.TypedPattern)
	if !simple || use != destructureCondition || g.typedWholes[typed] != nil || g.patternAssignments != nil && g.patternAssignments.impossible[pattern] {
		return nil
	}
	if _, named := typed.Pattern.(*ast.Identifier); !named {
		return nil
	}
	flow := g.planFlow(expr.Right, subject)
	if flow == nil {
		return nil
	}
	for _, leaf := range flow.leaves {
		may, always, ok := g.leafMatches(typed, leaf.typ)
		if !ok {
			return nil
		}
		if may {
			flow.steps = append(flow.steps, []matchStep{{leaf: leaf, always: always}})
		}
	}
	return flow
}

// stageCondition binds the pattern for each alternative that may match it and
// sends the others to miss.
func (g *gen) stageCondition(flow *matchFlow, expr *ast.AssignmentExpression, typed *ast.TypedPattern, miss string) error {
	prefix := append([]vinfo(nil), g.a.stack...)
	locals := append([]vinfo(nil), g.a.locals...)
	matched := g.fresh("condition_matched")
	for _, leaf := range flow.leaves {
		g.a.setStack(prefix)
		g.a.locals = append([]vinfo(nil), locals...)
		g.a.label(leaf.next)
		g.initializeTypedAssertion(expr)
		g.initializePatternBindings(expr)
		target := miss
		for _, steps := range flow.steps {
			if steps[0].leaf != leaf {
				continue
			}
			target = matched
			if err := g.emitPatternOn(typed, leaf.typ, miss, func() { g.loadLeaf(leaf) }); err != nil {
				return err
			}
			if stored := g.typedStorePatterns[typed]; stored != nil {
				if err := g.emitPattern(stored, g.patBind[typed.Pattern.(*ast.Identifier)], miss); err != nil {
					return err
				}
			}
		}
		g.a.gotoLabel(target)
	}
	g.closeMatchFlow(flow)
	g.a.setStack(prefix)
	g.a.label(matched)
	return nil
}
