package clr

import (
	"fmt"
	"sort"
)

// Value is what a local variable or a place on the stack holds: a parameter,
// the result of an instruction, or a choice among values where control joins.
type Value struct {
	Param int // from 0, `this` included; -1
	Insn  int // the instruction that makes it; -1
	Block int // of a choice, the block where it is made
	Slot  int // of a choice: a local variable, or -1-depth on the stack
	Desc  string
	In    []*Value // of a choice, what it chooses from
	Ways  []Way    // the same with the blocks it comes from; none in a handler
	Wide  bool
	same  *Value // of a choice, the one value it can be, or itself
}

// Way is a value that comes from a block to a choice.
type Way struct {
	From  int
	Value *Value
}

func (v *Value) choice() bool { return v.Param < 0 && v.Insn < 0 }

// Values are the values of a method: for each instruction what it takes, in
// order, and what it makes.
type Values struct {
	Flow   *Flow
	Takes  [][]*Value
	Makes  []*Value
	Params []*Value
	Depth  []int          // how much is on the stack before each instruction
	wides  map[int][]bool // before a dup: which values on the stack are wide
	in     []*frame
	start  *frame
	joins  map[[2]int]*Value
}

type frame struct{ locals, stack []*Value }

func (s *frame) clone() *frame {
	return &frame{append([]*Value(nil), s.locals...), append([]*Value(nil), s.stack...)}
}

// params splits a method descriptor.
func params(desc string) (args []string, result string) {
	i := 1
	for desc[i] != ')' {
		start := i
		for desc[i] == '[' {
			i++
		}
		if desc[i] == 'L' {
			for desc[i] != ';' {
				i++
			}
		}
		i++
		args = append(args, desc[start:i])
	}
	return args, desc[i+1:]
}

func wide(desc string) bool { return desc == "J" || desc == "D" }

// classOf is the class a descriptor names, as instructions spell it.
func classOf(desc string) string {
	if len(desc) > 1 && desc[0] == 'L' {
		return desc[1 : len(desc)-1]
	}
	return desc
}

func descOf(class string) string {
	if class != "" && class[0] == '[' {
		return class
	}
	return "L" + class + ";"
}

func NewValues(f *Flow) (*Values, error) {
	m := f.Method
	v := &Values{Flow: f, Takes: make([][]*Value, len(m.Code)), Makes: make([]*Value, len(m.Code)), Depth: make([]int, len(m.Code)), in: make([]*frame, len(f.Blocks)), joins: map[[2]int]*Value{}, wides: map[int][]bool{}}
	entry := &frame{locals: make([]*Value, m.MaxLocals+1)}
	args, _ := params(m.Desc)
	if !m.Static() {
		args = append([]string{descOf(m.Class.Name)}, args...)
	}
	slot := 0
	for i, desc := range args {
		p := &Value{Param: i, Insn: -1, Desc: desc, Wide: wide(desc)}
		v.Params = append(v.Params, p)
		entry.locals[slot] = p
		slot++
		if p.Wide {
			slot++
		}
	}
	v.in[0], v.start = entry, entry.clone()
	work, queued := []int{0}, make([]bool, len(f.Blocks))
	for len(work) > 0 {
		i := work[0]
		work, queued[i] = work[1:], false
		b := f.Blocks[i]
		enter := func(to int, s *frame) {
			if v.join(to, s) && !queued[to] {
				work, queued[to] = append(work, to), true
			}
		}
		s := v.in[i].clone()
		for _, h := range b.Catches {
			enter(h, &frame{s.locals, []*Value{v.caught(h)}})
		}
		for k := b.Start; k < b.End; k++ {
			v.Depth[k] = len(s.stack)
			if err := v.step(s, k); err != nil {
				return nil, fmt.Errorf("%s at %d: %w", m.Key(), m.Code[k].PC, err)
			}
			if op := m.Code[k].Op; op >= opIstore && op <= opAstore || op == opIinc {
				for _, h := range b.Catches {
					enter(h, &frame{s.locals, []*Value{v.caught(h)}})
				}
			}
		}
		for _, to := range b.Succs {
			caught := false
			for _, h := range b.Catches {
				caught = caught || h == to
			}
			if !caught {
				enter(to, s)
			}
		}
	}
	return v, v.settle()
}

// settle finds what the choices choose from and which choose nothing. On the
// way to the result above, a block may have met values that a loop replaced by
// a choice of its own later on.
func (v *Values) settle() error {
	outs := make([]*frame, len(v.in))
	for i, b := range v.Flow.Blocks {
		if v.in[i] == nil {
			continue
		}
		outs[i] = v.in[i].clone()
		for k := b.Start; k < b.End; k++ {
			if err := v.step(outs[i], k); err != nil {
				return fmt.Errorf("%s at %d: %w", v.Flow.Method.Key(), v.Flow.Method.Code[k].PC, err)
			}
		}
	}
	handler := map[int]bool{} // entered from the middle of blocks: as found above
	for _, b := range v.Flow.Blocks {
		for _, h := range b.Catches {
			handler[h] = true
		}
	}
	var choices []*Value
	for _, c := range v.joins {
		choices = append(choices, c)
	}
	sort.Slice(choices, func(i, j int) bool {
		a, b := choices[i], choices[j]
		return a.Block < b.Block || a.Block == b.Block && a.Slot < b.Slot
	})
	for _, c := range choices {
		if handler[c.Block] {
			continue
		}
		c.In, c.Ways = nil, nil
		if c.Block == 0 { // the method is entered here too
			if e := v.start; c.Slot >= 0 && e.locals[c.Slot] != nil {
				c.add(e.locals[c.Slot])
				c.Ways = append(c.Ways, Way{0, e.locals[c.Slot]})
			}
		}
		for _, p := range v.Flow.Blocks[c.Block].Preds {
			if outs[p] == nil {
				continue
			}
			from, at := outs[p].locals, c.Slot
			if at < 0 {
				from, at = outs[p].stack, -1-c.Slot
			}
			if at < len(from) && from[at] != nil {
				c.add(from[at])
				c.Ways = append(c.Ways, Way{p, from[at]})
			}
		}
	}
	for changed := true; changed; {
		changed = false
		for _, c := range choices {
			if c.same == c {
				continue
			}
			var only *Value
			for _, in := range c.In {
				if in.choice() {
					if in = in.same; in == nil {
						continue // not known yet
					}
				}
				if only != nil && only != in {
					only = c
					break
				}
				only = in
			}
			if c.Slot == -1000 {
				only = c // what a handler catches
			}
			if only != c.same && only != nil {
				c.same, changed = only, true
			}
		}
	}
	return nil
}

func (v *Values) caught(block int) *Value {
	return v.choiceAt(block, -1000, "Ljava/lang/Throwable;", false)
}

func (v *Values) choiceAt(block, slot int, desc string, wide bool) *Value {
	key := [2]int{block, slot}
	c := v.joins[key]
	if c == nil {
		c = &Value{Param: -1, Insn: -1, Block: block, Slot: slot, Desc: desc, Wide: wide}
		v.joins[key] = c
	}
	return c
}

// join merges s into what is known at the start of a block, and reports change.
func (v *Values) join(block int, s *frame) bool {
	at := v.in[block]
	if at == nil {
		v.in[block] = s.clone()
		return true
	}
	changed := false
	merge := func(have, got *Value, slot int) *Value {
		if have == got || have == nil {
			return have
		}
		if got == nil {
			changed = true
			return nil // not set on every way here
		}
		if c := v.joins[[2]int{block, slot}]; c != nil && have == c {
			c.add(got)
			return c
		}
		c := v.choiceAt(block, slot, have.Desc, have.Wide)
		c.add(have)
		c.add(got)
		changed = true
		return c
	}
	for i := range at.locals {
		at.locals[i] = merge(at.locals[i], s.locals[i], i)
	}
	for i := range at.stack {
		if i < len(s.stack) {
			at.stack[i] = merge(at.stack[i], s.stack[i], -1-i)
		}
	}
	return changed
}

func (v *Value) add(in *Value) {
	if in == v {
		return
	}
	for _, have := range v.In {
		if have == in {
			return
		}
	}
	v.In = append(v.In, in)
}

func (v *Values) step(s *frame, k int) error {
	in := &v.Flow.Method.Code[k]
	var takes []*Value
	pop := func() *Value {
		if len(s.stack) == 0 {
			panic("stack empty")
		}
		top := s.stack[len(s.stack)-1]
		s.stack = s.stack[:len(s.stack)-1]
		takes = append([]*Value{top}, takes...)
		return top
	}
	put := func(x *Value) { s.stack = append(s.stack, x) }
	make := func(desc string) {
		x := v.Makes[k]
		if x == nil {
			x = &Value{Param: -1, Insn: k, Desc: desc, Wide: wide(desc)}
			v.Makes[k] = x
		}
		put(x)
	}
	pops := func(n int) {
		for ; n > 0; n-- {
			pop()
		}
	}
	op := in.Op
	switch {
	case op == 0: // nop
	case op == 0x01:
		make("Ljava/lang/Object;")
	case op >= 0x02 && op <= 0x08 || op == 0x10 || op == 0x11:
		make("I")
	case op == 0x09 || op == 0x0a:
		make("J")
	case op >= 0x0b && op <= 0x0d:
		make("F")
	case op == 0x0e || op == 0x0f:
		make("D")
	case op == opLdc:
		switch in.Const.(type) {
		case int32:
			make("I")
		case int64:
			make("J")
		case float32:
			make("F")
		case float64:
			make("D")
		case string:
			make("Ljava/lang/String;")
		default:
			make("Ljava/lang/Object;")
		}
	case op >= opIload && op <= opAload:
		x := s.locals[in.N]
		if x == nil {
			return fmt.Errorf("local %d is not set", in.N)
		}
		put(x)
		takes = []*Value{x}
	case op >= 0x2e && op <= 0x35:
		pops(2)
		desc := [...]string{"I", "J", "F", "D", "", "I", "I", "I"}[op-0x2e]
		if desc == "" {
			desc = "Ljava/lang/Object;"
			if a := takes[0].Desc; len(a) > 1 && a[0] == '[' {
				desc = a[1:]
			}
		}
		make(desc)
	case op >= opIstore && op <= opAstore:
		x := pop()
		s.locals[in.N] = x
		if x.Wide {
			s.locals[in.N+1] = nil
		}
	case op >= 0x4f && op <= 0x56:
		pops(3)
	case op == 0x57:
		pop()
	case op == 0x58:
		if !pop().Wide {
			pop()
		}
	case op >= 0x59 && op <= 0x5e:
		v.dup(s, op, k)
	case op == 0x5f:
		n := len(s.stack)
		s.stack[n-1], s.stack[n-2] = s.stack[n-2], s.stack[n-1]
	case op >= 0x60 && op <= 0x83:
		one := op >= 0x74 && op <= 0x77
		if one {
			pop()
		} else {
			pops(2)
		}
		kind := (op - 0x60) % 4
		if op >= 0x78 {
			kind = (op - 0x78) % 2
		}
		make([...]string{"I", "J", "F", "D"}[kind])
	case op == opIinc:
		takes = []*Value{s.locals[in.Local]}
		x := v.Makes[k]
		if x == nil {
			x = &Value{Param: -1, Insn: k, Desc: "I"}
			v.Makes[k] = x
		}
		s.locals[in.Local] = x
	case op >= 0x85 && op <= 0x93:
		pop()
		make([...]string{"J", "F", "D", "I", "F", "D", "I", "J", "D", "I", "J", "F", "I", "I", "I"}[op-0x85])
	case op >= 0x94 && op <= 0x98:
		pops(2)
		make("I")
	case op == opFlag:
		if pop(); in.N >= 0x9f {
			pop()
		}
		make("I")
	case op >= 0x99 && op <= 0x9e || op == opIfNull || op == opIfNonNull || op == opTableSwitch || op == opLookupSwitch:
		pop()
	case op >= 0x9f && op <= 0xa6:
		pops(2)
	case op == opGoto || op == opReturn || op == opTwice || op == opOnce:
	case op >= 0xac && op <= 0xb0 || op == opAthrow || op == opMonitorEnter || op == opMonitorExit || op == opPutstatic:
		pop()
	case op == opGetstatic:
		make(in.Ref.Desc)
	case op == opGetfield:
		pop()
		make(in.Ref.Desc)
	case op == opPutfield:
		pops(2)
	case op >= opInvokeVirtual && op <= opInvokeDynamic:
		args, result := params(in.Ref.Desc)
		pops(len(args))
		if op != opInvokeStatic && op != opInvokeDynamic {
			pop()
		}
		if result != "V" {
			make(result)
		}
	case op == opNew:
		make(descOf(in.Ref.Class))
	case op == opNewArray:
		pop()
		make("[" + [...]string{"Z", "C", "F", "D", "B", "S", "I", "J"}[in.N-4])
	case op == opANewArray:
		pop()
		make("[" + descOf(in.Ref.Class))
	case op == opMultiNewArray:
		pops(in.N)
		make(in.Ref.Class)
	case op == opArrayLength || op == opInstanceof:
		pop()
		make("I")
	case op == opCheckcast:
		// The same value, seen as another class.
		put(pop())
	default:
		return fmt.Errorf("instruction %#x", op)
	}
	v.Takes[k] = takes
	return nil
}

func (v *Values) dup(s *frame, op byte, k int) {
	wides := make([]bool, len(s.stack))
	for i, x := range s.stack {
		wides[i] = x.Wide
	}
	v.wides[k] = wides
	n := len(s.stack)
	top := s.stack[n-1]
	pair := func(at int) int { // how many values two slots ending at are
		if s.stack[at].Wide {
			return 1
		}
		return 2
	}
	insert := func(count, below int) {
		at := n - count - below
		moved := append([]*Value(nil), s.stack[n-count:]...)
		rest := append([]*Value(nil), s.stack[at:]...)
		s.stack = append(append(s.stack[:at], moved...), rest...)
	}
	switch op {
	case 0x59:
		s.stack = append(s.stack, top)
	case 0x5a:
		insert(1, 1)
	case 0x5b:
		insert(1, pair(n-2))
	case 0x5c:
		insert(pair(n-1), 0)
	case 0x5d:
		insert(pair(n-1), 1)
	case 0x5e:
		c := pair(n - 1)
		insert(c, pair(n-1-c))
	}
}
