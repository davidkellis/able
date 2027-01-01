package clr

import "sort"

// Block is a run of instructions that is entered at its first only.
type Block struct {
	Index, Start, End int // instructions; End is exclusive
	Succs, Preds      []int
	Catches           []int // the handlers that cover it
	idom              int
	order             int // in reverse postorder; -1 when nothing reaches it
	Loop              *Loop
}

// Loop is a natural loop: the blocks from which its header is reached again
// without leaving it. Loops with the same header are one. The rounds of a loop
// that is written out (unroll.go) stay a loop that runs once.
type Loop struct {
	Header int
	Once   bool
	Blocks map[int]bool
	Parent *Loop
	Depth  int
}

// Flow is the control flow of a method.
type Flow struct {
	Method *Method
	Blocks []*Block
	Loops  []*Loop // inner ones first
	Of     []int   // the block of each instruction
	post   []int   // reverse postorder
}

func jumps(op byte) bool {
	return op >= 0x99 && op <= 0xa6 || op == opIfNull || op == opIfNonNull || op == opGoto || op == opTwice
}

// ends reports instructions that nothing follows.
func ends(op byte) bool {
	return op == opGoto || op == opTableSwitch || op == opLookupSwitch || op >= 0xac && op <= opReturn || op == opAthrow
}

func NewFlow(m *Method) *Flow {
	f := &Flow{Method: m, Of: make([]int, len(m.Code))}
	leader := make([]bool, len(m.Code)+1)
	leader[0] = true
	for i := range m.Code {
		in := &m.Code[i]
		if jumps(in.Op) || in.Op == opOnce {
			leader[in.Target] = true
		}
		for _, t := range in.Targets {
			leader[t] = true
		}
		if jumps(in.Op) || ends(in.Op) || in.Op == opOnce {
			leader[i+1] = true
		}
	}
	for _, h := range m.Handlers {
		leader[h.Start], leader[h.End], leader[h.At] = true, true, true
	}
	for i := range m.Code {
		if leader[i] {
			f.Blocks = append(f.Blocks, &Block{Index: len(f.Blocks), Start: i, idom: -1, order: -1})
		}
		b := f.Blocks[len(f.Blocks)-1]
		b.End, f.Of[i] = i+1, b.Index
	}
	for _, b := range f.Blocks {
		last := &m.Code[b.End-1]
		add := func(to int) {
			for _, s := range b.Succs {
				if s == to {
					return
				}
			}
			b.Succs = append(b.Succs, to)
		}
		if jumps(last.Op) {
			add(f.Of[last.Target])
		}
		for _, t := range last.Targets {
			add(f.Of[t])
		}
		if !ends(last.Op) && b.End < len(m.Code) {
			add(f.Of[b.End])
		}
		for _, h := range m.Handlers {
			if b.Start >= h.Start && b.Start < h.End {
				b.Catches = append(b.Catches, f.Of[h.At])
				add(f.Of[h.At])
			}
		}
	}
	f.number()
	for _, b := range f.Blocks {
		if b.order >= 0 {
			for _, s := range b.Succs {
				f.Blocks[s].Preds = append(f.Blocks[s].Preds, b.Index)
			}
		}
	}
	f.dominators()
	f.loops()
	return f
}

func (f *Flow) number() {
	type visit struct{ block, next int }
	seen := make([]bool, len(f.Blocks))
	stack := []visit{{0, 0}}
	seen[0] = true
	var post []int
	for len(stack) > 0 {
		top := &stack[len(stack)-1]
		b := f.Blocks[top.block]
		if top.next < len(b.Succs) {
			s := b.Succs[top.next]
			top.next++
			if !seen[s] {
				seen[s] = true
				stack = append(stack, visit{s, 0})
			}
			continue
		}
		post = append(post, top.block)
		stack = stack[:len(stack)-1]
	}
	for i := len(post) - 1; i >= 0; i-- {
		f.Blocks[post[i]].order = len(f.post)
		f.post = append(f.post, post[i])
	}
}

func (f *Flow) dominators() {
	f.Blocks[0].idom = 0
	for changed := true; changed; {
		changed = false
		for _, i := range f.post[1:] {
			b := f.Blocks[i]
			idom := -1
			for _, p := range b.Preds {
				if f.Blocks[p].idom < 0 {
					continue
				}
				if idom < 0 {
					idom = p
					continue
				}
				x, y := p, idom
				for x != y {
					for f.Blocks[x].order > f.Blocks[y].order {
						x = f.Blocks[x].idom
					}
					for f.Blocks[y].order > f.Blocks[x].order {
						y = f.Blocks[y].idom
					}
				}
				idom = x
			}
			if idom != b.idom {
				b.idom, changed = idom, true
			}
		}
	}
}

// Dominates reports whether every way to b leads through a.
func (f *Flow) Dominates(a, b int) bool {
	for {
		if a == b {
			return true
		}
		if b == 0 || f.Blocks[b].idom < 0 {
			return false
		}
		b = f.Blocks[b].idom
	}
}

func (f *Flow) loops() {
	byHeader := map[int]*Loop{}
	for _, i := range f.post {
		backs := f.Blocks[i].Succs
		last := &f.Method.Code[f.Blocks[i].End-1]
		if last.Op == opOnce {
			backs = []int{f.Of[last.Target]}
		}
		for _, s := range backs {
			if !f.Dominates(s, i) {
				continue
			}
			loop := byHeader[s]
			if loop == nil {
				loop = &Loop{Header: s, Blocks: map[int]bool{s: true}, Once: last.Op == opOnce}
				byHeader[s] = loop
				f.Loops = append(f.Loops, loop)
			}
			work := []int{i}
			for len(work) > 0 {
				b := work[len(work)-1]
				work = work[:len(work)-1]
				if loop.Blocks[b] {
					continue
				}
				loop.Blocks[b] = true
				work = append(work, f.Blocks[b].Preds...)
			}
		}
	}
	sort.SliceStable(f.Loops, func(i, j int) bool { return len(f.Loops[i].Blocks) < len(f.Loops[j].Blocks) })
	for i, loop := range f.Loops {
		for _, outer := range f.Loops[i+1:] {
			if outer.Blocks[loop.Header] && outer != loop {
				loop.Parent = outer
				break
			}
		}
		for b := range loop.Blocks {
			if f.Blocks[b].Loop == nil {
				f.Blocks[b].Loop = loop
			}
		}
	}
	for i := len(f.Loops) - 1; i >= 0; i-- {
		if p := f.Loops[i].Parent; p != nil {
			f.Loops[i].Depth = p.Depth + 1
		}
	}
}

// Has reports whether the loop holds the instruction.
func (f *Flow) Has(l *Loop, insn int) bool { return l.Blocks[f.Of[insn]] }

// Reaches reports whether control can come from block a to block b without
// passing through block without.
func (f *Flow) Reaches(a, b, without int) bool {
	seen := map[int]bool{}
	work := append([]int(nil), f.Blocks[a].Succs...)
	for len(work) > 0 {
		i := work[len(work)-1]
		work = work[:len(work)-1]
		if seen[i] || i == without {
			continue
		}
		if i == b {
			return true
		}
		seen[i] = true
		work = append(work, f.Blocks[i].Succs...)
	}
	return false
}
