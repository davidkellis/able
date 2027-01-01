package clr

// The ranges of numbers (spans.go) between functions: a program is closed, so
// all calls of a function are known, and with them what its parameters can be;
// and what it returns. A parameter starts as nothing at all and grows with each
// call that is found, until no function adds to another.

// signature is what the calls of a function pass and what they get. Without an
// entry in the maps nothing is known to come yet.
type signature struct {
	params map[int]span
	result span
	gives  bool // something returns
	grown  map[int]int
}

// relate finds the signatures of the functions that only direct calls reach.
func (l *linker) relate(methods []*Method) {
	l.signatures = map[*Method]*signature{}
	direct := map[*Method]bool{}
	callers := map[*Method][]*Method{}
	type direction struct {
		at int
		to *Method
	}
	targets := map[*Method][]direction{} // in order, so that every build is the same
	for _, m := range methods {
		if m.Static() && m.Class.Name == programClass && !l.roots[m] {
			direct[m] = true
		}
	}
	for _, m := range methods {
		b := l.program.Bodies[m]
		for k := range m.Code {
			in := &m.Code[k]
			for _, a := range in.BootArg {
				if ref, ok := a.(Ref); ok {
					delete(direct, l.program.Find(ref))
				}
			}
			if in.Op != opInvokeStatic || in.Ref.Class != programClass || b.Flow.Blocks[b.Flow.Of[k]].order < 0 {
				continue
			}
			t := l.program.Find(in.Ref)
			if t == nil {
				continue
			}
			targets[m] = append(targets[m], direction{k, t})
			callers[t] = append(callers[t], m)
		}
	}
	// What is called by name alone, by the runtime or an initializer, has no caller here.
	var work []*Method
	waits := map[*Method]bool{}
	again := func(m *Method) {
		if !waits[m] {
			waits[m] = true
			work = append(work, m)
		}
	}
	for m := range direct {
		if len(callers[m]) == 0 {
			delete(direct, m)
		}
	}
	for _, m := range methods {
		if direct[m] {
			l.signatures[m] = &signature{params: map[int]span{}, grown: map[int]int{}}
		}
		again(m)
	}
	grow := func(s *signature, at int, have span, old bool, to span) (span, bool) {
		if old {
			to = to.with(have)
			if to == have {
				return have, false
			}
			if s.grown[at]++; s.grown[at] > 4 {
				to = further(have, to)
			}
		}
		return to, true
	}
	for len(work) > 0 {
		m := work[0]
		work = work[1:]
		waits[m] = false
		b := l.program.Bodies[m]
		sp := l.spans(b)
		for _, d := range targets[m] {
			k, t := d.at, d.to
			s := l.signatures[t]
			if s == nil {
				continue
			}
			for i, v := range b.Values.Takes[k] {
				if !integer(v) {
					continue
				}
				arg, ok := sp.at(v, b.Flow.Of[k])
				if !ok || arg.none() {
					continue // that call is not made, as far as is known
				}
				have, old := s.params[i]
				if to, more := grow(s, i, have, old, arg); more {
					s.params[i] = to
					again(t)
				}
			}
		}
		s := l.signatures[m]
		if s == nil {
			continue
		}
		for _, block := range b.Flow.Blocks {
			k := block.End - 1
			if block.order < 0 || m.Code[k].Op != 0xac && m.Code[k].Op != 0xad {
				continue
			}
			r, ok := sp.at(b.Values.Takes[k][0], b.Flow.Of[k])
			if !ok || r.none() {
				continue
			}
			if to, more := grow(s, -1, s.result, s.gives, r); more {
				s.result, s.gives = to, true
				for _, c := range callers[m] {
					again(c)
				}
			}
		}
	}
}
