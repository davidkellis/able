package graal

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// Range expressions (spec 8.2.5) and the loops over them. A range value is one
// of the kernel's range structs; a `for` loop over a range expression makes
// none, and one over a range value reads its fields once.

type rangeState struct {
	rangeParts map[*ast.RangeExpression]rangeParts
	rangeCalls map[*ast.FunctionCall]*ast.RangeExpression
}

type rangeParts struct {
	start binding
	end   binding
	elem  valType
	last  binding // of a range of characters: its end, when end is that of a part
}

// rangeStep is the step a range expression starts with.
func rangeStep(expr *ast.RangeExpression) int64 {
	if expr.Descending {
		return -1
	}
	return 1
}

// rangeCall is the range that a call `a.up_to(b)` or `a.down_to(b)` of an
// integer or a char denotes, or nil.
func (g *gen) rangeCall(expr ast.Expression) *ast.RangeExpression {
	call, ok := expr.(*ast.FunctionCall)
	if !ok || ast.RangeCallMember(call) == nil {
		return nil
	}
	if known, ok := g.rangeCalls[call]; ok {
		return known
	}
	ranged := ast.RangeCall(call)
	if ranged == nil {
		return nil
	}
	receiver, err := g.inferType(ranged.Start)
	if err != nil || !receiver.integer() && !receiver.character {
		return nil
	}
	if g.rangeCalls != nil {
		g.rangeCalls[call] = ranged
	}
	return ranged
}

func (g *gen) noteRange(expr *ast.RangeExpression) error {
	if expr == nil {
		return g.fail(nil, "range is missing")
	}
	context, adopts := g.rangeLiteralContext(expr)
	if known, ok := g.rangeParts[expr]; ok && (!adopts || known.elem.same(context)) {
		return nil // Inference without a context may have come first, or come later.
	}
	// `x: i64 := (0..n).map(..).sum()` expects i64 of the sum, not the bounds.
	defer g.withoutValueContext()()
	start, err := g.inferType(expr.Start)
	if err != nil {
		return err
	}
	end, err := g.inferType(expr.End)
	if err != nil {
		return err
	}
	if start.character && end.character {
		g.rangeParts[expr] = rangeParts{start: g.allocSlot(longType()), end: g.allocSlot(longType()), elem: charType(), last: g.allocSlot(longType())}
		return nil
	}
	if !start.integer() || !end.integer() {
		return g.fail(expr, "both ends of a range must be integers, or both chars")
	}
	// A literal bound adopts the type of the other one (spec 6.1.1).
	switch startLiteral, endLiteral := literalRangeBounds(expr); {
	case startLiteral && !endLiteral:
		start = end
	case endLiteral && !startLiteral:
		end = start
	}
	// Bounds of two integer types are promoted as the operands of `+`.
	elem := integerPromotion(start, end)
	if adopts {
		elem = context
	}
	if elem.bits() > 128 {
		return g.fail(expr, "range has no element type for bounds of types %s and %s; cast a bound with `as`", start.integerName(), end.integerName())
	}
	carrier := longType()
	if elem.kind == kindWide {
		carrier = elem
	}
	g.rangeParts[expr] = rangeParts{start: g.allocSlot(carrier), end: g.allocSlot(carrier), elem: elem}
	return nil
}

// rangeLiteralContext is the element type that an expected `Range T`, also as
// the only range of an option, result or union, gives a range whose bounds are
// both unsuffixed literals (spec 6.1.1).
func (g *gen) rangeLiteralContext(expr *ast.RangeExpression) (valType, bool) {
	if start, end := literalRangeBounds(expr); !g.hinted || !start || !end {
		return valType{}, false
	}
	return expectedRangeElement(g.hint)
}

func expectedRangeElement(want valType) (valType, bool) {
	var found valType
	for _, member := range patternAlternatives(want) {
		if elem, ok := rangeArgument(member); ok && elem.integer() {
			if found.integer() {
				return valType{}, false
			}
			found = elem
		}
	}
	return found, found.integer()
}

// literalRange reports a range that takes the element type its context gives.
func literalRange(expr ast.Expression) bool {
	ranged, ok := expr.(*ast.RangeExpression)
	if call, isCall := expr.(*ast.FunctionCall); isCall {
		ranged = ast.RangeCall(call)
		ok = ranged != nil
	}
	if !ok {
		return false
	}
	start, end := literalRangeBounds(ranged)
	return start && end
}

func literalRangeBounds(expr *ast.RangeExpression) (start, end bool) {
	return typechecker.UntypedNumericExpression(expr.Start), typechecker.UntypedNumericExpression(expr.End)
}

// emitRangeBound emits a bound of a range whose elements are elem; one that
// adopts that type is emitted in its context.
func (g *gen) emitRangeBound(bound ast.Expression, adopts bool, elem valType) (valType, error) {
	if !adopts {
		return g.emitExpr(bound)
	}
	previous, hinted := g.hint, g.hinted
	g.hint, g.hinted = elem, true
	defer func() { g.hint, g.hinted = previous, hinted }()
	return g.emitExpr(bound)
}

func (g *gen) emitRange(expr *ast.RangeExpression) (valType, error) {
	parts, ok := g.rangeParts[expr]
	if !ok {
		return valType{}, g.fail(expr, "range was not scanned")
	}
	typ, err := g.rangeValueType(expr)
	if err != nil {
		return valType{}, err
	}
	if err := g.emitRangeBounds(expr, parts); err != nil {
		return valType{}, err
	}
	carrier := parts.start.typ
	g.a.newObject(typ.class)
	g.a.dup()
	g.a.invoke(0xb7, typ.class, "<init>", "()V", true)
	for _, field := range g.layoutByClass(typ.class).fields {
		g.a.dup()
		switch field.name {
		case "start":
			g.load(parts.start.slot, carrier)
		case "end":
			g.load(parts.end.slot, carrier)
		case "inclusive":
			g.a.iconst(boolInt(expr.Inclusive))
		case "step":
			g.a.lconst(rangeStep(expr))
		default:
			return valType{}, g.fail(expr, "kernel Range field %s is not lowered", field.name)
		}
		g.putStructField(typ.class, field.name, field.typ)
	}
	return typ, nil
}

// emitRangeBounds evaluates the bounds of a range into their slots.
func (g *gen) emitRangeBounds(expr *ast.RangeExpression, parts rangeParts) error {
	defer g.withoutValueContext()()
	if parts.elem.kind == kindWide {
		return g.emitWideRangeBounds(expr, parts)
	}
	startLiteral, endLiteral := literalRangeBounds(expr)
	start, err := g.emitRangeBound(expr.Start, startLiteral, parts.elem)
	if err != nil {
		return err
	}
	if start.kind != kindLong {
		return g.fail(expr.Start, "range endpoints must be i64")
	}
	g.store(parts.start.slot, longType())
	end, err := g.emitRangeBound(expr.End, endLiteral, parts.elem)
	if err != nil {
		return err
	}
	if end.kind != kindLong {
		return g.fail(expr.End, "range endpoints must be i64")
	}
	g.store(parts.end.slot, longType())
	return nil
}

// loopRange is the range expression a loop runs over, or nil.
func (g *gen) loopRange(iterable ast.Expression) *ast.RangeExpression {
	if expr, ok := iterable.(*ast.RangeExpression); ok {
		return expr
	}
	return g.rangeCall(iterable)
}

// scanRangeExpressionFor plans a loop over a range expression, which runs in
// the slots of the bounds.
func (g *gen) scanRangeExpressionFor(loop *ast.ForLoop, ranged *ast.RangeExpression) error {
	if err := g.scanExpr(ranged); err != nil {
		return err
	}
	parts := g.rangeParts[ranged]
	if parts.elem.kind == kindWide {
		typ, err := g.rangeValueType(ranged)
		if err != nil {
			return err
		}
		return g.scanProtocolFor(loop, typ)
	}
	return g.scanForBody(loop, forState{ranged: ranged, current: parts.start, limit: parts.end}, parts.elem)
}

// emitRangeExpressionFor loops over `a..b`, `a...b`, `a.up_to(b)` or
// `a.down_to(b)`, whose direction is known here. An inclusive loop tests before
// it steps, so it can end at its type's largest or smallest value.
func (g *gen) emitRangeExpressionFor(state forState, body *ast.BlockExpression) error {
	parts := g.rangeParts[state.ranged]
	if err := g.emitRangeBounds(state.ranged, parts); err != nil {
		return err
	}
	if parts.elem.character && !belowSurrogates(state.ranged) {
		return g.emitCharRangeFor(state, body)
	}
	head, cont, end := g.fresh("rhead"), g.fresh("rcont"), g.fresh("rend")
	past, reached := byte(0x9d), byte(0x9c) // ifgt, ifge
	if state.ranged.Descending {
		past, reached = 0x9b, 0x9e // iflt, ifle
	}
	if state.ranged.Inclusive {
		g.compareRange(state, parts.elem)
		g.a.ifBranch(past, end)
	}
	g.a.label(head)
	if !state.ranged.Inclusive {
		g.compareRange(state, parts.elem)
		g.a.ifBranch(reached, end)
	}
	if err := g.emitRangeForBody(state, parts.elem, body, cont, end); err != nil {
		return err
	}
	if state.ranged.Inclusive {
		g.compareRange(state, parts.elem)
		g.a.ifBranch(reached, end)
	}
	g.load(state.current.slot, longType())
	g.a.lconst(rangeStep(state.ranged))
	g.a.ladd()
	g.store(state.current.slot, longType())
	g.a.gotoLabel(head)
	g.a.setStack(state.prefix)
	g.a.label(end)
	return nil
}

// emitRangeFor loops over the range value in state.iter. It finds the last
// element first and stops on it, whatever the direction and the step are.
func (g *gen) emitRangeFor(state forState, body *ast.BlockExpression) error {
	elem, _ := rangeElement(state.iter.typ)
	for _, field := range []struct {
		name string
		into binding
	}{{"start", state.current}, {"end", state.limit}, {"inclusive", state.incl}, {"step", state.step}} {
		g.load(state.iter.slot, state.iter.typ)
		if err := g.getRangeField(state.iter.typ, field.name); err != nil {
			return err
		}
		g.store(field.into.slot, field.into.typ)
	}
	if state.places = elem.character; state.places {
		g.toCharPlace(state.current)
		g.toCharPlace(state.limit)
	}
	arguments := func() {
		g.load(state.current.slot, longType())
		g.load(state.limit.slot, longType())
		g.load(state.incl.slot, boolType())
		g.load(state.step.slot, longType())
	}
	head, cont, end := g.fresh("rhead"), g.fresh("rcont"), g.fresh("rend")
	arguments()
	g.a.iconst(boolInt(elem.unsigned))
	g.a.invoke(0xb8, "able/prog/Numerics", "rangeEmpty", "(JJZJZ)Z", false)
	g.a.ifBranch(0x9a, end)
	arguments()
	g.a.invoke(0xb8, "able/prog/Numerics", "rangeLast", "(JJZJ)J", false)
	g.store(state.limit.slot, longType())
	g.a.label(head)
	if err := g.emitRangeForBody(state, elem, body, cont, end); err != nil {
		return err
	}
	g.load(state.current.slot, longType())
	g.load(state.limit.slot, longType())
	g.a.lcmp()
	g.a.ifBranch(0x99, end)
	g.load(state.current.slot, longType())
	g.load(state.step.slot, longType())
	g.a.ladd()
	g.store(state.current.slot, longType())
	g.a.gotoLabel(head)
	g.a.setStack(state.prefix)
	g.a.label(end)
	return nil
}

// emitCharRangeFor is emitRangeExpressionFor for characters. Surrogates are
// none (spec 8.2.5): a range across them runs as two loops over code points, so
// that the elements cost what numbers cost.
func (g *gen) emitCharRangeFor(state forState, body *ast.BlockExpression) error {
	parts := g.rangeParts[state.ranged]
	descending := boolInt(state.ranged.Descending)
	head, cont, part, end := g.fresh("rhead"), g.fresh("rcont"), g.fresh("rpart"), g.fresh("rend")
	past, reached := byte(0x9d), byte(0x9c) // ifgt, ifge
	if state.ranged.Descending {
		past, reached = 0x9b, 0x9e // iflt, ifle
	}
	if !state.ranged.Inclusive {
		past = reached
	}
	g.compareRange(state, parts.elem)
	g.a.ifBranch(past, end)
	g.load(state.limit.slot, longType())
	if !state.ranged.Inclusive {
		g.a.invoke(0xb8, "able/prog/Numerics", "charBefore", "(J)J", false)
	}
	g.store(parts.last.slot, longType())
	g.load(state.current.slot, longType())
	g.load(parts.last.slot, longType())
	g.a.iconst(descending)
	g.a.invoke(0xb8, "able/prog/Numerics", "charPartEnd", "(JJZ)J", false)
	g.store(state.limit.slot, longType())
	g.a.label(head)
	if err := g.emitRangeForBody(state, parts.elem, body, cont, end); err != nil {
		return err
	}
	g.compareRange(state, parts.elem)
	g.a.ifBranch(reached, part)
	g.load(state.current.slot, longType())
	g.a.lconst(rangeStep(state.ranged))
	g.a.ladd()
	g.store(state.current.slot, longType())
	g.a.gotoLabel(head)
	g.a.setStack(state.prefix)
	g.a.label(part)
	g.load(state.limit.slot, longType())
	g.load(parts.last.slot, longType())
	g.a.lcmp()
	g.a.ifBranch(0x99, end)
	g.a.lconst(charPartStart(state.ranged.Descending))
	g.store(state.current.slot, longType())
	g.load(parts.last.slot, longType())
	g.store(state.limit.slot, longType())
	g.a.gotoLabel(head)
	g.a.setStack(state.prefix)
	g.a.label(end)
	return nil
}

// charPartStart is the first character behind the surrogates.
func charPartStart(descending bool) int64 {
	if descending {
		return 0xD7FF
	}
	return 0xE000
}

// A loop over a range value counts the places of characters among all
// characters, which leave out the surrogates.
func (g *gen) toCharPlace(slot binding) {
	g.load(slot.slot, longType())
	g.a.invoke(0xb8, "able/prog/Numerics", "charPlace", "(J)J", false)
	g.store(slot.slot, longType())
}

func belowSurrogates(expr *ast.RangeExpression) bool {
	for _, bound := range []ast.Expression{expr.Start, expr.End} {
		if literal, ok := bound.(*ast.CharLiteral); !ok || len(literal.Value) == 0 || []rune(literal.Value)[0] >= 0xD800 {
			return false
		}
	}
	return true
}

// getRangeField reads a field of the range on the stack, integers as longs.
func (g *gen) getRangeField(typ valType, name string) error {
	field, err := g.memberField(g.layoutByClass(typ.class), ast.ID(name))
	if err == nil {
		g.getStructField(typ.class, name, field.typ)
	}
	return err
}

func (g *gen) emitRangeForBody(state forState, elem valType, body *ast.BlockExpression, cont, end string) error {
	g.load(state.current.slot, longType())
	if state.places {
		g.a.invoke(0xb8, "able/prog/Numerics", "charAt", "(J)J", false)
	}
	g.storeForElement(state, elem)
	g.beginForLoop(state, cont, end)
	_, err := g.emitForBody(state, body)
	g.endLoop()
	g.a.setStack(state.prefix)
	g.a.label(cont)
	return err
}

func (g *gen) compareRange(state forState, elem valType) {
	g.load(state.current.slot, longType())
	g.load(state.limit.slot, longType())
	if elem.unsigned && elem.bits() == 64 {
		g.a.invoke(0xb8, "java/lang/Long", "compareUnsigned", "(JJ)I", false)
	} else {
		g.a.lcmp() // smaller unsigned types are nonnegative longs
	}
}
