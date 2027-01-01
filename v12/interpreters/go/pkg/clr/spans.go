package clr

import (
	"math"
	"math/bits"
)

// Between which numbers an integer lies is known for many: from a remainder,
// from a comparison on the way, from its type. Graal finds that out for itself,
// RyuJIT only for the indexes of arrays. What it saves:
//
//   - arithmetic that cannot overflow needs no test of it;
//   - the remainder of a number that is not negative needs no correction to
//     Able's (spec 6.3), and no correction inside the division either;
//   - a branch that can go one way only is none.
//
// An interval grows from nothing until no instruction makes it larger. In a
// loop that would take as long as the loop runs: after a few rounds an end that
// still moves goes to the next of a few numbers, and at the end the intervals
// shrink once more to what the instructions say of them.

// span is an interval, its ends included.
type span struct{ lo, hi int64 }

var (
	anyLong = span{math.MinInt64, math.MaxInt64}
	anyInt  = span{math.MinInt32, math.MaxInt32}
)

func (s span) has(o span) bool { return s.lo <= o.lo && o.hi <= s.hi }
func (s span) none() bool      { return s.lo > s.hi }

func (s span) with(o span) span { return span{min(s.lo, o.lo), max(s.hi, o.hi)} }
func (s span) and(o span) span  { return span{max(s.lo, o.lo), min(s.hi, o.hi)} }

// spanOf is what a type of storage holds.
func spanOf(t string) span {
	switch t {
	case "bool":
		return span{0, 1}
	case "i1":
		return span{math.MinInt8, math.MaxInt8}
	case "u1":
		return span{0, math.MaxUint8}
	case "i2":
		return span{math.MinInt16, math.MaxInt16}
	case "u2":
		return span{0, math.MaxUint16}
	case "ch":
		return span{0, 0x10ffff}
	case "i4":
		return anyInt
	case "u4":
		return span{0, math.MaxUint32}
	}
	return anyLong // a u8 is its bits
}

func descSpan(desc string) span {
	switch desc {
	case "Z":
		return span{0, 1}
	case "B":
		return spanOf("i1")
	case "S":
		return spanOf("i2")
	case "C":
		return spanOf("u2")
	case "I":
		return anyInt
	}
	return anyLong
}

type relation int // of a to b

const (
	relEqual relation = iota
	relNot
	relLess
	relNotLess
	relMore
	relNotMore
)

func (r relation) not() relation { return r ^ 1 }

// turned is the relation of b to a.
func (r relation) turned() relation {
	return [...]relation{relEqual, relNot, relMore, relNotMore, relLess, relNotLess}[r]
}

// by is what is left of an interval if its number has a relation to one of
// another.
func (s span) by(r relation, o span) span {
	switch r {
	case relEqual:
		return s.and(o)
	case relNot:
		if o.lo == o.hi && s.lo == o.lo && s.lo < math.MaxInt64 {
			s.lo++
		}
		if o.lo == o.hi && s.hi == o.lo && s.hi > math.MinInt64 {
			s.hi--
		}
	case relLess:
		if o.hi == math.MinInt64 {
			return span{1, 0}
		}
		s.hi = min(s.hi, o.hi-1)
	case relNotMore:
		s.hi = min(s.hi, o.hi)
	case relMore:
		if o.lo == math.MaxInt64 {
			return span{1, 0}
		}
		s.lo = max(s.lo, o.lo+1)
	case relNotLess:
		s.lo = max(s.lo, o.lo)
	}
	return s
}

// condition is what holds on one way out of a block: a has the relation to b,
// or to 0 if b is nil.
type condition struct {
	a, b     *Value
	relation relation
}

type spans struct {
	l     *linker
	b     *Body
	of    map[*Value]span
	grown map[*Value]int
}

// spans finds the intervals of a method's integers.
func (l *linker) spans(b *Body) *spans {
	s := &spans{l: l, b: b, of: map[*Value]span{}, grown: map[*Value]int{}}
	f := b.Flow
	choices := make([][]*Value, len(f.Blocks))
	for _, c := range b.Values.joins {
		if integer(c) && c.Slot != -1000 {
			choices[c.Block] = append(choices[c.Block], c)
		}
	}
	round := func(set func(v *Value, to span, known bool)) {
		for _, i := range f.post {
			for _, c := range choices[i] {
				if Real(c) == c {
					to, known := s.chosen(c)
					set(c, to, known)
				}
			}
			for k := f.Blocks[i].Start; k < f.Blocks[i].End; k++ {
				if v := b.Values.Makes[k]; v != nil && integer(v) {
					to, known := s.made(k, i)
					set(v, to, known)
				}
			}
		}
	}
	for changed := true; changed; {
		changed = false
		round(func(v *Value, to span, known bool) {
			if !known || to.none() {
				return
			}
			have, old := s.of[v]
			if old {
				to = to.with(have)
			}
			if old && to == have {
				return
			}
			if s.grown[v]++; v.choice() && s.grown[v] > 3 {
				to = further(have, to)
			} else if s.grown[v] > 200 {
				to = descSpan(v.Desc)
			}
			s.of[v], changed = to, true
		})
	}
	for range 2 {
		round(func(v *Value, to span, known bool) {
			if known && !to.none() && s.of[v].has(to) {
				s.of[v] = to
			}
		})
	}
	return s
}

func integer(v *Value) bool {
	return v.Desc == "J" || len(v.Desc) == 1 && v.Desc != "F" && v.Desc != "D"
}

// further moves the ends that still grow to the next of a few numbers.
func further(from, to span) span {
	if to.lo < from.lo {
		switch {
		case to.lo >= 0:
			to.lo = 0
		case to.lo >= math.MinInt32:
			to.lo = math.MinInt32
		default:
			to.lo = math.MinInt64
		}
	}
	if to.hi > from.hi {
		switch {
		case to.hi <= 0:
			to.hi = 0
		case to.hi <= math.MaxInt32:
			to.hi = math.MaxInt32
		default:
			to.hi = math.MaxInt64
		}
	}
	return to
}

// base is the value that a number was before it got 64 bits.
func (s *spans) base(v *Value) *Value {
	for v = Real(v); v.Insn >= 0 && s.b.Method.Code[v.Insn].Op == 0x85; {
		v = Real(s.b.Values.Takes[v.Insn][0])
	}
	return v
}

// known is an interval as found so far, wherever the value is used.
func (s *spans) known(v *Value) (span, bool) {
	v = Real(v)
	if v.Param >= 0 {
		have := s.param(v)
		if sig := s.l.signatures[s.b.Method]; sig != nil {
			passed, ok := sig.params[v.Param]
			return passed.and(have), ok
		}
		return have, true
	}
	if v.choice() && len(v.Ways) == 0 {
		return descSpan(v.Desc), true // what a handler finds
	}
	have, ok := s.of[v]
	return have, ok
}

func (s *spans) param(v *Value) span {
	m, i := s.b.Method, v.Param
	if m.Class.Name == programClass && m.Static() {
		if types := s.l.table.methods[m.Name+m.Desc]; types != nil {
			args, _ := params(m.Desc)
			if at := i - (len(args) + 1 - len(types)); at >= 0 && at+1 < len(types) {
				return spanOf(types[at+1]).and(descSpan(v.Desc))
			}
		}
	}
	return descSpan(v.Desc)
}

// at is the interval of a value in a block: what holds of it everywhere, and
// what the branches on the way there say.
func (s *spans) at(v *Value, block int) (span, bool) {
	have, ok := s.known(v)
	if !ok {
		return have, false
	}
	v = s.base(v)
	for i := block; i != 0; i = s.b.Flow.Blocks[i].idom {
		if preds := s.b.Flow.Blocks[i].Preds; len(preds) == 1 {
			have = s.on(have, v, preds[0], i)
		}
	}
	return have, true
}

// on is what the way from a block to another leaves of a value's interval.
func (s *spans) on(have span, v *Value, from, to int) span {
	c, ok := s.condition(from, to)
	if !ok {
		return have
	}
	other := func(v *Value) span {
		if v == nil {
			return span{}
		}
		if o, ok := s.known(v); ok {
			return o
		}
		return anyLong
	}
	if s.base(c.a) == v {
		have = have.by(c.relation, other(c.b))
	}
	if c.b != nil && s.base(c.b) == v {
		have = have.by(c.relation.turned(), other(c.a))
	}
	return have
}

func (s *spans) condition(from, to int) (c condition, ok bool) {
	f, code := s.b.Flow, s.b.Method.Code
	k := f.Blocks[from].End - 1
	op := code[k].Op
	if op < 0x99 || op > 0xa4 || k+1 >= len(code) || f.Of[code[k].Target] == f.Of[k+1] {
		return c, false
	}
	takes := s.b.Values.Takes[k]
	if op >= 0x9f {
		c = condition{takes[0], takes[1], relation(op - 0x9f)}
	} else {
		c = condition{takes[0], nil, relation(op - 0x99)}
		if x := Real(takes[0]); x.Insn >= 0 {
			switch code[x.Insn].Op {
			case 0x94:
				c.a, c.b = s.b.Values.Takes[x.Insn][0], s.b.Values.Takes[x.Insn][1]
			case 0x95, 0x96, 0x97, 0x98:
				return c, false
			}
		}
	}
	if f.Of[code[k].Target] != to {
		c.relation = c.relation.not()
	}
	return c, true
}

func (s *spans) chosen(c *Value) (all span, known bool) {
	if len(c.Ways) == 0 {
		return descSpan(c.Desc), true
	}
	for _, w := range c.Ways {
		one, ok := s.at(w.Value, w.From)
		if !ok {
			continue // not yet
		}
		if one = s.on(one, s.base(w.Value), w.From, c.Block); one.none() {
			continue
		}
		if !known {
			all, known = one, true
		} else {
			all = all.with(one)
		}
	}
	return all, known
}

// made is the interval of an instruction's result.
func (s *spans) made(k, block int) (span, bool) {
	in := &s.b.Method.Code[k]
	takes := s.b.Values.Takes[k]
	desc := s.b.Values.Makes[k].Desc
	all := descSpan(desc)
	var args [2]span
	two := func() bool {
		for i, t := range takes[:min(len(takes), 2)] {
			if !integer(t) {
				return false
			}
			var ok bool
			if args[i], ok = s.at(t, block); !ok {
				return false
			}
		}
		return true
	}
	wraps := func(r span, fits bool) (span, bool) {
		if fits && all.has(r) {
			return r, true
		}
		return all, true
	}
	switch op := in.Op; {
	case op >= 0x02 && op <= 0x08:
		return span{int64(op) - 3, int64(op) - 3}, true
	case op == 0x09 || op == 0x0a:
		return span{int64(op) - 9, int64(op) - 9}, true
	case op == 0x10 || op == 0x11:
		return span{int64(in.N), int64(in.N)}, true
	case op == opLdc:
		switch n := in.Const.(type) {
		case int32:
			return span{int64(n), int64(n)}, true
		case int64:
			return span{n, n}, true
		}
	case op == opIinc:
		if !two() {
			return all, false
		}
		return wraps(args[0].plus(span{int64(in.N), int64(in.N)}))
	case op >= 0x60 && op <= 0x83:
		if !two() {
			return all, false
		}
		kind := op - 0x60
		if op >= 0x78 {
			kind = 24 + (op-0x78)/2*4
		}
		return wraps(operate(kind/4, args[0], args[1], all))
	case op == 0x85 || op == 0x88 || op >= 0x91 && op <= 0x93:
		if !two() {
			return all, false
		}
		if op >= 0x91 {
			all = spanOf([...]string{"i1", "u2", "i2"}[op-0x91])
		}
		return wraps(args[0], true)
	case op >= 0x94 && op <= 0x98:
		return span{-1, 1}, true
	case op == opFlag:
		return span{0, 1}, true
	case op == opArrayLength:
		return span{0, math.MaxInt32}, true
	case op == opGetfield || op == opGetstatic:
		if t := s.l.table.fields[in.Ref.Class+"."+in.Ref.Name]; t != "" {
			return spanOf(t).and(all), true
		}
	case op >= opInvokeVirtual && op <= opInvokeStatic:
		if name, _, ok := exactOperation(in); ok && len(takes) >= 2 {
			if in.Ref.Class == numerics {
				if all = s.width(k); all == anyLong && !s.signed(k) {
					return all, true // of a u64
				}
			}
			if !two() {
				return all, false
			}
			return exactSpan(name, args[0], args[1]).and(all), true // or an error
		}
		all = s.called(in, takes).and(all)
		if op == opInvokeStatic && in.Ref.Class == programClass {
			if sig := s.l.signatures[s.l.program.Find(in.Ref)]; sig != nil {
				return sig.result.and(all), sig.gives
			}
		}
		return all, true
	}
	return all, true
}

// signed reports an operation of Numerics on signed numbers.
func (s *spans) signed(k int) bool {
	takes := s.b.Values.Takes[k]
	if len(takes) != 4 {
		return false
	}
	unsigned, ok := s.known(takes[3])
	return ok && unsigned == span{}
}

// width is what the result of an operation of Numerics fits into.
func (s *spans) width(k int) span {
	takes := s.b.Values.Takes[k]
	if len(takes) != 4 {
		return anyLong
	}
	width, ok := s.known(takes[2])
	if !ok || width.lo != width.hi || width.lo < 1 || width.lo > 63 {
		return anyLong
	}
	if n := uint(width.lo); s.signed(k) {
		return span{-1 << (n - 1), 1<<(n-1) - 1}
	} else {
		return span{0, 1<<n - 1}
	}
}

// called is the interval of a call's result.
func (s *spans) called(in *Insn, takes []*Value) span {
	t := s.l.table
	array := ""
	if len(takes) > 0 {
		array = classOf(Real(takes[0]).Desc)
	}
	switch {
	case in.Ref.Class == programClass:
		if types := t.methods[in.Ref.Name+in.Ref.Desc]; types != nil {
			return spanOf(types[0])
		}
	case in.Ref.Class == programName+"UnicodeFold" && in.Ref.Name == "fromCodepoint":
		return spanOf("ch")
	case in.Ref.Class == netArray && in.Ref.Name == "item", arrayClass(in.Ref.Class) && (in.Ref.Name == "read_slot" || in.Ref.Name == "get"):
		if elem := element(t.class(array)); number(stackType(elem)) {
			return spanOf(elem)
		}
	case arrayClass(in.Ref.Class) && in.Ref.Name == "len":
		return span{0, math.MaxInt32}
	}
	if e, ok := s.l.program.hosted(in.Ref); ok && e.Natural {
		return span{0, math.MaxInt64}
	}
	return anyLong
}

func (s span) plus(o span) (span, bool) {
	lo, hi := s.lo+o.lo, s.hi+o.hi
	return span{lo, hi}, (lo >= s.lo) == (o.lo >= 0) && (hi >= s.hi) == (o.hi >= 0)
}

func times(a, b int64) (int64, bool) {
	hi, lo := bits.Mul64(uint64(magnitude(a)), uint64(magnitude(b)))
	if hi != 0 || lo > math.MaxInt64 {
		return 0, false
	}
	if (a < 0) != (b < 0) {
		return -int64(lo), true
	}
	return int64(lo), true
}

func magnitude(a int64) int64 {
	if a < 0 {
		return -a
	}
	return a
}

// exactSpan is the interval of an exact operation that succeeds: what does not
// fit an i64 is cut off.
func exactSpan(name string, a, b span) span {
	cut := func(x, y int64) int64 {
		lo := uint64(x) + uint64(y)
		switch name {
		case "mul":
			if p, ok := times(x, y); ok {
				return p
			} else if (x < 0) != (y < 0) {
				return math.MinInt64
			}
			return math.MaxInt64
		case "sub":
			lo = uint64(x) - uint64(y)
			y = ^y // of the other sign
		}
		if (x < 0) == (y < 0) && (int64(lo) < 0) != (x < 0) {
			if x < 0 {
				return math.MinInt64
			}
			return math.MaxInt64
		}
		return int64(lo)
	}
	switch name {
	case "add":
		return span{cut(a.lo, b.lo), cut(a.hi, b.hi)}
	case "sub":
		return span{cut(a.lo, b.hi), cut(a.hi, b.lo)}
	}
	r := span{math.MaxInt64, math.MinInt64}
	for _, x := range []int64{a.lo, a.hi} {
		for _, y := range []int64{b.lo, b.hi} {
			p := cut(x, y)
			r = r.with(span{p, p})
		}
	}
	return r
}

// operate is the interval of an arithmetic operation, in the order of the
// source's instructions; false if it is not known or does not fit an i64.
func operate(op byte, a, b, all span) (span, bool) {
	switch op {
	case 0:
		return a.plus(b)
	case 1:
		if b.lo == math.MinInt64 {
			return all, false
		}
		return a.plus(span{-b.hi, -b.lo})
	case 2:
		r := span{math.MaxInt64, math.MinInt64}
		for _, x := range []int64{a.lo, a.hi} {
			for _, y := range []int64{b.lo, b.hi} {
				p, ok := times(x, y)
				if !ok || x == math.MinInt64 || y == math.MinInt64 {
					return all, false
				}
				r = r.with(span{p, p})
			}
		}
		return r, true
	case 3: // towards 0
		if b.lo > 0 && a.lo != math.MinInt64 {
			r := span{a.lo / b.lo, a.hi / b.lo}
			if a.lo >= 0 {
				r.lo = a.lo / b.hi
			}
			if a.hi < 0 {
				r.hi = a.hi / b.hi
			}
			return r, true
		}
	case 4: // with the sign of a
		if b.lo == math.MinInt64 {
			break
		}
		most := max(magnitude(b.lo), magnitude(b.hi))
		if most == 0 {
			break
		}
		r := span{0, 0}
		if a.lo < 0 {
			r.lo = max(a.lo, 1-most)
		}
		if a.hi > 0 {
			r.hi = min(a.hi, most-1)
		}
		return r, true
	case 5:
		if a.lo != math.MinInt64 {
			return span{-a.hi, -a.lo}, true
		}
	case 7, 8:
		if a.lo >= 0 && b.lo == b.hi && b.lo >= 0 && b.lo < 32 {
			return span{a.lo >> uint(b.lo), a.hi >> uint(b.lo)}, true
		}
	case 9:
		switch {
		case a.lo >= 0 && b.lo >= 0:
			return span{0, min(a.hi, b.hi)}, true
		case a.lo >= 0:
			return span{0, a.hi}, true
		case b.lo >= 0:
			return span{0, b.hi}, true
		}
	case 10, 11:
		if a.lo >= 0 && b.lo >= 0 {
			return span{0, int64(uint64(1)<<bits.Len64(uint64(a.hi|b.hi)) - 1)}, true
		}
	}
	return all, false
}

// fits reports whether the exact operation at k cannot overflow a kind.
func (s *spans) fits(k int, op, kind string) bool {
	takes, block := s.b.Values.Takes[k], s.b.Flow.Of[k]
	a, ok := s.at(takes[0], block)
	b, ok2 := s.at(takes[1], block)
	if !ok || !ok2 || a.none() || b.none() {
		return false
	}
	r, fits := operate(map[string]byte{"add": 0, "sub": 1, "mul": 2}[op], a, b, anyLong)
	return fits && (kind == "i8" || anyInt.has(r))
}

// positive reports a division at k of a number that is not negative by one that
// is more than 0.
func (s *spans) positive(k int) bool {
	takes, block := s.b.Values.Takes[k], s.b.Flow.Of[k]
	a, ok := s.at(takes[0], block)
	b, ok2 := s.at(takes[1], block)
	return ok && ok2 && !a.none() && !b.none() && a.lo >= 0 && b.lo > 0
}

// division is the largest number that such a division divides, what it divides
// by, and whether 32 bits are enough for both.
func (s *spans) division(k int) (most int64, by span, short bool) {
	takes, block := s.b.Values.Takes[k], s.b.Flow.Of[k]
	a, _ := s.at(takes[0], block)
	by, _ = s.at(takes[1], block)
	return a.hi, by, a.hi <= math.MaxUint32 && by.hi <= math.MaxUint32
}

// decides finds branches that go one way only, and adds them to those the plan
// knows.
func (s *spans) decides(pl *plan) {
	if len(s.b.Method.Handlers) > 0 {
		return
	}
	code := s.b.Method.Code
	for i, block := range s.b.Flow.Blocks {
		k := block.End - 1
		if block.order < 0 || code[k].Op < 0x99 || code[k].Op > 0x9e {
			continue
		}
		if taken, ok := s.decided(i); ok {
			pl.known[k] = taken
		}
	}
}

// decided tells whether the branch at the end of a block always jumps, or never.
func (s *spans) decided(block int) (taken, ok bool) {
	code := s.b.Method.Code
	c, ok := s.condition(block, s.b.Flow.Of[code[s.b.Flow.Blocks[block].End-1].Target])
	if !ok {
		return false, false
	}
	a, ok := s.at(c.a, block)
	b, ok2 := span{}, true
	if c.b != nil {
		b, ok2 = s.at(c.b, block)
	}
	if !ok || !ok2 || a.none() || b.none() {
		return false, false
	}
	if a.by(c.relation, b).none() {
		return false, true
	}
	return true, a.by(c.relation.not(), b).none()
}
