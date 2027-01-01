package clr

import (
	"strconv"
	"strings"
)

// step translates one instruction.
func (e *emitter) step(k int) {
	in := &e.m.Code[k]
	op := in.Op
	e.at = k
	switch {
	case op == 0:
	case op == 0x01:
		e.have(item{typ: "null", null: true})
	case op >= 0x02 && op <= 0x08:
		e.integer(int64(op) - 3)
	case op == 0x09 || op == 0x0a:
		e.integer(int64(op) - 9)
	case op >= 0x0b && op <= 0x0d:
		e.have(item{typ: "r4", f: float64(op) - 11})
	case op == 0x0e || op == 0x0f:
		e.have(item{typ: "r8", f: float64(op) - 14})
	case op == 0x10 || op == 0x11:
		e.integer(int64(in.N))
	case op == opLdc:
		switch c := in.Const.(type) {
		case int32:
			e.integer(int64(c))
		case int64:
			e.integer(c)
		case float32:
			e.have(item{typ: "r4", f: float64(c)})
		case float64:
			e.have(item{typ: "r8", f: c})
		case string:
			e.have(item{typ: "str", str: true, text: c})
		default:
			e.refuse("a class as a value")
		}
	case op >= opIload && op <= opAload:
		t := e.slots[in.N]
		if t == "" {
			e.refuse("variable %d holds values of different types", in.N)
		}
		e.have(item{typ: t, form: inSlot, n: int64(in.N)})
	case op >= opIstore && op <= opAstore:
		it := e.pop()
		if !e.needed(k, in.N) {
			break
		}
		e.storeSlot(in.N, it)
	case op >= 0x2e && op <= 0x35:
		e.loadElement(op)
	case op >= 0x4f && op <= 0x56:
		e.storeElement()
	case op == 0x57:
		e.pop()
	case op == 0x58:
		if !wide2(e.b.Values.Takes[k]) {
			e.pop()
		}
		e.pop()
	case op >= 0x59 && op <= 0x5e:
		e.dup(op)
	case op == 0x5f:
		n := len(e.stack)
		e.stack[n-1], e.stack[n-2] = e.stack[n-2], e.stack[n-1]
	case op >= 0x60 && op <= 0x83:
		e.arithmetic(op)
	case op == opIinc:
		e.push(item{typ: e.slots[in.Local], form: inSlot, n: int64(in.Local)}, "i4")
		e.put("ldc.i4", strconv.Itoa(in.N))
		e.put("add", "")
		e.storeSlot(in.Local, e.temp("i4"))
	case op >= 0x85 && op <= 0x93:
		e.conversion(op)
	case op >= 0x94 && op <= 0x98:
		b, a := e.pop(), e.pop()
		order := 0
		kind := join(a.typ, b.typ)
		switch op {
		case 0x95, 0x97:
			order = -1
		case 0x96, 0x98:
			order = 1
		}
		e.compare(a, b, kind, false, order)
	case op >= 0x99 && op <= 0x9e:
		if taken, ok := e.plan.known[k]; ok {
			e.pop()
			if taken {
				e.jump(e.target(k))
			} else {
				e.jump(e.next(k))
			}
			break
		}
		if l := e.plan.late[k]; l != nil {
			e.testLate(k, l, e.pop())
			break
		}
		e.test(k, e.pop(), int(op)-0x99)
	case op == opFlag:
		b := e.pop()
		if in.N >= 0x9f {
			a := e.pop()
			e.compare(a, b, join(a.typ, b.typ), false, 0)
			e.flag(e.pop(), in.N-0x9f)
			break
		}
		e.flag(b, in.N-0x99)
	case op >= 0x9f && op <= 0xa4:
		b, a := e.pop(), e.pop()
		e.compare(a, b, join(a.typ, b.typ), false, 0)
		e.test(k, e.pop(), int(op)-0x9f)
	case op == 0xa5 || op == 0xa6:
		b, a := e.pop(), e.pop()
		if unionType(a.typ) && a.typ == b.typ {
			e.sameUnion(k, a, b, op == 0xa5)
			break
		}
		if structType(a.typ) && !a.str || structType(b.typ) && !b.str {
			e.refuse("the identity of a value")
		}
		name := "beq"
		if op == 0xa6 {
			name = "bne.un"
		}
		e.branch(e.target(k), e.next(k), func(label string) {
			e.push(a, "obj")
			e.push(b, "obj")
			e.put(name, label)
		})
	case op == opIfNull || op == opIfNonNull:
		e.nullTest(k, e.pop(), op == opIfNull)
	case op == opGoto:
		e.jump(e.target(k))
	case op == opTwice:
		e.ask(k)
	case op == opOnce:
	case op == opTableSwitch || op == opLookupSwitch:
		e.choose(k)
	case op >= 0xac && op <= opReturn:
		e.leave(op != opReturn)
	case op == opAthrow:
		how := "rethrow"
		if v := Real(e.b.Values.Takes[k][0]); v != nil && v.Insn >= 0 && e.m.Code[v.Insn].Op == opNew {
			how = "raise"
		}
		e.push(e.pop(), "")
		e.pushPlace()
		e.mark("*" + how)
		e.callRuntime("C:able/net/Trace", how, true, []string{"C:java/lang/Throwable", "place"})
		e.put("ldnull", "") // not reached
		e.put("throw", "")
	case op >= opGetstatic && op <= opPutfield:
		e.field(in)
	case op >= opInvokeVirtual && op <= opInvokeDynamic:
		e.invoke(k, in)
	case op == opNew:
		e.have(item{typ: e.l.table.class(in.Ref.Class), form: inNew, text: in.Ref.Class, n: int64(k)})
	case op == opNewArray:
		names := [...]string{"bool", "u2", "r4", "r8", "u1", "i2", "i4", "i8"}
		e.newArray(names[in.N-4])
	case op == opANewArray:
		e.newArray(e.l.table.class(in.Ref.Class))
	case op == opArrayLength:
		e.push(e.pop(), "")
		e.put("ldlen", "")
		e.put("conv.i4", "")
		e.made("i4")
	case op == opCheckcast:
		e.cast(e.l.table.class(in.Ref.Class))
	case op == opInstanceof:
		t := e.l.table.class(in.Ref.Class)
		if inner := boxes[in.Ref.Class]; inner != "" {
			t = inner
		} else if t == "obj" && in.Ref.Class != "java/lang/Object" {
			e.refuse("the .NET target does not know a %s", plainName(in.Ref.Class))
		}
		e.l.mention(t)
		if it := e.stack[len(e.stack)-1]; unionType(t) && it.typ == t {
			e.present(e.pop())
			e.made("i4")
			break
		}
		e.push(e.pop(), "obj")
		e.put("isinst", t)
		e.put("ldnull", "")
		e.put("cgt.un", "")
		e.made("i4")
	default:
		e.refuse("the .NET target cannot translate instruction %#x yet", op)
	}
}

func wide2(takes []*Value) bool { return len(takes) == 1 }

func (e *emitter) target(k int) int { return e.b.Flow.Of[e.m.Code[k].Target] }
func (e *emitter) next(k int) int   { return e.b.Flow.Of[k+1] }

// needed reports whether what instruction k stores is read.
func (e *emitter) needed(k, slot int) bool {
	b := e.b.Flow.Blocks[e.block]
	for _, h := range b.Catches {
		if e.live[h][slot] {
			return true
		}
	}
	for i := k + 1; i < b.End; i++ {
		switch in := &e.m.Code[i]; {
		case in.Op >= opIload && in.Op <= opAload && in.N == slot, in.Op == opIinc && in.Local == slot:
			return true
		case in.Op >= opIstore && in.Op <= opAstore && in.N == slot:
			return false
		}
	}
	for _, s := range b.Succs {
		if e.live[s][slot] {
			return true
		}
	}
	return false
}

func (e *emitter) dup(op byte) {
	n := len(e.stack)
	insert := func(count, below int) {
		at := n - count - below
		moved := append([]item(nil), e.stack[n-count:]...)
		rest := append([]item(nil), e.stack[at:]...)
		e.stack = append(append(e.stack[:at], moved...), rest...)
	}
	takes := e.b.Values.wides[e.at] // an i4 may be a number of 64 bits in the source
	pair := func(at int) int {
		if takes[at] {
			return 1
		}
		return 2
	}
	switch op {
	case 0x59:
		e.have(e.stack[n-1])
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

func (e *emitter) compare(a, b item, kind string, un bool, order int) {
	for _, it := range []*item{&a, &b} {
		if it.form == inCmp {
			e.push(*it, "i4")
			*it = e.temp("i4")
		}
	}
	e.have(item{typ: "i4", form: inCmp, a: &a, b: &b, kind: kind, un: un, order: order})
}

// relations to zero, in the order of the source's instructions.
const (
	isEqual = iota
	isNot
	isLess
	isNotLess
	isMore
	isNotMore
)

// test branches on the relation of an item to zero.
func (e *emitter) test(k int, it item, relation int) {
	e.branch(e.target(k), e.next(k), func(label string) {
		if it.form != inCmp {
			e.push(it, "i4")
			switch relation {
			case isEqual:
				e.put("brfalse", label)
			case isNot:
				e.put("brtrue", label)
			default:
				e.put("ldc.i4", "0")
				e.put([...]string{"", "", "blt", "bge", "bgt", "ble"}[relation], label)
			}
			return
		}
		e.push(*it.a, it.kind)
		e.push(*it.b, it.kind)
		if it.outside {
			switch relation {
			case isEqual:
				e.put("blt.un", label)
			case isNot:
				e.put("bge.un", label)
			default:
				e.refuse("whether an index is outside, as a number")
			}
			return
		}
		name := [...]string{"beq", "bne.un", "blt", "bge", "bgt", "ble"}[relation]
		if relation >= isLess {
			un := it.un
			if it.order < 0 {
				un = relation == isLess || relation == isNotMore
			} else if it.order > 0 {
				un = relation == isMore || relation == isNotLess
			}
			if un {
				name += ".un"
			}
		}
		e.put(name, label)
	})
}

func (e *emitter) nullTest(k int, it item, null bool) {
	if _, ok := unboxed(it.typ); ok || it.null || it.str {
		if it.null == null {
			e.jump(e.target(k))
		} else {
			e.jump(e.next(k))
		}
		return
	}
	e.branch(e.target(k), e.next(k), func(label string) {
		name := "brtrue"
		if null {
			name = "brfalse"
		}
		switch {
		case it.typ == "str":
			e.push(it, "")
			e.callRuntime("C:able/net/Ops", "present", true, []string{"str"})
		case unionType(it.typ):
			e.present(it)
		case structType(it.typ):
			e.refuse("a result compared with null")
		default:
			e.push(it, "")
		}
		e.put(name, label)
	})
}

// choose is a switch: one test after the other.
func (e *emitter) choose(k int) {
	in := &e.m.Code[k]
	it := e.pop()
	if it.form == inCmp {
		e.push(it, "i4")
		it = e.temp("i4")
	}
	type pad struct {
		label string
		to    int
	}
	var pads []pad
	for i, key := range in.Keys {
		to := e.b.Flow.Of[in.Targets[i+1]]
		if e.quiet {
			e.edge(to)
			continue
		}
		p := pad{e.label(), to}
		e.push(it, "i4")
		e.put("ldc.i4", strconv.Itoa(int(key)))
		e.put("beq", p.label)
		pads = append(pads, p)
	}
	e.jump(e.b.Flow.Of[in.Targets[0]])
	for _, p := range pads {
		e.put(":", p.label)
		e.jump(p.to)
	}
}

func (e *emitter) leave(value bool) {
	if value {
		e.push(e.pop(), e.result)
	}
	if e.regions.of[e.block] == nil {
		e.put("ret", "")
		return
	}
	if value {
		e.putLocal("stloc", "ret", e.result)
	}
	e.returns = true
	e.put("leave", "ret")
}

func (e *emitter) cast(t string) {
	it := e.pop()
	if it.form == inNew || it.typ == t || it.typ == heardType || t == "C:"+outcome && structType(it.typ) {
		e.have(it)
		return
	}
	if it.null {
		it.typ = t
		e.have(it)
		return
	}
	if _, ok := unboxed(it.typ); ok && t == "obj" {
		e.have(it)
		return
	}
	if t == "obj" && refType(it.typ) {
		e.have(it)
		return
	}
	e.l.mention(t)
	if refType(it.typ) && refType(t) {
		e.push(it, "")
		e.put("castclass", t)
	} else {
		e.push(it, t)
	}
	e.made(t)
}

func (e *emitter) newArray(elem string) {
	e.l.mention(elem)
	e.push(e.pop(), "i4")
	e.put("newarr", elem)
	e.made("[]" + elem)
}

func (e *emitter) loadElement(op byte) {
	i, a := e.pop(), e.pop()
	elem := element(a.typ)
	if elem == "" {
		e.refuse("an element of %s", a.typ)
	}
	if op == 0x33 && elem == "u1" {
		elem = "i1" // the source reads bytes with their sign
	}
	e.push(a, "")
	e.push(i, "i4")
	e.put("ldelem", elem)
	e.loaded(elem)
	e.made(stackType(elem))
}

func (e *emitter) storeElement() {
	v, i, a := e.pop(), e.pop(), e.pop()
	elem := element(a.typ)
	if elem == "" {
		e.refuse("an element of %s", a.typ)
	}
	e.push(a, "")
	e.push(i, "i4")
	e.pushStored(v, elem)
	e.put("stelem", elem)
}

func (e *emitter) arithmetic(op byte) {
	group, kind := (op-0x60)/4, [...]string{"i4", "i8", "r4", "r8"}[(op-0x60)%4]
	if op >= 0x78 {
		group, kind = 6+(op-0x78)/2, [...]string{"i4", "i8"}[(op-0x78)%2]
	}
	names := [...]string{"add", "sub", "mul", "div", "rem", "neg", "shl", "shr", "shr.un", "and", "or", "xor"}
	name := names[group]
	if group == 5 {
		e.push(e.pop(), kind)
		e.put("neg", "")
		e.made(kind)
		return
	}
	b, a := e.pop(), e.pop()
	result := kind
	shift := group >= 6 && group <= 8
	if group >= 9 && kind == "i8" {
		small := func(it item) bool { return it.form == inConst && it.n >= 0 && it.typ == "i4" }
		if a.typ == "i4" && b.typ == "i4" {
			kind, result = "i4", "i4"
		} else if name == "and" && (small(a) || small(b)) {
			result = "i4"
		}
	}
	if (group == 3 || group == 4) && kind[0] == 'i' {
		if e.spans.positive(e.at) {
			e.divide(name, a, b, kind)
			return
		}
	}
	if (group == 3 || group == 4) && !(kind[0] == 'r') && !(b.form == inConst && b.n != 0 && b.n != -1) {
		e.push(a, kind)
		e.push(b, kind)
		e.pushPlace()
		e.callRuntime("C:able/net/Ops", name, true, []string{kind, kind, "place"})
		e.made(kind)
		return
	}
	e.push(a, kind)
	if shift {
		mask := int64(31)
		if kind == "i8" {
			mask = 63
		}
		if b.form == inConst {
			e.put("ldc.i4", strconv.FormatInt(b.n&mask, 10))
		} else {
			e.push(b, "i4")
			e.put("ldc.i4", strconv.FormatInt(mask, 10))
			e.put("and", "")
		}
	} else {
		e.push(b, kind)
	}
	e.put(name, "")
	if kind == "i8" && result == "i4" {
		e.put("conv.i4", "")
	}
	e.made(result)
}

func (e *emitter) conversion(op byte) {
	it := e.pop()
	to := [...]string{"i8", "r4", "r8", "i4", "r4", "r8", "i4", "i8", "r8", "i4", "i8", "r4", "i1", "u2", "i2"}[op-0x85]
	switch {
	case op == 0x85 || op == 0x88 && it.typ == "i4": // the same number
		e.have(it)
		return
	case op >= 0x91:
		e.push(it, "i4")
	case op == 0x8a || op == 0x89:
		e.push(it, "i8")
	default:
		e.push(it, "")
	}
	e.put("conv."+to, "")
	e.made(stackType(to))
}

func (e *emitter) field(in *Insn) {
	class, name := in.Ref.Class, in.Ref.Name
	static := in.Op <= opPutstatic
	var value, object item
	if in.Op == opPutstatic || in.Op == opPutfield {
		value = e.pop()
	}
	typ := e.l.table.class(class)
	if !static {
		object = e.pop()
		if object.null && in.Op == opGetfield && (class == outcome || strings.HasPrefix(class, netPackage)) {
			// Of a nil that was made here: it holds nothing.
			if name == "ok" {
				e.integer(0)
			} else {
				e.have(item{typ: "null", null: true})
			}
			return
		}
		if structType(object.typ) && (class == outcome || typ == object.typ) {
			typ = object.typ
		}
	}
	if object.typ == heardType {
		e.openHeard(object, e.at)
		return
	}
	if strings.HasPrefix(typ, "may(") && name == "ok" && !object.null {
		inner := element(typ)
		e.push(object, "")
		e.put("ldfld", typ+" value "+inner)
		if inner == "str" {
			e.callRuntime("C:able/net/Ops", "present", true, []string{"str"})
		} else {
			e.put("ldnull", "")
			e.put("cgt.un", "")
		}
		e.made("i4")
		return
	}
	var stored string
	if e.l.manifest.Has(typ) {
		m, ok := e.l.manifest.Field(typ, name)
		if !ok || m.Static != static {
			e.lack(map[bool]string{true: in.Ref.Desc, false: "V"}[value.typ == ""], "the .NET runtime does not have %s.%s yet", plainName(typ), name)
			return
		}
		stored = m.Result
	} else {
		if e.l.program.Classes[class] == nil || !e.l.emitted(class) {
			e.refuse("the .NET runtime does not have %s yet", plainName(typ))
		}
		stored = e.l.table.field(class, name, in.Ref.Desc)
	}
	if typ == "C:"+outcome {
		e.refuse("a result whose type is not known")
	}
	if object.null {
		e.refuse("a field of null")
	}
	e.l.mention(typ)
	e.l.mention(stored)
	arg := typ + " " + name + " " + stored
	switch in.Op {
	case opGetstatic:
		e.put("ldsfld", arg)
	case opPutstatic:
		e.pushStored(value, stored)
		e.put("stsfld", arg)
		return
	case opGetfield:
		if unionType(typ) {
			e.readUnion(object, class, name, e.at)
			return
		}
		e.push(object, "")
		e.put("ldfld", arg)
	case opPutfield:
		e.push(object, "")
		e.pushStored(value, stored)
		e.put("stfld", arg)
		return
	}
	e.loaded(stored)
	if t := stackType(stored); number(t) && in.Ref.Desc[0] == 'L' {
		e.made(boxOf(stored)) // the JVM has an object
	} else {
		e.made(t)
	}
}
