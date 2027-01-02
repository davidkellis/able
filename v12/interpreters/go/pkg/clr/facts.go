package clr

// An index that the way to a place has tested is not tested again. The facts
// are about views: in a loop that never looks at the array again, the size of
// a view is one number.

// fact says of an index: it is at least 0, or below the size of a view.
type fact struct {
	view *view // nil for "at least 0"
	n    int64 // of a constant index
	v    *Value
}

type facts struct {
	b     *Body
	plan  *plan
	after map[int][]fact // what holds in a block that is entered from one side of a branch
}

// learn finds what the branches of a method decide, and uses it: at is where
// views know their index to be inside, known where a branch has one way only.
func (pl *plan) learn(b *Body) {
	pl.inside, pl.known = map[int]bool{}, map[int]bool{}
	if len(pl.views) == 0 {
		return
	}
	fs := &facts{b: b, plan: pl, after: map[int][]fact{}}
	// Whether a view is looked at again depends on which writes are known to
	// be inside, and these on views that are not looked at again. Start from
	// all that may be and take back what does not hold.
	for _, w := range pl.views {
		w.fixed = true
	}
	for changed := true; changed; {
		changed = false
		fs.branches()
		pl.inside = map[int]bool{}
		for k, w := range pl.at {
			switch b.Method.Code[k].Ref.Name {
			case "read_slot", "write_slot", "get", "set":
				if fs.holds(b.Flow.Of[k], w, b.Values.Takes[k][1]) {
					pl.inside[k] = true
				}
			}
		}
		for _, w := range pl.views {
			if w.fixed && pl.looksAgain(b, w) {
				w.fixed, changed = false, true
			}
		}
	}
	for i, block := range b.Flow.Blocks {
		k := block.End - 1
		if block.order < 0 {
			continue
		}
		if yes, no, ok := fs.sides(k); ok {
			if fs.all(i, yes) {
				pl.known[k] = true
			} else if fs.all(i, no) {
				pl.known[k] = false
			}
		}
	}
}

func (pl *plan) looksAgain(b *Body, w *view) bool {
	for k := range pl.again {
		for _, x := range pl.refreshed(b.Flow, k) {
			if x == w {
				return true
			}
		}
	}
	for k, x := range pl.at {
		if b.Method.Code[k].Ref.Name == "write_slot" && !pl.inside[k] && x.class == w.class && b.Flow.Has(w.loop, k) {
			return true
		}
	}
	for k, x := range pl.pushes {
		if x.class == w.class && b.Flow.Has(w.loop, k) {
			return true
		}
	}
	return false
}

func (fs *facts) index(v *Value) fact {
	v = Real(v)
	if v.Insn >= 0 {
		in := &fs.b.Method.Code[v.Insn]
		switch {
		case in.Op == 0x09 || in.Op == 0x0a:
			return fact{n: int64(in.Op) - 9}
		case in.Op == opLdc:
			if n, ok := in.Const.(int64); ok {
				return fact{n: n}
			}
		}
	}
	return fact{v: v}
}

func (fs *facts) of(w *view, v *Value) fact {
	f := fs.index(v)
	f.view = w
	return f
}

// sides are the facts on either side of the branch at k; ok if it tells any.
// Exactly when all facts of one side hold it is taken.
func (fs *facts) sides(k int) (yes, no []fact, ok bool) {
	code, values := fs.b.Method.Code, fs.b.Values
	op := code[k].Op
	if op < 0x99 || op > 0x9e || fs.b.Flow.Blocks[fs.b.Flow.Of[k]].order < 0 {
		return nil, nil, false
	}
	x := Real(values.Takes[k][0])
	if x.Insn < 0 {
		return nil, nil, false
	}
	in := &code[x.Insn]
	if w := fs.plan.at[x.Insn]; w != nil && in.Ref.Name == "outside" && w.fixed && fs.b.Flow.Has(w.loop, k) {
		i := values.Takes[x.Insn][1]
		both := []fact{fs.of(nil, i), fs.of(w, i)}
		switch op {
		case 0x99:
			return both, nil, true
		case 0x9a:
			return nil, both, true
		}
		return nil, nil, false
	}
	if in.Op != 0x94 {
		return nil, nil, false
	}
	a, b := values.Takes[x.Insn][0], values.Takes[x.Insn][1]
	var f fact
	if zero := fs.index(b); zero.v == nil && zero.n == 0 {
		f = fs.of(nil, a)
		switch op {
		case 0x9b:
			return nil, []fact{f}, true
		case 0x9c:
			return []fact{f}, nil, true
		}
		return nil, nil, false
	}
	size := Real(b)
	if size.Insn >= 0 && code[size.Insn].Op == 0x85 {
		size = Real(values.Takes[size.Insn][0])
	}
	if size.Insn < 0 {
		return nil, nil, false
	}
	w := fs.plan.at[size.Insn]
	if w == nil || !w.fixed || code[size.Insn].Ref.Name != "len" || !fs.b.Flow.Has(w.loop, k) {
		return nil, nil, false
	}
	f = fs.of(w, a)
	switch op {
	case 0x9b:
		return []fact{f}, nil, true
	case 0x9c:
		return nil, []fact{f}, true
	}
	return nil, nil, false
}

func (fs *facts) branches() {
	fs.after = map[int][]fact{}
	f := fs.b.Flow
	for _, block := range f.Blocks {
		k := block.End - 1
		if block.order < 0 || len(block.Succs) < 2 {
			continue
		}
		yes, no, ok := fs.sides(k)
		if !ok {
			continue
		}
		for _, side := range []struct {
			to    int
			facts []fact
		}{{f.Of[fs.b.Method.Code[k].Target], yes}, {f.Of[k+1], no}} {
			if len(f.Blocks[side.to].Preds) == 1 && len(side.facts) > 0 {
				fs.after[side.to] = append(fs.after[side.to], side.facts...)
			}
		}
	}
}

// has reports a fact that holds whenever a block runs.
func (fs *facts) has(block int, want fact) bool {
	if want.v == nil && want.view == nil {
		return want.n >= 0
	}
	for i := block; ; i = fs.b.Flow.Blocks[i].idom {
		for _, f := range fs.after[i] {
			if f == want {
				return true
			}
		}
		if i == 0 {
			return false
		}
	}
}

func (fs *facts) all(block int, want []fact) bool {
	for _, f := range want {
		if !fs.has(block, f) {
			return false
		}
	}
	return len(want) > 0
}

func (fs *facts) holds(block int, w *view, index *Value) bool {
	return w.fixed && fs.has(block, fs.of(nil, index)) && fs.has(block, fs.of(w, index))
}
