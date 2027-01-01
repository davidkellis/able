package clr

// A call through an interface goes to the method itself when it is known which
// class the object has. RyuJIT guesses that from a profile and tests it each
// time, and it does not put a method into a loop that names places of errors
// (sites.go). Here it is found out from where the object comes from: `new`, a
// function that returns objects of one class only, or a choice among such. So
// the step of an iterator goes into the loop that it serves (rewrite.go).

// decideBranches takes out the branches that the ranges of numbers decide, and
// what nothing leads to then, before anyone asks what a function returns.
func (l *linker) decideBranches(methods []*Method) (changed []*Method, err error) {
	for _, m := range methods {
		b := l.program.Bodies[m]
		if len(m.Handlers) > 0 {
			continue
		}
		decided := map[int]bool{}
		s := l.spans(b)
		for i, block := range b.Flow.Blocks {
			k := block.End - 1
			if block.order < 0 || m.Code[k].Op < 0x99 || m.Code[k].Op > 0xa4 {
				continue
			}
			if taken, ok := s.decided(i); ok {
				decided[k] = taken
			}
		}
		if len(decided) == 0 {
			continue
		}
		m.decide(decided, func(k int) int { return len(b.Values.Takes[k]) })
		if err := l.program.renew(m); err != nil {
			return nil, err
		}
		changed = append(changed, m)
	}
	return changed, nil
}

// lookAgain does the same once more when short functions are in others: what
// such a function returns may decide a branch, and that the class of an object.
// Then the methods of that object may be short enough to go in as well, and into
// a loop, as the step of an iterator, also when they are longer.
func (l *linker) lookAgain(methods []*Method, state map[*Method]int) error {
	left := methods
	for round := 0; round < 3 && len(left) > 0; round++ { // a stored condition takes two
		var err error
		if left, err = l.decideBranches(left); err != nil {
			return err
		}
	}
	direct := l.callDirectly(methods)
	for _, longer := range []bool{false, true} { // the method behind a view takes two
		for _, m := range direct {
			state[m], l.program.longer[m] = 0, longer
		}
		if err := l.program.inlineAll(direct, state); err != nil {
			return err
		}
	}
	return nil
}

// oneClass is what is known of the class of an object: nothing yet, one, or
// that it may be several.
type oneClass struct {
	name string
	many bool
}

func (c oneClass) with(o oneClass) oneClass {
	switch {
	case c == oneClass{}:
		return o
	case o == oneClass{} || o == c:
		return c
	}
	return oneClass{many: true}
}

// classes finds the one class that each function returns, if it does.
func (l *linker) returnedClasses(methods []*Method) map[*Method]oneClass {
	of := map[*Method]oneClass{}
	for changed := true; changed; {
		changed = false
		for _, m := range methods {
			if _, result := params(m.Desc); result[0] != 'L' || of[m].many {
				continue
			}
			b := l.program.Bodies[m]
			all := of[m]
			for _, block := range b.Flow.Blocks {
				if k := block.End - 1; block.order >= 0 && m.Code[k].Op == 0xb0 {
					all = all.with(l.classOfValue(b, b.Values.Takes[k][0], of, map[*Value]bool{}))
				}
			}
			if all != of[m] {
				of[m], changed = all, true
			}
		}
	}
	return of
}

func (l *linker) classOfValue(b *Body, v *Value, of map[*Method]oneClass, seen map[*Value]bool) (all oneClass) {
	v = Real(v)
	if v.choice() {
		if len(v.In) == 0 {
			return oneClass{many: true} // what a handler finds
		}
		if seen[v] {
			return oneClass{} // what else it can be is asked already
		}
		seen[v] = true
		for _, in := range v.In {
			all = all.with(l.classOfValue(b, in, of, seen))
		}
		return all
	}
	if v.Insn < 0 {
		return oneClass{many: true}
	}
	switch in := &b.Method.Code[v.Insn]; in.Op {
	case opNew:
		if l.emitted(in.Ref.Class) {
			return oneClass{name: in.Ref.Class}
		}
	case opCheckcast:
		return l.classOfValue(b, b.Values.Takes[v.Insn][0], of, seen)
	case opInvokeStatic, opInvokeSpecial:
		if t := l.program.Find(in.Ref); t != nil && len(t.Code) > 0 && l.reached[t] && l.emitted(t.Class.Name) {
			return of[t]
		}
	}
	return oneClass{many: true}
}

// callDirectly makes calls of the methods of objects with a known class direct,
// and tells where it did.
func (l *linker) callDirectly(methods []*Method) (changed []*Method) {
	of := l.returnedClasses(methods)
	for _, m := range methods {
		b := l.program.Bodies[m]
		for k := range m.Code {
			in := &m.Code[k]
			if in.Op != opInvokeVirtual && in.Op != opInvokeInterface || !l.emitted(in.Ref.Class) || arrayClass(in.Ref.Class) || b.Flow.Blocks[b.Flow.Of[k]].order < 0 {
				continue
			}
			c := l.classOfValue(b, b.Values.Takes[k][0], of, map[*Value]bool{})
			if c.many || c.name == "" {
				continue
			}
			t := l.program.Find(Ref{c.name, in.Ref.Name, in.Ref.Desc})
			if t == nil || t.Static() || !l.reached[t] || t.Desc != in.Ref.Desc || !l.emitted(t.Class.Name) {
				continue
			}
			in.Op, in.Ref.Class = opInvokeSpecial, t.Class.Name
			if n := len(changed); n == 0 || changed[n-1] != m {
				changed = append(changed, m)
			}
		}
	}
	return changed
}
