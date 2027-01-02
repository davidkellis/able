package clr

import "strconv"

// An array that no loop keeps (plan.go) is looked at where it is used. The
// test of an index and the use behind it look once: the test compares with the
// size, the use with the length of the storage it took then. Between the two
// nothing can happen, and another task that gives the array other storage does
// not change what was looked at. Two comparisons that the processor guesses
// cost less than finding the smaller of the two numbers first.

// probes finds the uses of arrays that stand directly behind the test of their
// index, with that test.
func (pl *plan) probes(b *Body) {
	pl.probe = map[int]int{}
	for k := range b.Method.Code {
		in := &b.Method.Code[k]
		if in.Ref.Class != netArray || in.Ref.Name != "item" && in.Ref.Name != "put" || pl.at[k] != nil {
			continue
		}
		block := b.Flow.Blocks[b.Flow.Of[k]]
		if block.order < 0 || len(block.Preds) != 1 || !b.onlyLoads(block.Start, k) {
			continue
		}
		before := b.Flow.Blocks[block.Preds[0]]
		branch := &b.Method.Code[before.End-1]
		test := before.End - 2
		if branch.Op != 0x9a || b.Flow.Of[branch.Target] == block.Index || test < before.Start {
			continue
		}
		if t := &b.Method.Code[test]; t.Ref.Class != netArray || t.Ref.Name != "outside" || pl.at[test] != nil {
			continue
		}
		if x, y := b.Values.Takes[test], b.Values.Takes[k]; Real(x[0]) == Real(y[0]) && Real(x[1]) == Real(y[1]) {
			pl.probe[k], pl.probe[test] = test, test
		}
	}
}

func (b *Body) onlyLoads(from, to int) bool {
	for k := from; k < to; k++ {
		if op := b.Method.Code[k].Op; op != 0 && op != opCheckcast && !(op >= opIload && op <= opAload) {
			return false
		}
	}
	return true
}

// lookOnce takes the storage and the size of an array for the test at k and the use
// behind it. It returns the size, as a number of a kind. The storage may be
// shorter if another task changes the array.
func (e *emitter) lookOnce(k int, typ string, array item, kind string) item {
	e.push(array, typ)
	e.putLocal("ldloca", "count", "i4")
	e.callRuntime(typ, "storage", true, []string{typ, "&i4"})
	e.putLocal("stloc", probeKey(k), "[]"+element(typ))
	e.putLocal("ldloc", "count", "i4")
	if kind == "i8" {
		e.put("conv.u8", "")
	}
	return e.temp(kind)
}

func probeKey(k int) string { return "p" + strconv.Itoa(k) }
