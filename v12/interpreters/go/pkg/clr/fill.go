package clr

import "strconv"

// A loop that appends to an array reads in each push the size that the one
// before has just stored, and the processor waits for it. So such a loop keeps
// the storage and the size in two variables of its own. A push still stores the
// size in the array, so whoever looks at the array finds it as ever; behind
// everything else that could change it, the two are taken again.

// filler is an array that a loop appends to.
type filler struct {
	id    int
	loop  *Loop
	array *Value
	class string
	slot  int // where the array is when the loop is entered
}

// isPush reports an instruction that appends an item to an array.
func isPush(in *Insn) bool {
	return in.Op == opInvokeVirtual && arrayClass(in.Ref.Class) && in.Ref.Name == "push"
}

// fillers finds the loops, the outermost that may for each push.
func (pl *plan) fillers(p *Program, b *Body) {
	pl.pushes, pl.fills, pl.refill = map[int]*filler{}, map[int][]*filler{}, map[int][]*filler{}
	type key struct {
		l *Loop
		v *Value
	}
	checks := map[*Loop]*loopCheck{}
	have := map[key]*filler{}
	again := map[key][]int{}
	usable := func(l *Loop, v *Value, class string) *filler {
		at := key{l, v}
		w, ok := have[at]
		if ok {
			return w
		}
		have[at] = nil
		if !b.Values.outsideOf(l, v) {
			return nil
		}
		slot := b.Values.place(l.Header, v)
		if slot < 0 {
			return nil
		}
		if checks[l] == nil {
			checks[l] = p.check(b, l)
		}
		c := checks[l]
		for i, k := range c.at {
			if isPush(&b.Method.Code[k]) && Real(b.Values.Takes[k][0]) == v || c.touches(i, v) == "" {
				continue
			}
			// In each round that costs what it saves; and what a call did before it
			// failed would be missed by a handler in the loop.
			block := b.Flow.Of[k]
			if b.Flow.eachRound(l, block) || len(b.Flow.Blocks[block].Catches) > 0 {
				return nil
			}
			again[at] = append(again[at], k)
		}
		have[at] = &filler{loop: l, array: v, class: class, slot: slot}
		return have[at]
	}
	used := map[*filler]bool{}
	for k := range b.Method.Code {
		block := b.Flow.Blocks[b.Flow.Of[k]]
		if block.order < 0 || block.Loop == nil || !isPush(&b.Method.Code[k]) {
			continue
		}
		v := Real(b.Values.Takes[k][0])
		var best *filler
		for l := block.Loop; l != nil; l = l.Parent {
			if w := usable(l, v, b.Method.Code[k].Ref.Class); w != nil {
				best = w
			}
		}
		if best == nil {
			continue
		}
		pl.pushes[k] = best
		if used[best] {
			continue
		}
		used[best] = true
		best.id = len(used)
		pl.fills[best.loop.Header] = append(pl.fills[best.loop.Header], best)
		for _, k := range again[key{best.loop, v}] {
			if n := len(pl.refill[k]); n == 0 || pl.refill[k][n-1] != best {
				pl.refill[k] = append(pl.refill[k], best)
			}
		}
	}
}

// eachRound reports a block that every whole round of a loop runs.
func (f *Flow) eachRound(l *Loop, block int) bool {
	for _, p := range f.Blocks[l.Header].Preds {
		if l.Blocks[p] && !f.Dominates(block, p) {
			return false
		}
	}
	return true
}

func fillKey(w *filler, part string) string { return "f" + strconv.Itoa(w.id) + part }

// beginFill takes an array that a loop appends to, before the loop.
func (e *emitter) beginFill(w *filler) {
	typ := e.l.table.class(w.class)
	e.push(item{typ: e.slots[w.slot], form: inSlot, n: int64(w.slot)}, typ)
	e.putLocal("stloc", fillKey(w, "array"), typ)
	e.takeFill(w)
}

// takeFill takes its storage and its size.
func (e *emitter) takeFill(w *filler) {
	typ := e.l.table.class(w.class)
	e.putLocal("ldloc", fillKey(w, "array"), typ)
	e.putLocal("ldloca", "count", "i4")
	e.callRuntime(typ, "filling", true, []string{typ, "&i4"})
	e.putLocal("stloc", fillKey(w, "data"), "[]"+element(typ))
	e.putLocal("ldloc", "count", "i4")
	e.putLocal("stloc", fillKey(w, "size"), "i4")
}

// fill appends an item.
func (e *emitter) fill(w *filler, in *Insn, args []item) {
	typ := e.l.table.class(w.class)
	elem := element(typ)
	grow, done := e.label(), e.label()
	place := func(name string) {
		e.putLocal("ldloc", fillKey(w, "data"), "[]"+elem)
		e.putLocal("ldloc", fillKey(w, "size"), "i4")
		e.callRuntime(typ, name, true, []string{"[]" + elem, "i4"})
	}
	place("fits")
	e.put("brfalse", grow)
	place("free")
	e.pushStored(args[1], elem)
	e.put("stobj", elem)
	e.putLocal("ldloc", fillKey(w, "size"), "i4")
	e.integerOf("i4", 1)
	e.put("add", "")
	e.putLocal("stloc", fillKey(w, "size"), "i4")
	e.putLocal("ldloc", fillKey(w, "array"), typ)
	e.putLocal("ldloc", fillKey(w, "size"), "i4")
	e.put("stfld", typ+" size i4")
	e.put("br", done)
	e.put(":", grow)
	e.runtimeCall(typ, "", "push", false, args, in.Ref.Desc)
	e.takeFill(w)
	for _, other := range e.plan.views {
		if other.class == w.class && e.b.Flow.Has(other.loop, e.at) {
			e.look(other) // it may be a view of this array
		}
	}
	e.put(":", done)
}
