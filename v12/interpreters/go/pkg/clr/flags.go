package clr

import "strconv"

// Conditions that only choose between constants need no jump, which the
// processor would have to guess: with random letters, half of the time of a
// loop goes into wrong guesses. Graal finds that out for itself; RyuJIT does so
// outside of loops only.
//
// With c a condition as a number, 1 or 0, "c ? a : rest" is
// ((rest - a) & (c - 1)) + a. The rest is another such choice, or a constant.

// opFlag is a pseudo-instruction: 1 if the branch whose opcode is N would jump,
// otherwise 0. The JVM has none with this opcode.
const opFlag = 0xfe

// A longer chain keeps its jumps: most of them are guessed right, and all its
// conditions would be worked out each time.
const (
	mostConditions = 6
	mostChoices    = 3 // what is chosen before the last
)

// choice is "one of these conditions, then value, otherwise rest".
type choice struct {
	conditions []test
	value      int64
}

// test is a branch and the code that makes what it looks at; for the first
// condition of a chain that is on the stack already.
type test struct {
	code []Insn
	op   byte
}

func (t test) not() test { return test{t.code, (t.op - 0x99) ^ 1 + 0x99} } // opposites are next to each other

// chain is a whole choice: the way goes on at end, with a number of this kind.
type chain struct {
	choices []choice
	last    int64
	long    bool
	end     int
}

// past is where control goes from i without doing anything.
func (m *Method) past(i int) int {
	for steps := 0; steps < 20 && i < len(m.Code); steps++ {
		switch m.Code[i].Op {
		case opGoto:
			i = m.Code[i].Target
		case 0:
			i++
		default:
			return i
		}
	}
	return i
}

// constant is the number that i and the conversions behind it make, and where
// it goes on.
func (m *Method) constant(i int) (n int64, long bool, next int, ok bool) {
	if i >= len(m.Code) {
		return 0, false, 0, false
	}
	switch in := &m.Code[i]; {
	case in.Op >= 0x02 && in.Op <= 0x08:
		n = int64(in.Op) - 3
	case in.Op == 0x09 || in.Op == 0x0a:
		n, long = int64(in.Op)-9, true
	case in.Op == 0x10 || in.Op == 0x11:
		n = int64(in.N)
	case in.Op == opLdc:
		switch c := in.Const.(type) {
		case int32:
			n = int64(c)
		case int64:
			n, long = c, true
		default:
			return 0, false, 0, false
		}
	default:
		return 0, false, 0, false
	}
	next = m.past(i + 1)
	if next < len(m.Code) && m.Code[next].Op == 0x85 && !long {
		return n, true, m.past(next + 1), true
	}
	return n, long, next, true
}

// condition is a branch that looks at local variables and constants only, and
// starts at i.
func (m *Method) condition(i int) (t test, yes, no int, ok bool) {
	depth := 0
	for steps := 0; steps < 12; steps++ {
		if i = m.past(i); i >= len(m.Code) {
			break
		}
		in := m.Code[i]
		takes, gives := 0, 1
		switch op := in.Op; {
		case op >= opIload && op <= opIload+3, op >= 0x02 && op <= 0x11, op == opLdc && isNumber(&in):
		case op == 0x85 || op == 0x88 || op >= 0x91 && op <= 0x93:
			takes = 1
		case op >= 0x94 && op <= 0x98:
			takes = 2
		case op >= 0x99 && op <= 0xa4:
			if takes = 1; op >= 0x9f {
				takes = 2
			}
			return test{t.code, op}, m.past(in.Target), m.past(i + 1), depth == takes
		default:
			return t, 0, 0, false
		}
		if depth < takes {
			return t, 0, 0, false
		}
		depth += gives - takes
		in.Target = -1
		t.code = append(t.code, in)
		i++
	}
	return t, 0, 0, false
}

// chainAt reads the choice that the branch at i begins.
func (m *Method) chainAt(i int) (c chain, ok bool) {
	t, yes, no := test{nil, m.Code[i].Op}, m.past(m.Code[i].Target), m.past(i+1)
	known := false
	// leaf reads a constant that the choice may end with; all end alike.
	leaf := func(at int) (int64, bool) {
		n, long, end, ok := m.constant(at)
		if !ok || known && (long != c.long || end != c.end) {
			return 0, false
		}
		c.long, c.end, known = long, end, true
		return n, true
	}
	for count := 1; count <= mostConditions; count++ {
		a, first := leaf(yes)
		b, second := leaf(no)
		value, rest := a, no
		if !first {
			if !second {
				return c, false
			}
			t, value, rest = t.not(), b, yes
		}
		if n := len(c.choices); n > 0 && c.choices[n-1].value == value {
			c.choices[n-1].conditions = append(c.choices[n-1].conditions, t)
		} else if n == mostChoices {
			return c, false
		} else {
			c.choices = append(c.choices, choice{[]test{t}, value})
		}
		if first && second {
			c.last = b
			return c, a != b || len(c.choices) > 1
		}
		if t, yes, no, ok = m.condition(rest); !ok {
			return c, false
		}
	}
	return c, false
}

// code is the choice without jumps, less an amount.
func (c *chain) code(at int, less int64) []Insn {
	number := func(n int64) Insn {
		if c.long {
			return Insn{Op: opLdc, Const: n, Target: -1}
		}
		return Insn{Op: opLdc, Const: int32(n), Target: -1}
	}
	width := byte(0) // of an operation: i32 or i64
	if c.long {
		width = 1
	}
	if at == len(c.choices) {
		return []Insn{number(c.last - less)}
	}
	now := c.choices[at]
	var code []Insn
	plus := now.value - less
	flag := func(negated bool) {
		both := byte(0x80) // or; of the opposites, and
		if negated {
			both = 0x7e
		}
		for i, t := range now.conditions {
			if negated {
				t = t.not()
			}
			code = append(append(code, t.code...), insn(opFlag, int(t.op)))
			if i > 0 {
				code = append(code, insn(both, 0))
			}
		}
		if c.long {
			code = append(code, insn(0x85, 0))
		}
	}
	if last := at == len(c.choices)-1; last && now.value-c.last == 1 {
		flag(false)
		plus = c.last - less
	} else if last && c.last-now.value == 1 {
		flag(true)
	} else {
		flag(false)
		code = append(code, number(1), insn(0x64+width, 0))
		code = append(code, c.code(at+1, now.value)...)
		code = append(code, insn(0x7e+width, 0))
	}
	if plus != 0 {
		code = append(code, number(plus), insn(0x60+width, 0))
	}
	return code
}

// flags puts such code in the place of the branches.
func (m *Method) flags() bool {
	return m.rewrite(func(i int) ([]Insn, bool) {
		if op := m.Code[i].Op; op < 0x99 || op > 0xa4 {
			return nil, false
		}
		c, ok := m.chainAt(i)
		if !ok {
			return nil, false
		}
		return append(c.code(0, 0), jump(opGoto, c.end)), true
	})
}

// flag makes the number that says whether an item has a relation to zero.
func (e *emitter) flag(it item, relation int) {
	not := func() {
		e.put("ldc.i4", "0")
		e.put("ceq", "")
	}
	if it.form != inCmp {
		e.push(it, "i4")
		switch relation {
		case isEqual:
			not()
		case isNot:
			not()
			not()
		default:
			e.put("ldc.i4", strconv.Itoa(0))
			e.put([...]string{"", "", "clt", "clt", "cgt", "cgt"}[relation], "")
			if relation == isNotLess || relation == isNotMore {
				not()
			}
		}
		e.made("i4")
		return
	}
	e.push(*it.a, it.kind)
	e.push(*it.b, it.kind)
	if it.outside {
		e.put("clt.un", "")
		if relation == isNot {
			not()
		} else if relation != isEqual {
			e.refuse("whether an index is outside, as a number")
		}
		e.made("i4")
		return
	}
	if relation < isLess {
		e.put("ceq", "")
		if relation == isNot {
			not()
		}
		e.made("i4")
		return
	}
	un := it.un
	if it.order < 0 {
		un = relation == isLess || relation == isNotMore
	} else if it.order > 0 {
		un = relation == isMore || relation == isNotLess
	}
	name, negated := "clt", relation == isNotLess || relation == isNotMore
	if relation >= isMore {
		name = "cgt"
	}
	// Of floats, .un says what comes out for one that is no number: the opposite
	// of what the negation is to say.
	if floats := it.kind == "r8" || it.kind == "r4"; floats && negated {
		un = !un
	}
	if un {
		name += ".un"
	}
	e.put(name, "")
	if negated {
		not()
	}
	e.made("i4")
}
