package clr

import "strings"

// The rule "look at an array once" (v12/design/clr-backend.md): a loop may keep
// the storage and the size of an array it uses, taken before it, if
//
//   - the array is the same one in every round: made or chosen outside the loop,
//     or held by a field that nothing in the loop may write;
//   - nothing in the loop may change the size or the storage of that array, or
//     of one that may be the same;
//   - nothing in the loop may receive from another task: only then can a change
//     made elsewhere be ordered before a use here (spec 12.1.1).
//
// A write one behind the end grows the array on a path of its own, after which
// the program looks again; that is no obstacle.

// Use is one place in a loop that uses elements of an array.
type Use struct {
	Insn  int
	Array *Value
	Why   string // why the array has to be looked at each time; "" if it need not be
}

// Why, by kind. The cause follows behind a colon.
const (
	WhyOther   = "another array each round"
	WhyField   = "the field that holds the array may change"
	WhyGrows   = "the loop changes the size of this array"
	WhyAlias   = "the loop changes the size of an array that may be the same"
	WhyCall    = "a call may change the size"
	WhySync    = "the loop waits for other tasks"
	WhyUnknown = "a call of code nobody knows"
)

// LoopUses are the uses in a loop, those in loops inside it excepted, and the
// places where it makes an array longer or shorter.
func (p *Program) LoopUses(b *Body, l *Loop) (uses []Use, resizes int) {
	f := b.Flow
	c := p.check(b, l)
	for i, e := range c.effects {
		if f.Blocks[f.Of[c.at[i]]].Loop != l {
			continue
		}
		for v := range e.Values {
			if arrayClass(classOf(v.Desc)) && b.Method.Code[c.at[i]].Ref.Name != "<init>" {
				resizes++
			}
		}
	}
	for i := range f.Blocks {
		if !l.Blocks[i] || f.Blocks[i].Loop != l {
			continue
		}
		for k := f.Blocks[i].Start; k < f.Blocks[i].End; k++ {
			if v := p.Access(b, k); v != nil {
				v = Real(v)
				uses = append(uses, Use{k, v, c.why(v)})
			}
		}
	}
	return uses, resizes
}

// check collects what a loop does.
func (p *Program) check(b *Body, l *Loop) *loopCheck {
	c := &loopCheck{p: p, b: b, l: l}
	for i := range b.Flow.Blocks {
		if !l.Blocks[i] {
			continue
		}
		for k := b.Flow.Blocks[i].Start; k < b.Flow.Blocks[i].End; k++ {
			p.effectOf(b, k, func(e *CallEffect) {
				if len(e.Values) > 0 || len(e.Resizes) > 0 || len(e.Stores) > 0 || len(e.Writes) > 0 || e.Syncs != "" || e.Unknown != "" {
					c.effects, c.at = append(c.effects, e), append(c.at, k)
				}
			})
		}
	}
	return c
}

type loopCheck struct {
	p       *Program
	b       *Body
	l       *Loop
	effects []*CallEffect
	at      []int
	pushes  map[int]*filler
}

func (c *loopCheck) why(v *Value) string {
	if why := c.changes(v, 0); why != "" {
		return why
	}
	for i := range c.effects {
		if why := c.touches(i, v); why != "" {
			return why
		}
	}
	return ""
}

// onlyGrows reports an array that is there before a loop, that the loop only
// reads and writes items of, and that nothing changes but pushes to another
// array, which may be the same one. An index beyond the size that a view has is
// looked for in the array itself, so more items do no harm; when the storage is
// replaced, the push looks at the view again (fill.go).
func (c *loopCheck) onlyGrows(v *Value) bool {
	if !c.b.Values.outsideOf(c.l, v) {
		return false
	}
	for i, k := range c.at {
		if why := c.touches(i, v); why != "" && (c.pushes[k] == nil || c.pushes[k].array == v || !strings.HasPrefix(why, WhyAlias)) {
			return false
		}
	}
	code := c.b.Method.Code
	for i := range c.b.Flow.Blocks {
		if !c.l.Blocks[i] {
			continue
		}
		for k := c.b.Flow.Blocks[i].Start; k < c.b.Flow.Blocks[i].End; k++ {
			if !arrayUse(&code[k]) || Real(c.b.Values.Takes[k][0]) != v {
				continue
			}
			switch code[k].Ref.Name {
			case "read_slot", "write_slot", "get", "set":
			default:
				return false
			}
		}
	}
	return true
}

// touches says why one of the effects may give an array other storage or
// another size; "" if it may not.
func (c *loopCheck) touches(i int, v *Value) string {
	e, class := c.effects[i], classOf(v.Desc)
	if e.Syncs != "" {
		return WhySync + ": " + e.Syncs
	}
	if e.Unknown != "" {
		return WhyUnknown + ": " + e.Unknown
	}
	for other, why := range e.Values {
		if other == v {
			return WhyGrows + ": " + why
		}
		if oc := classOf(other.Desc); (oc == class || !arrayClass(oc)) && c.mayBe(other, v) {
			return WhyAlias + ": " + why
		}
	}
	for changed, why := range e.Resizes {
		// An array that the callee knew only as an object may be any.
		if (changed == class || !arrayClass(changed)) && !c.private(v, c.at[i]) {
			return WhyCall + ": " + why
		}
	}
	return ""
}

// changes says why a value may differ between rounds; "" if it may not.
func (c *loopCheck) changes(v *Value, depth int) string {
	v = Real(v)
	switch {
	case v.Param >= 0:
		return ""
	case v.choice():
		if !c.l.Blocks[v.Block] {
			return ""
		}
		return WhyOther + ": chosen in the loop"
	case !c.b.Flow.Has(c.l, v.Insn):
		return ""
	case depth > 12:
		return WhyOther + ": too deep"
	}
	in, takes := &c.b.Method.Code[v.Insn], c.b.Values.Takes[v.Insn]
	inputs := func() string {
		for _, t := range takes {
			if why := c.changes(t, depth+1); why != "" {
				return why
			}
		}
		return ""
	}
	switch op := in.Op; {
	case op <= opLdc, op >= 0x60 && op <= 0x83, op >= 0x85 && op <= 0x98, op == opFlag:
		return inputs()
	case op == opGetfield || op == opGetstatic:
		if why := inputs(); why != "" {
			return why
		}
		if in.Ref.Class == "able/prog/Outcome" {
			return ""
		}
		for _, e := range c.effects {
			if why := e.Writes[in.Ref.Class+"."+in.Ref.Name]; why != "" {
				return WhyField + ": " + why
			}
			if e.Syncs != "" {
				return WhySync + ": " + e.Syncs
			}
			if e.Unknown != "" {
				return WhyUnknown + ": " + e.Unknown
			}
		}
		return ""
	case op >= opInvokeVirtual && op <= opInvokeStatic:
		array := c.p.Access(c.b, v.Insn)
		if array == nil {
			if in.Ref.Class == "able/prog/Numerics" || in.Ref.Class == "java/lang/Math" {
				return inputs()
			}
			if targets, _ := c.p.Targets(c.b, in); len(targets) == 1 && c.p.fresh(c.b, v) {
				return WhyOther + ": made in the loop"
			}
			return WhyOther + ": result of " + in.Ref.Name
		}
		if why := inputs(); why != "" {
			if strings.HasPrefix(why, WhyOther) {
				return WhyOther + ": element of an array"
			}
			return why
		}
		class := classOf(array.Desc)
		for _, e := range c.effects {
			if why := e.Stores[class]; why != "" {
				return WhyOther + ": element that may be replaced, " + why
			}
		}
		if why := c.why(Real(array)); why != "" {
			return why
		}
		return ""
	case op == opNew:
		return WhyOther + ": made in the loop"
	}
	return WhyOther + ": computed in the loop"
}

// mayBe reports whether two values of a class may be the same object.
func (c *loopCheck) mayBe(a, b *Value) bool {
	same := false
	c.p.sources(a, map[*Value]bool{}, func(x *Value) {
		c.p.sources(b, map[*Value]bool{}, func(y *Value) {
			same = same || c.onesMayBe(x, y)
		})
	})
	return same
}

func (c *loopCheck) onesMayBe(x, y *Value) bool {
	if x == y {
		return true
	}
	fx, fy := c.p.fresh(c.b, x), c.p.fresh(c.b, y)
	switch {
	case fx && fy:
		return false
	case fx:
		return y.Param < 0 && c.keptBefore(x, y)
	case fy:
		return x.Param < 0 && c.keptBefore(y, x)
	}
	return true
}

// keptBefore reports whether a new object may have been stored somewhere, and
// other may have been read from there.
func (c *loopCheck) keptBefore(made, other *Value) bool {
	f := c.b.Flow
	if other.Insn < 0 {
		return true
	}
	found := false
	for k := range c.b.Method.Code {
		if found || f.Blocks[f.Of[k]].order < 0 {
			continue
		}
		c.p.effectOf(c.b, k, func(e *CallEffect) {
			for _, v := range e.Kept {
				c.p.sources(v, map[*Value]bool{}, func(s *Value) {
					if s == made && c.still(made, k, other.Insn) {
						found = true
					}
				})
			}
		})
	}
	return found
}

// still reports whether control can come from one instruction to another while
// made is the same object, not a newer one of the same place.
func (c *loopCheck) still(made *Value, from, to int) bool {
	f := c.b.Flow
	if f.Of[from] == f.Of[to] && from < to && !(from < made.Insn && made.Insn < to) {
		return true
	}
	without := f.Of[made.Insn]
	if without == f.Of[to] && to < made.Insn {
		without = -1
	}
	return f.Reaches(f.Of[from], f.Of[to], without)
}

// private reports an array that no one but this method knows when instruction
// at runs, so that a call there cannot reach it.
func (c *loopCheck) private(v *Value, at int) bool {
	all := true
	c.p.sources(v, map[*Value]bool{}, func(s *Value) {
		if !c.p.fresh(c.b, s) {
			all = false
			return
		}
		f := c.b.Flow
		for k := range c.b.Method.Code {
			if !all || f.Blocks[f.Of[k]].order < 0 {
				continue
			}
			c.p.effectOf(c.b, k, func(e *CallEffect) {
				for _, kept := range e.Kept {
					c.p.sources(kept, map[*Value]bool{}, func(x *Value) {
						if x == s && (k == at || c.still(s, k, at)) {
							all = false
						}
					})
				}
			})
		}
	})
	return all
}
