package clr

// A cell of a table is tested twice: whether the table has the row, and whether
// the row has the cell. When the row is a view (rows.go), the second test
// answers both: a row that is not there has no cells. So only the second test is
// made, and the first behind it when it fails, to raise the error that belongs
// to it.

// late is a test of a row that waits for the test of a cell.
type late struct {
	at    int   // the branch that waits
	table *view // where the row is looked for
	row   *row
	fails int      // the block that raises its error
	slots []string // what the variables held there
}

// deferTests finds them. They are kept by both branches.
func (pl *plan) deferTests(b *Body) {
	pl.late = map[int]*late{}
	if len(b.Method.Handlers) > 0 {
		return
	}
	live := b.live(pl)
	for _, block := range b.Flow.Blocks {
		k := block.End - 1
		if _, known := pl.known[k]; known || block.order < 0 {
			continue
		}
		w, index, passes, fails := pl.looksInside(b, k)
		if w == nil || b.Flow.Has(w.loop, b.Flow.Blocks[fails].Start) && b.Flow.Blocks[fails].Loop != nil {
			continue // the loop goes on without the row
		}
		if second, row := pl.cellTest(b, passes, w, index, live[fails]); second >= 0 && pl.late[second] == nil {
			l := &late{at: k, table: w, row: row, fails: fails}
			pl.late[k], pl.late[second] = l, l
			row.waits = true
		}
	}
}

// looksInside tells of a branch that tests an index of a view: where it goes if
// the index is inside, and if not.
func (pl *plan) looksInside(b *Body, k int) (w *view, index *Value, inside, outside int) {
	code := b.Method.Code
	if op := code[k].Op; op != 0x99 && op != 0x9a {
		return nil, nil, 0, 0
	}
	x := Real(b.Values.Takes[k][0])
	if x.Insn < 0 || code[x.Insn].Ref.Name != "outside" || pl.at[x.Insn] == nil {
		return nil, nil, 0, 0
	}
	inside, outside = b.Flow.Of[code[k].Target], b.Flow.Of[k+1]
	if code[k].Op == 0x9a {
		inside, outside = outside, inside
	}
	return pl.at[x.Insn], Real(b.Values.Takes[x.Insn][1]), inside, outside
}

// cellTest follows the way from a block to the test of a cell in the row that
// the table has at index, or returns -1. Nothing may happen on it, nor to the
// variables that kept says are needed where the first test fails.
func (pl *plan) cellTest(b *Body, at int, table *view, index *Value, kept map[int]bool) (int, *row) {
	code, f := b.Method.Code, b.Flow
	for {
		block := f.Blocks[at]
		if len(block.Preds) != 1 {
			return -1, nil
		}
		for k := block.Start; k < block.End-1; k++ {
			switch op := code[k].Op; {
			case op <= 0x11, op >= opIload && op <= opAload, op == 0x85, op == opCheckcast:
			case op >= opIstore && op <= opAstore:
				if kept[code[k].N] {
					return -1, nil
				}
			case code[k].Ref.Class == netArray && (code[k].Ref.Name == "outside" || code[k].Ref.Name == "item" && pl.idle[k]):
			default:
				return -1, nil
			}
		}
		k := block.End - 1
		switch op := code[k].Op; {
		case len(block.Succs) == 1 && (op == opGoto || op >= opIstore && op <= opAstore && !kept[code[k].N]):
			at = block.Succs[0]
			continue
		}
		if _, known := pl.known[k]; known {
			return -1, nil
		}
		w, _, _, _ := pl.looksInside(b, k)
		if w == nil || w.row == nil || w.row.table != table.array || !sameIndex(b, w.row, index) {
			return -1, nil
		}
		return k, w.row
	}
}

func sameIndex(b *Body, r *row, index *Value) bool {
	if index.Insn >= 0 && b.Method.Code[index.Insn].Op == 0x85 {
		index = Real(b.Values.Takes[index.Insn][0])
	}
	return index == r.index
}

// testLate writes the branches that deferTests found.
func (e *emitter) testLate(k int, l *late, it item) {
	_, _, inside, outside := e.plan.looksInside(e.b, k)
	first := k == l.at
	if first {
		l.slots = append(l.slots[:0], e.slots...)
	}
	if e.quiet {
		e.edge(outside)
		e.edge(inside)
		return
	}
	if first {
		e.jump(inside)
		return
	}
	other := e.label()
	e.push(*it.a, it.kind)
	e.push(*it.b, it.kind)
	e.put("bge.un", other)
	e.jump(inside)
	e.put(":", other)
	// Is it the row?
	row := e.label()
	e.push(l.row.kept, "")
	e.putLocal("ldloc", viewKey(l.table, "size"), "i4")
	if l.row.kept.typ == "i8" {
		e.put("conv.u8", "")
	}
	e.put("bge.un", row)
	e.jump(outside)
	e.put(":", row)
	now := e.slots
	e.slots = l.slots
	e.jump(l.fails)
	e.slots = now
}
