package clr

// A short loop whose number of rounds is known is written out: one copy of its
// body for each round, and behind them the loop itself, whose test is over
// then. There is no counter any more, each round has the index as a constant,
// and its branches are the processor's to predict one by one. Graal does that;
// RyuJIT does it only for loops without branches.

// opOnce is a pseudo-instruction behind the last round. It does nothing, but
// its target, the first round, is where a loop that runs once begins.
const opOnce = 0xfc

const (
	mostRounds   = 12   // of a loop that is written out
	unrolledSize = 800  // instructions that all its rounds may have
	wholeSize    = 4000 // and the method with them
)

// unrollLoops writes out the short loops of the methods, from the inside.
func (l *linker) unrollLoops(methods []*Method) error {
	for _, m := range methods {
		for len(m.Handlers) == 0 && len(m.Code) < wholeSize {
			more, err := l.unroll(m)
			if err != nil {
				return err
			}
			if !more {
				break
			}
		}
	}
	return nil
}

func (l *linker) unroll(m *Method) (bool, error) {
	b := l.program.Bodies[m]
	if len(b.Flow.Loops) == 0 {
		return false, nil
	}
	s := l.spans(b)
	for _, loop := range b.Flow.Loops {
		header := b.Flow.Blocks[loop.Header]
		if header.order < 0 || loop.Once || !b.Flow.innermost(loop) || b.Values.Depth[header.Start] != 0 {
			continue
		}
		// With calls of functions of the program, the rounds are not what takes the time.
		size, calls := b.sizeOf(loop, func(in *Insn) bool { return !arrayClass(in.Ref.Class) && l.emitted(in.Ref.Class) })
		rounds := b.rounds(s, loop)
		if calls > 0 || rounds == 0 || rounds*size > unrolledSize {
			continue
		}
		test, header0 := header.End-1, header.Start
		stays := loop.Blocks[b.Flow.Of[m.Code[test].Target]]
		pops := len(b.Values.Takes[test])
		places := m.repeat(b.Flow, loop, opGoto, rounds)
		if places == nil {
			continue
		}
		decided := map[int]bool{test + 1: !stays}
		for _, at := range places {
			decided[at[header0]+test-header0] = stays
		}
		m.decide(decided, func(int) int { return pops })
		return true, l.program.renew(m)
	}
	return false, nil
}

// decide replaces branches by jumps or by nothing; pops tells how many values
// each takes.
func (m *Method) decide(decided map[int]bool, pops func(k int) int) {
	m.rewrite(func(k int) ([]Insn, bool) {
		taken, ok := decided[k]
		if !ok {
			return nil, false
		}
		var code []Insn
		for range pops(k) {
			code = append(code, insn(0x57, 0))
		}
		if taken {
			code = append(code, jump(opGoto, m.Code[k].Target))
		}
		return code, true
	})
}

// sizeOf counts the instructions of a loop that do something when nothing
// fails, and the calls for which the question is true.
func (b *Body) sizeOf(loop *Loop, which func(*Insn) bool) (size, calls int) {
	for i := range loop.Blocks {
		if b.fails(i) {
			continue
		}
		for k := b.Flow.Blocks[i].Start; k < b.Flow.Blocks[i].End; k++ {
			in := &b.Method.Code[k]
			if in.Op != 0 && in.Op != opGoto {
				size++
			}
			if which != nil && in.Op >= opInvokeVirtual && in.Op <= opInvokeDynamic && in.Ref.Name != "<init>" && which(in) {
				calls++
			}
		}
	}
	return size, calls
}

// rounds is how often the body of a loop runs, or 0 if that is not known: its
// header compares a number, which each round makes larger by the same constant,
// with one that is a constant more than its start. That one exists, so numbers
// up to it do not overflow; the last round may go past it in larger steps, and
// then the addition has to be one that raises an error.
func (b *Body) rounds(s *spans, l *Loop) int {
	f := b.Flow
	test := f.Blocks[l.Header].End - 1
	stay := -1
	for _, next := range f.Blocks[l.Header].Succs {
		if l.Blocks[next] {
			if stay >= 0 {
				return 0
			}
			stay = next
		}
	}
	if stay < 0 || len(f.Blocks[l.Header].Succs) != 2 || b.Method.Code[test].Op > 0xa4 {
		return 0
	}
	c, ok := s.condition(l.Header, stay)
	if !ok || c.b == nil {
		return 0
	}
	if i := s.base(c.b); i.choice() && i.Block == l.Header {
		c.a, c.b, c.relation = c.b, c.a, c.relation.turned()
	}
	i := s.base(c.a)
	if !i.choice() || i.Block != l.Header || c.relation != relLess && c.relation != relNotMore {
		return 0
	}
	from, start, set := (*Value)(nil), int64(0), false
	step, exact := int64(0), true
	for _, w := range i.Ways {
		if l.Blocks[w.From] {
			x, n := s.more(s.base(w.Value))
			if x == nil {
				x, n = s.added(s.base(w.Value))
				exact = false
			}
			if x != i || n <= 0 || step != 0 && n != step {
				return 0
			}
			step = n
			continue
		}
		x, n := s.apart(w.Value)
		if set && (x != from || n != start) {
			return 0
		}
		from, start, set = x, n, true
	}
	to, end := s.apart(c.b)
	if !set || step == 0 || !exact && step > 1 && from != nil || to != from || from != nil && !b.Values.outsideOf(l, from) {
		return 0
	}
	if c.relation == relNotMore {
		end++
	}
	if n := (end - start + step - 1) / step; end > start && n <= mostRounds {
		return int(n)
	}
	return 0
}

// added is more for an addition that raises no error.
func (s *spans) added(v *Value) (x *Value, n int64) {
	if v.Insn < 0 || s.b.Method.Code[v.Insn].Op != 0x61 {
		return nil, 0
	}
	takes := s.b.Values.Takes[v.Insn]
	for i := range 2 {
		if c, ok := s.known(takes[i]); ok && c.lo == c.hi && c.lo > -mostBound && c.lo < mostBound {
			return s.base(takes[1-i]), c.lo
		}
	}
	return nil, 0
}

// apart takes a number apart into a value, or none, and a constant.
func (s *spans) apart(v *Value) (*Value, int64) {
	if c, ok := s.known(v); ok && c.lo == c.hi && c.lo > -mostBound && c.lo < mostBound {
		return nil, c.lo
	}
	v = s.base(v)
	if x, n := s.more(v); x != nil {
		return x, n
	}
	return v, 0
}
