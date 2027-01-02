package clr

import (
	"slices"
	"strings"
)

// This file changes the code of methods before it is translated: short
// functions go into their callers, and a branch on something the way there has
// decided is not taken twice.

// A target inside a replacement: here(j) is its instruction j, and its length
// names what follows it.
func here(j int) int { return -2 - j }

// rewrite replaces instructions. with returns what stands for instruction i,
// and false to keep it. Jumps to i lead to its replacement.
func (m *Method) rewrite(with func(i int) ([]Insn, bool)) bool {
	var code []Insn
	var from []int // where a replacement starts; -1 for what was kept
	at := make([]int, len(m.Code)+1)
	changed := false
	for i := range m.Code {
		at[i] = len(code)
		if new, ok := with(i); ok {
			changed = true
			start := len(code)
			for _, in := range new {
				in.PC = m.Code[i].PC
				if in.Site == 0 {
					in.Site = m.Code[i].Site
				}
				code, from = append(code, in), append(from, start)
			}
			continue
		}
		in := m.Code[i]
		in.Targets = append([]int(nil), in.Targets...)
		code, from = append(code, in), append(from, -1)
	}
	if !changed {
		return false
	}
	at[len(m.Code)] = len(code)
	move := func(t, start int) int {
		if t <= -2 {
			return start + (-2 - t)
		}
		return at[t]
	}
	for i := range code {
		in := &code[i]
		if in.Target != -1 {
			in.Target = move(in.Target, from[i])
		}
		for k, t := range in.Targets {
			in.Targets[k] = move(t, from[i])
		}
	}
	var handlers []Handler
	for _, h := range m.Handlers {
		h = Handler{at[h.Start], at[h.End], at[h.At], h.Catch}
		if h.Start < h.End {
			handlers = append(handlers, h)
		}
	}
	for i := range m.Lines {
		m.Lines[i].Insn = at[m.Lines[i].Insn]
	}
	m.Code, m.Handlers = code, handlers
	return true
}

func (m *Method) slots(n int) int {
	m.MaxLocals += n
	return m.MaxLocals - n
}

func insn(op byte, n int) Insn { return Insn{Op: op, N: n, Target: -1} }

func jump(op byte, to int) Insn { return Insn{Op: op, Target: to} }

func call(op byte, class, name, desc string) Insn {
	return Insn{Op: op, Ref: Ref{class, name, desc}, Target: -1}
}

func slotsOf(desc string) int {
	if wide(desc) {
		return 2
	}
	return 1
}

// loadOp is the instruction that loads a local variable; its store is 0x21 more.
func loadOp(desc string) byte {
	switch desc[0] {
	case 'J':
		return opIload + 1
	case 'F':
		return opIload + 2
	case 'D':
		return opIload + 3
	case 'L', '[':
		return opAload
	}
	return opIload
}

func load(desc string, slot int) Insn  { return insn(loadOp(desc), slot) }
func store(desc string, slot int) Insn { return insn(loadOp(desc)+0x21, slot) }

// stored is code that stores the arguments of a call, and their places.
func (m *Method) stored(args []string) (code []Insn, slots []int) {
	slots = make([]int, len(args))
	for i, a := range args {
		slots[i] = m.slots(slotsOf(a))
	}
	for i := len(args) - 1; i >= 0; i-- {
		code = append(code, store(args[i], slots[i]))
	}
	return code, slots
}

// openArrays expands the operations on arrays whose result tells success from
// failure, so that the branch on it is the test of the index.
func (m *Method) openArrays() bool {
	return m.rewrite(func(i int) ([]Insn, bool) {
		in := &m.Code[i]
		if in.Op != opInvokeVirtual || !arrayClass(in.Ref.Class) || in.Ref.Name != "set_result" && in.Ref.Name != "get_option" {
			return nil, false
		}
		args, result := params(in.Ref.Desc)
		array := descOf(in.Ref.Class)
		code, at := m.stored(append([]string{array}, args...))
		code = append(code, load(array, at[0]), load("J", at[1]),
			call(opInvokeStatic, netArray, "outside", "("+array+"J)Z"))
		test := len(code)
		code = append(code, Insn{}, load(array, at[0]), load("J", at[1]))
		class := classOf(result)
		if in.Ref.Name == "set_result" {
			unit := "Lable/prog/Unit;"
			code = append(code, load(args[1], at[2]), call(opInvokeStatic, netArray, "put", "("+array+"J"+args[1]+")V"),
				call(opGetstatic, classOf(unit), "INSTANCE", unit), call(opInvokeStatic, class, "success", "("+unit+")"+result))
		} else {
			elem := m.Class.elementOf(in.Ref.Class)
			code = append(code, call(opInvokeStatic, netArray, "item", "("+array+"J)"+elem), call(opInvokeStatic, class, "success", "("+elem+")"+result))
		}
		out := len(code)
		code = append(code, Insn{})
		code[test] = jump(0x9a, here(len(code)))
		if in.Ref.Name == "set_result" {
			code = append(code, load(array, at[0]), load("J", at[1]), load(args[1], at[2]), *in)
		} else {
			code = append(code, call(opInvokeStatic, class, "nil", "()"+result))
		}
		code[out] = jump(opGoto, here(len(code)))
		return code, true
	})
}

// elementOf is the descriptor of an array's elements, as its methods take them.
func (c *Class) elementOf(array string) string {
	for _, m := range c.program.Classes[array].Methods {
		if m.Name == "read_slot" {
			_, elem := params(m.Desc)
			return elem
		}
	}
	return "Ljava/lang/Object;"
}

const outcome = "able/prog/Outcome"

// inlined reports a function short enough to go into its callers.
func inlined(m *Method, b *Body, limit int) bool {
	if m == nil || b == nil || m.Class.Source != "" || m.Access&0x0020 != 0 || len(m.Handlers) > 0 || len(b.Flow.Loops) > 0 || m.Name[0] == '<' || arrayClass(m.Class.Name) {
		return false
	}
	size, rare, returns := 0, 0, false
	for k := range m.Code {
		if b.Flow.Blocks[b.Flow.Of[k]].order < 0 {
			continue
		}
		op := m.Code[k].Op
		if op >= 0xac && op <= opReturn {
			returns = true
			if want := 1; b.Values.Depth[k] != want && op != opReturn || b.Values.Depth[k] != 0 && op == opReturn {
				return false
			}
		}
		if op != 0 && op != opGoto && op != opCheckcast {
			if b.fails(b.Flow.Of[k]) {
				rare++
			} else {
				size++
			}
		}
	}
	return returns && size <= limit && rare <= 2*limit
}

// fails reports a block that makes or raises an error: it runs seldom, and the
// JIT puts it out of the way.
func (b *Body) fails(block int) bool {
	at := b.Flow.Blocks[block]
	for k := at.Start; k < at.End; k++ {
		in := &b.Method.Code[k]
		if in.Op == opAthrow || in.Op == opInvokeStatic && strings.HasPrefix(in.Ref.Class, netPackage) && in.Ref.Name == "failure" {
			return true
		}
	}
	return false
}

const (
	inlineSize = 48
	loopSize   = 120 // in a loop of a method that got direct calls
	callerSize = 6000
)

// inline puts short functions into m. state tells which methods are finished,
// and keeps a function out of itself.
func (p *Program) inline(m *Method, state map[*Method]int) error {
	if state[m] != 0 {
		return nil
	}
	state[m] = 1
	b := p.Bodies[m]
	if b == nil {
		return nil
	}
	m.Class.program = p
	limit := func(i int) int {
		if p.longer[m] && b.Flow.Blocks[b.Flow.Of[i]].Loop != nil {
			return loopSize
		}
		return inlineSize
	}
	self := p.itself(m, b)
	changed := m.openArrays()
	if m.rewrite(func(i int) ([]Insn, bool) {
		in := &m.Code[i]
		if in.Op != opInvokeStatic && in.Op != opInvokeSpecial || len(m.Code) > callerSize {
			return nil, false
		}
		callee := p.Find(in.Ref)
		if callee == nil || callee.Class.Source != "" || p.foreign != nil && p.foreign(callee.Class.Name) || in.Op == opInvokeSpecial && callee.Name[0] == '<' {
			return nil, false
		}
		if callee == m && self != nil {
			callee = self
		} else if p.inline(callee, state); state[callee] != 2 || !inlined(callee, p.Bodies[callee], limit(i)) {
			return nil, false
		}
		args, _ := params(callee.Desc)
		if !callee.Static() {
			args = append([]string{descOf(callee.Class.Name)}, args...)
		}
		base := m.slots(callee.MaxLocals)
		var code []Insn
		slot := base
		for _, a := range args {
			code = append(code, store(a, slot))
			slot += slotsOf(a)
		}
		for l, r := 0, len(code)-1; l < r; l, r = l+1, r-1 {
			code[l], code[r] = code[r], code[l]
		}
		start, end := len(code), len(code)+len(callee.Code)
		for _, c := range callee.Code {
			c.Site = p.Sites.inside(c.Site, in.Site)
			c.Targets = append([]int(nil), c.Targets...)
			for k, t := range c.Targets {
				c.Targets[k] = here(start + t)
			}
			if c.Target >= 0 {
				c.Target = here(start + c.Target)
			}
			switch {
			case c.Op >= opIload && c.Op <= opAload, c.Op >= opIstore && c.Op <= opAstore:
				c.N += base
			case c.Op == opIinc:
				c.Local += base
			case c.Op >= 0xac && c.Op <= opReturn:
				c = jump(opGoto, here(end))
			}
			code = append(code, c)
		}
		return code, true
	}) {
		changed = true
	}
	for pass := 0; pass < 8 && m.thread(); pass++ {
		changed = true
	}
	state[m] = 2
	if !changed {
		return nil
	}
	return p.renew(m)
}

func (p *Program) inlineAll(methods []*Method, state map[*Method]int) error {
	for _, m := range methods {
		if err := p.inline(m, state); err != nil {
			return err
		}
	}
	return nil
}

// itself is a short function that calls itself once or twice, as it was
// written: it stands in itself once, as RyuJIT would do it if it might.
func (p *Program) itself(m *Method, b *Body) *Method {
	calls := 0
	for k := range m.Code {
		if in := &m.Code[k]; in.Op == opInvokeStatic && p.Find(in.Ref) == m {
			calls++
		}
	}
	if calls == 0 || calls > 2 || !inlined(m, b, inlineSize) {
		return nil
	}
	self := *m
	self.Code = slices.Clone(m.Code)
	return &self
}

// renew looks at a method again whose code changed.
func (p *Program) renew(m *Method) error {
	f := NewFlow(m)
	v, err := NewValues(f)
	if err != nil {
		return err
	}
	p.Bodies[m].Flow, p.Bodies[m].Values = f, v
	return nil
}

// straighten makes jumps of the branches that go one way only, where a method
// has handlers. Elsewhere the blocks that nothing enters are left out when the
// method is written; but a protected range is laid out before that, from all
// its blocks.
func (pl *plan) straighten(b *Body) bool {
	m := b.Method
	if len(m.Handlers) == 0 || len(pl.known) == 0 {
		return false
	}
	return m.rewrite(func(i int) ([]Insn, bool) {
		taken, ok := pl.known[i]
		switch op := m.Code[i].Op; {
		case !ok || op < 0x99 || op > 0x9e:
			return nil, false
		case taken:
			return []Insn{{Op: 0x57, Target: -1}, jump(opGoto, m.Code[i].Target)}, true
		}
		return []Insn{{Op: 0x57, Target: -1}}, true
	})
}
