package clr

import "slices"

// A table is an array of arrays, and a loop over one of its rows takes the row
// out of it in every round: board.get(i)!!.get(j)!!. When the rule of views.go
// says that it is the same row each time, and that its size and storage stay,
// the loop can keep it like an array from outside.
//
// But the loop may never come to the row, or find that the table has none. So
// the row is looked up before the loop without asking anything of it: where
// there is none, the view is empty. The loop tests the index of the table
// before it uses the row, as it is written, and ends there as the JVM's does.

// row is where a view's array is before its loop.
type row struct {
	table, index *Value
	tableSlot    int
	indexSlot    int // -1 for a constant
	constant     int64
	waits        bool // a test in the loop needs the index (defer.go)
	kept         item // where it is then
}

// rowOf is how to find an array before a loop that takes it out of another one
// inside; nil if that cannot be.
func (b *Body) rowOf(l *Loop, v *Value) *row {
	if v.Insn < 0 {
		return nil
	}
	in := &b.Method.Code[v.Insn]
	switch {
	case in.Ref.Class == netArray && in.Ref.Name == "item":
	case in.Op == opInvokeVirtual && arrayClass(in.Ref.Class) && (in.Ref.Name == "read_slot" || in.Ref.Name == "get"):
	default:
		return nil
	}
	takes := b.Values.Takes[v.Insn]
	r := &row{table: Real(takes[0]), index: Real(takes[1]), indexSlot: -1}
	if !arrayClass(classOf(r.table.Desc)) || !b.Values.outsideOf(l, r.table) {
		return nil
	}
	if r.tableSlot = b.Values.place(l.Header, r.table); r.tableSlot < 0 {
		return nil
	}
	if i := r.index; i.Insn >= 0 && b.Method.Code[i.Insn].Op == 0x85 { // given 64 bits in the loop
		r.index = Real(b.Values.Takes[i.Insn][0])
	}
	if i := r.index; i.Insn >= 0 {
		switch c := &b.Method.Code[i.Insn]; {
		case c.Op >= 0x02 && c.Op <= 0x08:
			r.constant = int64(c.Op) - 3
			return r
		case c.Op == 0x09 || c.Op == 0x0a:
			r.constant = int64(c.Op) - 9
			return r
		case c.Op == 0x10 || c.Op == 0x11:
			r.constant = int64(c.N)
			return r
		}
	}
	if r.indexSlot = b.Values.place(l.Header, r.index); r.indexSlot < 0 || !b.Values.outsideOf(l, r.index) {
		return nil
	}
	return r
}

// joinRows makes one view of those of the same row in the same loop, which the
// rounds of a loop that is written out take out of the table one by one. A row
// that such a loop takes once is not worth a view.
func (pl *plan) joinRows() {
	type place struct {
		l            *Loop
		table, index *Value
		constant     int64
	}
	first := map[place]*view{}
	joined := map[*view]*view{}
	uses := map[*view]int{}
	for _, w := range pl.views {
		joined[w] = w
		if w.row == nil {
			continue
		}
		at := place{w.loop, w.row.table, w.row.index, w.row.constant}
		if w.row.indexSlot < 0 {
			at.index = nil
		}
		if have := first[at]; have != nil {
			have.twins = append(have.twins, w.array)
			joined[w] = have
		} else {
			first[at] = w
		}
	}
	for k, w := range pl.at {
		pl.at[k] = joined[w]
		uses[joined[w]]++
	}
	keeps := func(w *view) bool {
		return joined[w] == w && (w.row == nil || !w.loop.Once || uses[w] > 2)
	}
	for k, w := range pl.at {
		if !keeps(w) {
			delete(pl.at, k)
		}
	}
	pl.views = slices.DeleteFunc(pl.views, func(w *view) bool { return !keeps(w) })
	for header, views := range pl.entry {
		pl.entry[header] = slices.DeleteFunc(views, func(w *view) bool { return !keeps(w) })
	}
}

// slots are the variables that a view needs before its loop.
func (w *view) slots() []int {
	if w.row == nil {
		return []int{w.slot}
	}
	if w.row.indexSlot < 0 {
		return []int{w.row.tableSlot}
	}
	return []int{w.row.tableSlot, w.row.indexSlot}
}

// unread finds rows that only views use: the loop need not load them.
func (pl *plan) unread(b *Body) {
	rows := map[*Value]bool{}
	for _, w := range pl.views {
		for _, v := range append([]*Value{w.array}, w.twins...) {
			if w.row != nil && b.Method.Code[v.Insn].Ref.Class == netArray {
				rows[v] = true
			}
		}
	}
	if len(rows) == 0 {
		return
	}
	for k, takes := range b.Values.Takes {
		if moves(b.Method.Code[k].Op) {
			continue
		}
		for i, v := range takes {
			if w := pl.at[k]; i > 0 || w == nil || w.row == nil || w.array != Real(v) && !slices.Contains(w.twins, Real(v)) {
				delete(rows, Real(v))
			}
		}
	}
	for c := range b.used() {
		for _, v := range c.In {
			delete(rows, Real(v))
		}
	}
	pl.idle = map[int]bool{}
	for v := range rows {
		pl.idle[v.Insn] = true
	}
}

// moves reports an instruction that only puts a value somewhere else.
func moves(op byte) bool {
	return op >= opIload && op <= opAload || op >= opIstore && op <= opAstore || op == opCheckcast
}

// used are the choices that an instruction takes, if only through another one.
// The others stand where ways meet and a variable is left over.
func (b *Body) used() map[*Value]bool {
	found := map[*Value]bool{}
	var take func(v *Value)
	take = func(v *Value) {
		if v = Real(v); !v.choice() || found[v] {
			return
		}
		found[v] = true
		for _, in := range v.In {
			take(in)
		}
	}
	for k, takes := range b.Values.Takes {
		if moves(b.Method.Code[k].Op) {
			continue
		}
		for _, v := range takes {
			take(v)
		}
	}
	return found
}

// indexOf is where a row is in its table.
func (e *emitter) indexOf(r *row) item {
	if r.indexSlot < 0 {
		return item{typ: "i4", n: r.constant}
	}
	return item{typ: e.slots[r.indexSlot], form: inSlot, n: int64(r.indexSlot)}
}

// tableOf is a view of the table of a row that exists when the row's is made.
func (pl *plan) tableOf(w *view) *view {
	for _, t := range pl.views {
		if t.row == nil && t.array == w.row.table && (t.loop == w.loop || t.loop.Blocks[w.loop.Header]) {
			return t
		}
	}
	return nil
}

// enterRow makes the view of a row before its loop.
func (e *emitter) enterRow(w *view) {
	r := w.row
	table, typ := e.l.table.class(classOf(r.table.Desc)), e.l.table.class(w.class)
	none, done := e.label(), e.label()
	index := e.indexOf(r)
	data, count := viewKey(w, "table"), "count"
	if t := e.plan.tableOf(w); t != nil {
		data, count = viewKey(t, "data"), viewKey(t, "size")
	} else {
		e.push(item{typ: e.slots[r.tableSlot], form: inSlot, n: int64(r.tableSlot)}, table)
		e.putLocal("ldloca", count, "i4")
		e.callRuntime(table, "view", true, []string{table, "&i4"})
		e.putLocal("stloc", data, "&"+element(table))
	}
	if r.kept = index; r.waits && index.form == inSlot {
		r.kept = item{typ: index.typ, form: inTemp, key: viewKey(w, "index")}
		e.push(index, "")
		e.putLocal("stloc", r.kept.key, r.kept.typ)
	}
	e.push(index, "")
	e.putLocal("ldloc", count, "i4")
	if index.typ == "i8" {
		e.put("conv.u8", "")
	}
	e.put("bge.un", none)
	e.putLocal("ldloc", data, "&"+element(table))
	e.push(index, "")
	e.put("conv.u", "")
	e.put("sizeof", element(table))
	e.put("mul", "")
	e.put("add", "")
	e.put("ldobj", element(table))
	e.put("br", done)
	e.put(":", none)
	e.put("ldnull", "")
	e.put(":", done)
	e.putLocal("stloc", viewKey(w, "array"), typ)
	e.look(w) // empty for null
}
