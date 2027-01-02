package clr

import (
	"slices"
	"strconv"
)

// A loop from 0 to 9 over an array tests in every round whether the array has
// the index. That all rounds will find theirs can be asked once, before the
// loop: is the array's size at least 9? HotSpot does that; RyuJIT does it for
// arrays of .NET only. So such a loop is written twice. The first copy runs if
// the sizes suffice, and tests no index that the question covers; the second
// is the loop as it was, for its errors and for sizes that do not suffice.
//
// The question is about the views of the loop (views.go), taken before it: the
// storage that the loop uses is the one whose size was asked for, whatever
// other tasks do meanwhile.

// opTwice is a pseudo-instruction in front of the first copy: it jumps to the
// second unless the sizes suffice.
const opTwice = 0xfd

const (
	twiceSize   = 800     // instructions of a loop that may be written twice
	onceSize    = 1000    // and of one whose rounds are written out
	mostBound   = 1 << 20 // a constant size that is worth asking for
	mostAsked   = 12      // questions in front of a loop
	enoughTwice = 3       // loops of a method written twice, at most, for each 1,000 instructions, and as many more
)

// room is a question: has a view at least n items, or n more than a variable
// says? Without a view: is the variable at least 0?
type room struct {
	view *view
	n    int64
	slot int // -1: n alone
}

// rooms finds for a loop which sizes make tests in it superfluous, and with
// use takes those out of the plan. It counts them, eight times in each loop
// further inside.
func (pl *plan) rooms(b *Body, s *spans, l *Loop, use bool) (rooms []room, tests int) {
	code := b.Method.Code
	weight := func(i int) int { return 1 << (3 * min(b.Flow.Blocks[i].Loop.Depth, 6)) }
	add := func(asked ...room) bool {
		if len(rooms)+len(asked) > mostAsked {
			return false
		}
	next:
		for _, r := range asked {
			for i, have := range rooms {
				if have.view == r.view && have.slot == r.slot {
					rooms[i].n = max(have.n, r.n)
					continue next
				}
			}
			rooms = append(rooms, r)
		}
		return true
	}
	covered := func(w *view, index *Value, block int) bool {
		if !w.fixed || !w.loop.Blocks[l.Header] {
			return false
		}
		at, ok := s.at(index, block)
		if !ok || at.none() {
			return false
		}
		if at.lo >= 0 && at.hi < mostBound {
			return add(room{w, at.hi + 1, -1})
		}
		index = s.base(index)
		var start int // a variable that is not more than the index
		var most room
		if b.Values.outsideOf(l, index) {
			start = b.Values.place(l.Header, index)
			most = room{w, 1, start}
		} else {
			start, most = b.starts(s, l, index), b.below(s, l, index, block)
			most.view = w
		}
		switch {
		case most.slot < 0 || at.lo < 0 && start < 0:
			return false
		case at.lo < 0:
			return add(most, room{nil, 0, start})
		}
		return add(most)
	}
	for i := range b.Flow.Blocks {
		if !l.Blocks[i] {
			continue
		}
		block := b.Flow.Blocks[i]
		for k := block.Start; k < block.End; k++ {
			w := pl.at[k]
			if w == nil || pl.inside[k] {
				continue
			}
			switch code[k].Ref.Name {
			case "read_slot", "write_slot", "get", "set":
				if covered(w, b.Values.Takes[k][1], i) {
					tests += weight(i)
					if use {
						pl.inside[k] = true
					}
				}
			}
		}
		k := block.End - 1
		if _, known := pl.known[k]; known {
			continue
		}
		if w, index, inside, _ := pl.looksInside(b, k); w != nil && covered(w, index, i) {
			tests += weight(i)
			if use {
				pl.known[k] = inside == b.Flow.Of[code[k].Target]
			}
		}
	}
	return rooms, tests
}

// starts finds the variable with the first value of an index that only grows in
// a loop, or -1.
func (b *Body) starts(s *spans, l *Loop, index *Value) int {
	if !index.choice() || index.Block != l.Header {
		return -1
	}
	for _, w := range index.Ways {
		v := s.base(w.Value)
		if !l.Blocks[w.From] || v == index {
			continue
		}
		x, n := s.more(v)
		if x != index || n < 0 {
			return -1
		}
	}
	return index.Slot
}

// more takes an addition of a constant, or a subtraction, apart that raises an error when its
// result does not fit.
func (s *spans) more(v *Value) (x *Value, n int64) {
	if v.Insn < 0 {
		return nil, 0
	}
	in, takes := &s.b.Method.Code[v.Insn], s.b.Values.Takes[v.Insn]
	op, _, ok := exactOperation(in)
	if !ok || op == "mul" || len(takes) < 2 {
		return nil, 0
	}
	if len(takes) > 2 { // an unsigned sum may look like a number below 0
		if unsigned, ok := s.known(takes[3]); !ok || unsigned != (span{}) {
			return nil, 0
		}
	}
	for i := range 2 {
		c, ok := s.known(takes[i])
		if !ok || c.lo != c.hi || c.lo <= -mostBound || c.lo >= mostBound {
			continue
		}
		switch {
		case op == "add":
			return s.base(takes[1-i]), c.lo
		case i == 1:
			return s.base(takes[0]), -c.lo
		}
	}
	return nil, 0
}

// below finds a variable, and how much more, of which the way to a block says
// that the index is less, and that the loop does not change.
func (b *Body) below(s *spans, l *Loop, index *Value, block int) room {
	for i := block; i != l.Header; i = b.Flow.Blocks[i].idom {
		preds := b.Flow.Blocks[i].Preds
		if len(preds) != 1 || !l.Blocks[preds[0]] {
			continue
		}
		c, ok := s.condition(preds[0], i)
		if !ok || c.b == nil {
			continue
		}
		if s.base(c.b) == index {
			c.a, c.b, c.relation = c.b, c.a, c.relation.turned()
		}
		if s.base(c.a) != index || c.relation != relLess && c.relation != relNotMore {
			continue
		}
		bound, more := s.base(c.b), int64(0)
		if !b.Values.outsideOf(l, bound) {
			if x, n := s.more(bound); x != nil {
				bound, more = x, n
			}
		}
		if c.relation == relNotMore {
			more++
		}
		if b.Values.outsideOf(l, bound) {
			if slot := b.Values.place(l.Header, bound); slot >= 0 {
				return room{nil, more, slot}
			}
		}
	}
	return room{slot: -1}
}

// askedFor reports a loop that is written twice already, or in or around one.
func (b *Body) askedFor(l *Loop) bool {
	for _, other := range b.Flow.Loops {
		if at, _ := b.twice(other); at >= 0 && (l.Blocks[other.Header] || other.Blocks[l.Header]) {
			return true
		}
	}
	return false
}

// twice is where the branch in front of a loop is that is written twice, or
// -1; second says that it is the second copy.
func (b *Body) twice(l *Loop) (at int, second bool) {
	at = -1
	for _, p := range b.Flow.Blocks[l.Header].Preds {
		if k := b.Flow.Blocks[p].End - 1; !l.Blocks[p] && b.Method.Code[k].Op == opTwice {
			at, second = k, b.Flow.Of[b.Method.Code[k].Target] == l.Header
		}
	}
	return at, second
}

// innermost reports a loop without another in it that runs more than once.
func (f *Flow) innermost(l *Loop) bool {
	for b := range l.Blocks {
		for in := f.Blocks[b].Loop; in != l; in = in.Parent {
			if in == nil || !in.Once {
				return false
			}
		}
	}
	return true
}

// copyLoop finds a loop to write twice and does it.
func (pl *plan) copyLoop(b *Body, s *spans) bool {
	m := b.Method
	if len(m.Handlers) > 0 || len(pl.views) == 0 {
		return false
	}
	have := 0
	for _, l := range b.Flow.Loops {
		if at, second := b.twice(l); at >= 0 && !second {
			have++
		}
	}
	if have >= enoughTwice*(1+len(m.Code)/1000) {
		return false
	}
	for _, l := range slices.Backward(b.Flow.Loops) { // the outer ones first
		header := b.Flow.Blocks[l.Header]
		if header.order < 0 || b.Values.Depth[header.Start] != 0 || b.askedFor(l) {
			continue
		}
		size, _ := b.sizeOf(l, nil)
		if size > twiceSize && !(l.Once && size <= onceSize) {
			continue
		}
		_, tests := pl.rooms(b, s, l, false)
		if tests == 0 || !b.Flow.innermost(l) && tests < pl.testsWithin(b, s, l) {
			continue
		}
		if m.repeat(b.Flow, l, opTwice, 1) != nil {
			return true
		}
	}
	return false
}

// testsWithin counts the tests that the questions of the loops in a loop save.
func (pl *plan) testsWithin(b *Body, s *spans, outer *Loop) (tests int) {
	for _, l := range b.Flow.Loops {
		if l != outer && outer.Blocks[l.Header] && b.Flow.innermost(l) && !l.Once {
			_, n := pl.rooms(b, s, l, false)
			tests += n
		}
	}
	return tests
}

// useRooms takes the tests out of the first copies that the questions cover.
func (pl *plan) useRooms(b *Body, s *spans) {
	pl.asked = map[int][]room{}
	for _, l := range b.Flow.Loops {
		if at, second := b.twice(l); at >= 0 && !second {
			pl.asked[at], _ = pl.rooms(b, s, l, true)
		}
	}
}

// ask writes the questions in front of a loop, and the ways to both copies.
func (e *emitter) ask(k int) {
	first, second := e.next(k), e.target(k)
	if e.quiet {
		e.edge(first)
		e.edge(second)
		return
	}
	e.edge(first) // the views are ready behind it
	other := e.label()
	for _, r := range e.plan.asked[k] {
		if r.slot < 0 {
			e.putLocal("ldloc", viewKey(r.view, "size"), "i4")
			e.integerOf("i4", r.n)
			e.put("blt", other)
			continue
		}
		bound := item{typ: e.slots[r.slot], form: inSlot, n: int64(r.slot)}
		e.push(bound, bound.typ)
		if r.view == nil {
			e.integerOf(bound.typ, 0)
			e.put("blt", other)
			continue
		}
		// The size less n cannot overflow, the variable and n could.
		e.putLocal("ldloc", viewKey(r.view, "size"), "i4")
		if bound.typ == "i8" {
			e.put("conv.i8", "")
		}
		if r.n != 0 {
			e.integerOf(bound.typ, r.n)
			e.put("sub", "")
		}
		e.put("bgt", other)
	}
	name, label := e.regions.way(e, e.block, first)
	e.put(name, label)
	e.put(":", other)
	e.jump(second)
}

func (e *emitter) integerOf(typ string, n int64) {
	e.put("ldc."+typ, strconv.FormatInt(n, 10))
}
