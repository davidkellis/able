package clr

import (
	"slices"
	"strings"
)

// known is a value that the way to a place has decided.
type known struct {
	kind  string // int, null, success, failure, nil, union, or local: what a variable holds
	n     int
	desc  string // of what a local, success or failure holds
	class string // of a result
	boxed bool   // a number that the code takes as an object
	// The code that makes a union of the constant n as its tag and of variables.
	make []Insn
}

// stores is what the way stored, which has to be done before the jump.
type stores struct {
	order []int
	holds map[int]known
}

func (s *stores) put(slot int, k known) {
	s.order = append(slices.DeleteFunc(s.order, func(o int) bool { return o == slot }), slot)
	s.holds[slot] = k
}

// thread follows known values from where they are made through the branches that
// test them, and jumps behind those.
func (m *Method) thread() bool {
	return m.rewrite(func(i int) ([]Insn, bool) {
		in := &m.Code[i]
		var k known
		var before []Insn
		after := i + 1
		switch {
		case in.Op >= 0x02 && in.Op <= 0x08:
			k = known{kind: "int", n: int(in.Op) - 3}
		case in.Op == 0x01:
			k = known{kind: "null"}
		case in.Op == opInvokeStatic && strings.HasPrefix(in.Ref.Class, netPackage) && in.Ref.Class != netArray:
			args, _ := params(in.Ref.Desc)
			k = known{kind: in.Ref.Name, class: in.Ref.Class}
			switch in.Ref.Name {
			case "success", "failure":
				k.desc = args[0]
			case "nil":
			default:
				return nil, false
			}
		case in.Op == opNew:
			if k = m.union(i); k.kind == "" {
				return nil, false
			}
			after += len(k.make) - 1
		default:
			return nil, false
		}
		stack, done, to, decided := m.follow(after, k)
		if !decided {
			return nil, false
		}
		if k.kind == "union" {
			before = m.keep(&k, stack, done)
		}
		if k.desc != "" {
			slot := m.slots(slotsOf(k.desc))
			before = append(before, store(k.desc, slot))
			for j := range stack {
				if stack[j].desc != "" {
					stack[j].n = slot
				}
			}
		}
		push := func(s known) {
			switch s.kind {
			case "union":
				before = append(before, k.make...)
			case "int":
				before = append(before, insn(byte(s.n+3), 0))
			case "null":
				before = append(before, insn(0x01, 0))
			case "local":
				before = append(before, load(s.desc, s.n))
				if s.boxed {
					before = append(before, call(opInvokeStatic, wrappers[s.desc], "valueOf", "("+s.desc+")L"+wrappers[s.desc]+";"))
				}
			case "nil":
				before = append(before, call(opInvokeStatic, s.class, "nil", "()"+descOf(s.class)))
			default:
				before = append(before, load(s.desc, s.n), call(opInvokeStatic, s.class, s.kind, "("+s.desc+")"+descOf(s.class)))
			}
		}
		for _, slot := range done.order {
			s := done.holds[slot]
			push(s)
			before = append(before, store(s.typ(), slot))
		}
		for _, s := range stack {
			push(s)
		}
		return append(before, jump(opGoto, to)), true
	})
}

// wrappers are the classes of numbers in objects.
var wrappers = map[string]string{"J": "java/lang/Long", "Z": "java/lang/Boolean", "D": "java/lang/Double", "F": "java/lang/Float"}

// typ is the descriptor of a variable that holds the value.
func (k known) typ() string {
	switch {
	case k.kind == "int":
		return "I"
	case k.kind == "local" && !k.boxed:
		return k.desc
	}
	return "Ljava/lang/Object;"
}

// union is a union that the code at i makes: new, dup, its tag, variables with
// its value and its number, and the constructor.
func (m *Method) union(i int) known {
	class := m.Code[i].Ref.Class
	if c := m.Class.program.Classes[class]; c == nil || !slices.Contains(c.Interfaces, unionView) {
		return known{}
	}
	for end := i + 4; end < len(m.Code) && end < i+6; end++ {
		in := &m.Code[end]
		if in.Op >= opIload && in.Op <= opAload {
			continue
		}
		tag := &m.Code[i+2]
		if in.Op != opInvokeSpecial || in.Ref.Class != class || in.Ref.Name != "<init>" || m.Code[i+1].Op != 0x59 || tag.Op < 0x03 || tag.Op > 0x08 || m.Code[i+3].Op != opAload {
			return known{}
		}
		return known{kind: "union", n: int(tag.Op) - 3, class: class, make: slices.Clone(m.Code[i : end+1])}
	}
	return known{}
}

// keep puts what a union is made of into variables of its own if something
// takes them, because the way may store into the others.
func (m *Method) keep(k *known, stack []known, done stores) (before []Insn) {
	fresh := map[int]int{}
	for i := 3; i < len(k.make)-1; i++ {
		in := &k.make[i]
		desc := map[byte]string{opIload + 1: "J", opIload + 2: "F", opIload + 3: "D", opAload: "Ljava/lang/Object;"}[in.Op]
		slot := m.slots(slotsOf(desc))
		before = append(before, load(desc, in.N), store(desc, slot))
		fresh[in.N], in.N = slot, slot
	}
	for i := range stack {
		if stack[i].kind == "local" {
			stack[i].n = fresh[stack[i].n]
		}
	}
	for slot, s := range done.holds {
		if s.kind == "local" {
			s.n = fresh[s.n]
			done.holds[slot] = s
		}
	}
	return before
}

// follow goes on from a place with a known value on the stack, as long as it
// knows what the code does.
func (m *Method) follow(at int, k known) (stack []known, done stores, to int, decided bool) {
	now := []known{k}
	done.holds = map[int]known{}
	for steps := 0; steps < 40 && at < len(m.Code); steps++ {
		for _, h := range m.Handlers {
			if at == h.Start && steps > 0 {
				return now, done, at, decided
			}
		}
		in := &m.Code[at]
		next := at + 1
		top := known{}
		if len(now) > 0 {
			top = now[len(now)-1]
		}
		branch := func(taken bool) {
			now = now[:len(now)-1]
			if taken {
				next = in.Target
			}
			decided = true
		}
		switch {
		case in.Op == 0:
		case in.Op == opGoto:
			next = in.Target
		case in.Op >= 0x02 && in.Op <= 0x08:
			now = append(now, known{kind: "int", n: int(in.Op) - 3})
		case in.Op >= opIload && in.Op <= opAload && done.holds[in.N].kind != "":
			now = append(now, done.holds[in.N])
		case top.kind == "":
			return now, done, at, decided
		case in.Op == opAstore && k.kind == "union" && (top.kind == "union" || top.kind == "local" && top.typ()[0] == 'L'),
			k.kind == "union" && in.Op >= opIstore+1 && in.Op <= opIstore+3 && top.kind == "local" && in.Op == loadOp(top.typ())+0x21:
			done.put(in.N, top)
			now = now[:len(now)-1]
		case in.Op == 0x59 && !wide(top.typ()):
			now = append(now, top)
		case in.Op == 0x57:
			now = now[:len(now)-1]
		case in.Op == 0x58 && wide(top.desc) && top.kind == "local" && !top.boxed:
			now = now[:len(now)-1]
		case in.Op == 0x99 && top.kind == "int":
			branch(top.n == 0)
		case in.Op == 0x9a && top.kind == "int":
			branch(top.n != 0)
		case (in.Op == 0x9f || in.Op == 0xa0) && len(now) > 1 && top.kind == "int" && now[len(now)-2].kind == "int":
			same := top.n == now[len(now)-2].n
			now = now[:len(now)-1]
			branch(same == (in.Op == 0x9f))
		case top.kind == "union" && in.Op == opGetfield && in.Ref.Class == top.class:
			number := top.make[len(top.make)-2]
			switch {
			case in.Ref.Name == "tag":
				now[len(now)-1] = known{kind: "int", n: top.n}
			case in.Ref.Name == "value":
				now[len(now)-1] = known{kind: "local", desc: "Ljava/lang/Object;", n: top.make[3].N}
			case len(top.make) == 6 && number.Op == loadOp(in.Ref.Desc):
				now[len(now)-1] = known{kind: "local", desc: in.Ref.Desc, n: number.N}
			default:
				return now, done, at, decided
			}
		case in.Op == 0x82 && len(now) > 1 && top.kind == "int" && now[len(now)-2].kind == "int" && top.n|now[len(now)-2].n <= 1:
			now = append(now[:len(now)-2], known{kind: "int", n: top.n ^ now[len(now)-2].n})
		case in.Op == opIfNull && top.kind == "null":
			branch(true)
		case in.Op == opIfNonNull && top.kind == "null":
			branch(false)
		case in.Op == opCheckcast && top.kind != "int" && top.kind != "local":
		case in.Op == opGetfield && top.class != "" && (in.Ref.Class == top.class || in.Ref.Class == outcome):
			success := top.kind == "success"
			switch {
			case in.Ref.Name == "ok" && success:
				now[len(now)-1] = known{kind: "int", n: 1}
			case in.Ref.Name == "ok":
				now[len(now)-1] = known{kind: "int", n: 0}
			case in.Ref.Name == "value" && success, in.Ref.Name == "error" && top.kind == "failure":
				_, number := wrappers[top.desc]
				now[len(now)-1] = known{kind: "local", desc: top.desc, boxed: number && in.Ref.Desc[0] == 'L'}
			default:
				return now, done, at, decided
			}
		default:
			return now, done, at, decided
		}
		at = next
	}
	return now, done, at, decided
}
