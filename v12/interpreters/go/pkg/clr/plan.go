package clr

import "sort"

// view is an array whose storage and size a loop keeps (views.go): its three
// places are local variables of the .NET method.
type view struct {
	id    int
	loop  *Loop
	array *Value
	class string   // of the array
	slot  int      // where the array is when the loop is entered
	row   *row     // where to find it then, if it is in a table (rows.go)
	twins []*Value // the same row, taken out of its table once more
	wide  bool     // an i64 index is compared with its size
	fixed bool     // the loop never looks at the array again
}

// plan tells how a method uses arrays.
type plan struct {
	views []*view
	at    map[int]*view    // by instruction
	entry map[int][]*view  // by header
	probe map[int]int      // by instruction: the test that looks at an array for it (probe.go)
	again map[int][]string // instructions behind which arrays of these classes are looked at again
	idle  map[int]bool     // rows that need not be loaded: only views use them
	late  map[int]*late    // by branch: tests of rows that wait for another (defer.go)
	// By fill.go:
	pushes map[int]*filler   // by instruction
	fills  map[int][]*filler // by header
	refill map[int][]*filler // by instruction: to be taken again behind it
	// By facts.go:
	inside map[int]bool   // uses whose index is known to be inside
	known  map[int]bool   // branches with one way only: whether they are taken
	asked  map[int][]room // in front of a loop written twice: what its first copy needs (twice.go)
}

// arrays finds the loops that keep arrays. An array belongs to the outermost
// loop that may keep it.
func (p *Program) arrays(b *Body) *plan {
	pl := &plan{at: map[int]*view{}, entry: map[int][]*view{}, again: map[int][]string{}}
	if len(b.Flow.Loops) == 0 {
		return pl
	}
	f := b.Flow
	pl.fillers(p, b)
	checks := map[*Loop]*loopCheck{}
	for _, l := range f.Loops {
		checks[l] = p.check(b, l)
		checks[l].pushes = pl.pushes
	}
	type key struct {
		l *Loop
		v *Value
	}
	views := map[key]*view{}
	slots := map[key]int{}
	rows := map[key]*row{}
	usable := func(l *Loop, v *Value) int {
		k := key{l, v}
		slot, ok := slots[k]
		if !ok {
			slot = -1
			if checks[l].why(v) == "" || checks[l].onlyGrows(v) {
				if b.Values.outsideOf(l, v) {
					slot = b.Values.place(l.Header, v)
				} else if r := b.rowOf(l, v); r != nil {
					slot, rows[k] = r.tableSlot, r
				}
			}
			slots[k] = slot
		}
		return slot
	}
	for k := range b.Method.Code {
		block := f.Blocks[f.Of[k]]
		if block.order < 0 || block.Loop == nil || !arrayUse(&b.Method.Code[k]) {
			continue
		}
		v := Real(b.Values.Takes[k][0])
		class := classOf(v.Desc)
		if !arrayClass(class) {
			continue
		}
		var best *Loop
		for l := block.Loop; l != nil; l = l.Parent {
			if usable(l, v) >= 0 {
				best = l
			}
		}
		if best == nil {
			continue
		}
		vk := key{best, v}
		w := views[vk]
		if w == nil {
			w = &view{id: len(pl.views), loop: best, array: v, class: class, slot: slots[vk], row: rows[vk]}
			views[vk] = w
			pl.views = append(pl.views, w)
			pl.entry[best.Header] = append(pl.entry[best.Header], w)
		}
		pl.at[k] = w
	}
	if len(pl.views) == 0 {
		return pl
	}
	pl.share(p, b)
	pl.joinRows()
	for _, views := range pl.entry {
		sort.SliceStable(views, func(i, j int) bool { return views[i].row == nil && views[j].row != nil }) // tables before their rows
	}
	pl.unread(b)
	for k := range b.Method.Code {
		if block := f.Blocks[f.Of[k]]; block.order < 0 || pl.at[k] != nil {
			continue // a use of a view looks again itself
		}
		p.effectOf(b, k, func(e *CallEffect) {
			if len(e.Beyond) > 0 {
				pl.again[k] = sortedKeys(e.Beyond)
			}
		})
	}
	return pl
}

func sortedKeys[V any](m map[string]V) []string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// arrayUse reports the operations that a view can answer.
func arrayUse(in *Insn) bool {
	if in.Ref.Class == netArray {
		return true
	}
	if in.Op != opInvokeVirtual || !arrayClass(in.Ref.Class) {
		return false
	}
	switch in.Ref.Name {
	case "read_slot", "write_slot", "get", "set", "len":
		return true
	}
	return false
}

// outsideOf reports a value that exists before a loop is entered.
func (v *Values) outsideOf(l *Loop, x *Value) bool {
	switch {
	case x.Param >= 0:
		return true
	case x.choice():
		return !l.Blocks[x.Block]
	}
	return !v.Flow.Has(l, x.Insn)
}

// place is a local variable that holds a value when a block is entered, or -1.
func (v *Values) place(block int, x *Value) int {
	if v.in[block] == nil {
		return -1
	}
	for slot, have := range v.in[block].locals {
		if have != nil && Real(have) == x {
			return slot
		}
	}
	return -1
}

// refreshed are the views to take again behind an instruction.
func (pl *plan) refreshed(f *Flow, k int) []*view {
	var views []*view
	for _, class := range pl.again[k] {
		for _, w := range pl.views {
			if (w.class == class || !arrayClass(class)) && f.Has(w.loop, k) {
				views = append(views, w)
			}
		}
	}
	return views
}

// live finds the local variables that are read after each block begins, those
// that views need included.
func (b *Body) live(pl *plan) []map[int]bool {
	f := b.Flow
	in := make([]map[int]bool, len(f.Blocks))
	for i := range in {
		in[i] = map[int]bool{}
	}
	for changed := true; changed; {
		changed = false
		for o := len(f.post) - 1; o >= 0; o-- {
			i := f.post[o]
			now := b.liveAfter(in, i)
			for k := f.Blocks[i].End - 1; k >= f.Blocks[i].Start; k-- {
				b.liveBefore(now, k, in)
			}
			for _, w := range pl.entry[i] {
				for _, slot := range w.slots() {
					now[slot] = true
				}
			}
			for _, r := range pl.asked[f.Blocks[i].End-1] {
				if r.slot >= 0 {
					now[r.slot] = true
				}
			}
			if len(now) != len(in[i]) {
				in[i], changed = now, true
			}
		}
	}
	return in
}

func (b *Body) liveAfter(in []map[int]bool, i int) map[int]bool {
	now := map[int]bool{}
	for _, s := range b.Flow.Blocks[i].Succs {
		for slot := range in[s] {
			now[slot] = true
		}
	}
	return now
}

// liveBefore steps back over one instruction. A handler may read what a store
// in the range it guards replaces.
func (b *Body) liveBefore(now map[int]bool, k int, in []map[int]bool) {
	code := &b.Method.Code[k]
	switch op := code.Op; {
	case op >= opIload && op <= opAload:
		now[code.N] = true
	case op >= opIstore && op <= opAstore:
		delete(now, code.N)
		for _, h := range b.Flow.Blocks[b.Flow.Of[k]].Catches {
			if in[h][code.N] {
				now[code.N] = true
			}
		}
	case op == opIinc:
		now[code.Local] = true
	}
}
