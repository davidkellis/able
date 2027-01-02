package clr

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// emitter translates one method. It first runs over the blocks without writing,
// until the type of every variable at every join is known, and then writes.
//
// The stack of the source is not the stack of the result: a constant, a local
// variable or a comparison waits in stack until something takes it, everything
// else goes into a temporary variable. So .NET's stack is empty where control
// joins, as protected ranges need it.
type emitter struct {
	l       *linker
	m       *Method
	b       *Body
	plan    *plan
	spans   *spans
	live    []map[int]bool
	regions *regions
	frames  []*state
	quiet   bool
	code    []op
	locals  []string
	places  map[string]int
	temps   int
	labels  int
	stack   []item
	slots   []string
	block   int
	at      int  // the instruction
	risky   bool // it may raise an error
	free    int  // where arithmetic overflows without telling the place
	placed  bool // there are places
	result  string
	returns bool // through the place behind all protected ranges
	again   func(block int)
	lacks   []string // what the runtime for .NET does not have
}

// state is what is known where a block begins.
type state struct{ slots, stack []string }

// op is an instruction of the result. local is the variable it names, or -1.
type op struct {
	name, arg string
	local     int
}

type form byte

const (
	inConst form = iota
	inSlot       // a local variable of the source
	inTemp       // a variable of the result
	inCmp        // the comparison of a and b
	inNew        // an object whose constructor has not run
)

// item is a value on the source's stack.
type item struct {
	typ  string
	form form
	n    int64 // constant, or the variable
	f    float64
	text string // of a string constant, or the class of inNew
	str  bool   // a string constant
	null bool   // the constant null
	key  string // of a temporary
	a, b *item
	kind string // of a comparison: the type of both sides
	un   bool   // compare as unsigned
	// outside makes a comparison the question whether a is not less than b.
	outside bool
	order   int // of floats: what an unordered comparison gives
}

type unsupported struct{ what string }

func (e *emitter) refuse(format string, args ...any) {
	panic(unsupported{fmt.Sprintf(format, args...)})
}

// lack notes what the runtime for .NET does not have, and goes on with a value
// in its place, so that a refusal names everything that a method needs.
func (e *emitter) lack(result, format string, args ...any) {
	e.lacks = append(e.lacks, fmt.Sprintf(format, args...))
	if t := stackType(e.l.table.desc(result)); t != "void" {
		e.made(t)
	}
}

func (e *emitter) put(name, arg string) {
	if !e.quiet {
		e.code = append(e.code, op{name, arg, -1})
	}
}

func (e *emitter) putLocal(name, key, typ string) {
	if e.quiet {
		return
	}
	n, ok := e.places[key]
	if !ok {
		n = len(e.locals)
		e.places[key] = n
		e.locals = append(e.locals, plain(typ))
		e.l.mention(typ)
	}
	e.code = append(e.code, op{name, strconv.Itoa(n), n})
}

func slotKey(slot int, typ string) string   { return "v" + strconv.Itoa(slot) + ":" + plain(typ) }
func stackKey(depth int, typ string) string { return "s" + strconv.Itoa(depth) + ":" + plain(typ) }

func (e *emitter) emit() (err error) {
	defer func() {
		if p := recover(); p != nil {
			if u, ok := p.(unsupported); ok {
				e.lacks = append(e.lacks, u.what)
			} else {
				panic(p)
			}
		}
		if len(e.lacks) > 0 {
			err = &Unsupported{e.lacks}
		}
	}()
	f := e.b.Flow
	e.frames = make([]*state, len(f.Blocks))
	e.places = map[string]int{}
	params, result := e.l.table.signature(e.m.Class.Name, e.m.written(), e.m.Desc)
	e.result = result
	first := &state{slots: make([]string, e.m.MaxLocals+1)}
	if !e.m.Static() {
		params = append([]string{e.l.owner(e.m.Class.Name)}, params...)
	}
	descs, _ := splitDesc(e.m.Desc)
	if !e.m.Static() {
		descs = append([]string{"L"}, descs...)
	}
	var at []int
	slot := 0
	for i, p := range params {
		at = append(at, slot)
		if e.live[0][slot] {
			first.slots[slot] = p
		}
		slot += slotsOf(descs[i])
	}
	e.frames[0] = first
	e.quiet = true
	work, queued := []int{0}, make([]bool, len(f.Blocks))
	e.again = func(b int) {
		if !queued[b] {
			queued[b] = true
			work = append(work, b)
		}
	}
	for len(work) > 0 {
		b := work[0]
		work, queued[b] = work[1:], false
		e.run(b)
	}
	e.again = func(int) {}
	e.quiet, e.temps = false, 0
	for i, p := range params {
		if first.slots[at[i]] != "" {
			e.put("ldarg", strconv.Itoa(i))
			if i == 0 && !e.m.Static() && unionType(p) {
				e.put("ldobj", p) // a struct's methods get its place
			}
			e.putLocal("stloc", slotKey(at[i], p), p)
		}
	}
	e.slots = append([]string(nil), first.slots...)
	for _, w := range e.plan.entry[0] {
		e.enter(w) // a loop that begins with the method
	}
	for _, w := range e.plan.fills[0] {
		e.beginFill(w)
	}
	for b := range f.Blocks {
		if f.Blocks[b].order < 0 || e.frames[b] == nil && len(e.regions.all) == 0 {
			continue // nothing leads to it
		}
		e.regions.open(e, b)
		e.run(b)
		e.regions.close(e, b)
	}
	if e.returns {
		e.put(":", "ret")
		if e.result != "void" {
			e.putLocal("ldloc", "ret", e.result)
		}
		e.put("ret", "")
	}
	e.barriers()
	e.tidy()
	return nil
}

// run translates a block.
func (e *emitter) run(b int) {
	f := e.b.Flow
	block := f.Blocks[b]
	s := e.frames[b]
	if s == nil {
		e.refuse("a block that nothing enters")
	}
	e.block = b
	e.slots = append([]string(nil), s.slots...)
	e.stack = e.stack[:0]
	for d, t := range s.stack {
		if t == "null" {
			e.stack = append(e.stack, item{typ: t, null: true})
			continue
		}
		e.stack = append(e.stack, item{typ: t, form: inTemp, key: stackKey(d, t)})
	}
	for _, h := range block.Catches {
		e.enterHandler(h, -1)
	}
	for k := block.Start; k < block.End; k++ {
		e.risky = e.l.program.raises(e.b, k)
		e.step(k)
		e.risky = false
		for _, w := range e.plan.refill[k] {
			e.takeFill(w)
		}
		if views := e.plan.refreshed(f, k); len(views) > 0 {
			for _, w := range views {
				e.look(w)
			}
		}
	}
	if last := &e.m.Code[block.End-1]; !jumps(last.Op) && !ends(last.Op) {
		e.jump(f.Of[block.End])
	}
}

// reach notes what a block is entered with.
func (e *emitter) reach(to int, slots []string, stack []string) {
	s := e.frames[to]
	if s == nil {
		s = &state{slots: make([]string, len(slots)), stack: append([]string(nil), stack...)}
		for i := range slots {
			if e.live[to][i] {
				s.slots[i] = slots[i]
			}
		}
		e.frames[to] = s
		e.again(to)
		return
	}
	changed := false
	for i, have := range s.slots {
		if !e.live[to][i] {
			continue
		}
		if t := join(have, slots[i]); t != have {
			s.slots[i], changed = t, true
		}
	}
	if len(s.stack) != len(stack) {
		e.refuse("stacks of different depth meet")
	}
	for i, have := range s.stack {
		if t := join(have, stack[i]); t != have {
			if t == "" {
				e.refuse("a %s and a %s meet on the stack", have, stack[i])
			}
			s.stack[i], changed = t, true
		}
	}
	if changed {
		e.again(to)
	}
}

// enterHandler makes the variables ready for a handler: all, or one that was
// just stored.
func (e *emitter) enterHandler(h, slot int) {
	if e.quiet {
		e.reach(h, e.slots, []string{e.regions.caught(h)})
		return
	}
	for i, want := range e.frames[h].slots {
		if have := e.slots[i]; want != "" && have != "" && have != want && (slot < 0 || i == slot) {
			e.push(item{typ: have, form: inSlot, n: int64(i)}, want)
			e.putLocal("stloc", slotKey(i, want), want)
		}
	}
}

// edge writes what has to happen on the way from this block to another.
func (e *emitter) edge(to int) {
	types := make([]string, len(e.stack))
	for i, it := range e.stack {
		types[i] = it.typ
		if it.form == inNew {
			e.refuse("an object without its constructor crosses a jump")
		}
	}
	if e.quiet {
		e.reach(to, e.slots, types)
		return
	}
	s := e.frames[to]
	var moved []int
	for d, want := range s.stack {
		if want == "null" {
			continue
		}
		if it := e.stack[d]; it.form != inTemp || it.key != stackKey(d, want) {
			e.push(it, want)
			moved = append(moved, d)
		}
	}
	for i := len(moved) - 1; i >= 0; i-- {
		want := s.stack[moved[i]]
		e.putLocal("stloc", stackKey(moved[i], want), want)
	}
	for i, want := range s.slots {
		if have := e.slots[i]; want != "" && have != want {
			e.push(item{typ: have, form: inSlot, n: int64(i)}, want)
			e.putLocal("stloc", slotKey(i, want), want)
		}
	}
	for _, w := range e.plan.entry[to] {
		if !w.loop.Blocks[e.block] {
			e.enter(w)
		}
	}
	for _, w := range e.plan.fills[to] {
		if !w.loop.Blocks[e.block] {
			e.beginFill(w)
		}
	}
}

// enter makes a view before its loop.
func (e *emitter) enter(w *view) {
	if w.row != nil {
		e.enterRow(w)
		return
	}
	typ := e.l.table.class(w.class)
	e.push(item{typ: e.slots[w.slot], form: inSlot, n: int64(w.slot)}, typ)
	e.putLocal("stloc", viewKey(w, "array"), typ)
	e.look(w)
}

func viewKey(w *view, part string) string { return "w" + strconv.Itoa(w.id) + part }

// look takes the storage and the size of an array.
func (e *emitter) look(w *view) {
	typ := e.l.table.class(w.class)
	e.putLocal("ldloc", viewKey(w, "array"), typ)
	// Not the address of the size itself: RyuJIT may keep such a variable in memory.
	e.putLocal("ldloca", "count", "i4")
	look := "view"
	if Real(w.array).Param >= 0 {
		look = "known"
	}
	e.callRuntime(typ, look, true, []string{typ, "&i4"})
	e.putLocal("stloc", viewKey(w, "data"), "&"+element(typ))
	e.putLocal("ldloc", "count", "i4")
	e.putLocal("stloc", viewKey(w, "size"), "i4")
	if w.wide {
		e.putLocal("ldloc", viewKey(w, "size"), "i4")
		e.put("conv.u8", "")
		e.putLocal("stloc", viewKey(w, "wide"), "i8")
	}
}

// jump leads to another block, what has to happen on the way first.
func (e *emitter) jump(to int) {
	e.edge(to)
	if e.quiet {
		return
	}
	name, label := e.regions.way(e, e.block, to)
	e.put(name, label)
}

// branch leads to one block if a comparison holds and to another if not. test
// writes the jump for it to a label.
func (e *emitter) branch(yes, no int, test func(label string)) {
	if e.quiet {
		e.edge(yes)
		e.edge(no)
		test("")
		return
	}
	// Does the way need anything but a jump?
	mark, temps := len(e.code), e.temps
	e.edge(yes)
	name, label := e.regions.way(e, e.block, yes)
	plain := len(e.code) == mark && name == "br"
	e.code, e.temps = e.code[:mark], temps
	if plain {
		test(label)
		e.jump(no)
		return
	}
	pad := e.label()
	test(pad)
	e.jump(no)
	e.put(":", pad)
	e.jump(yes)
}

func (e *emitter) label() string {
	if e.quiet {
		return "x"
	}
	e.labels++
	return "x" + strconv.Itoa(e.labels)
}

func (e *emitter) pop() item {
	it := e.stack[len(e.stack)-1]
	e.stack = e.stack[:len(e.stack)-1]
	return it
}

func (e *emitter) have(it item) { e.stack = append(e.stack, it) }

// made puts the value on .NET's stack into a temporary that the source's stack
// holds.
func (e *emitter) made(typ string) {
	e.have(e.temp(typ))
}

func (e *emitter) temp(typ string) item {
	it := item{typ: typ, form: inTemp, key: "t" + strconv.Itoa(e.temps)}
	e.temps++
	e.putLocal("stloc", it.key, typ)
	return it
}

func (e *emitter) integer(n int64) {
	t := "i8"
	if n == int64(int32(n)) {
		t = "i4"
	}
	e.have(item{typ: t, n: n})
}

// push puts an item on .NET's stack as a type.
func (e *emitter) push(it item, want string) {
	if want == "" || want == "null" {
		want = it.typ
	}
	if inner, ok := unboxed(it.typ); ok && (it.form == inConst || it.form == inCmp) {
		box := it.typ
		it.typ = stackType(inner)
		e.push(it, "")
		e.convert(box, want)
		return
	}
	switch it.form {
	case inConst:
		switch {
		case it.str && refType(want) && want != "str":
			e.put("strobj", fmt.Sprintf("%x", it.text)) // always the same object
			return
		case it.str:
			e.put("str", fmt.Sprintf("%x", it.text))
		case it.null:
			if structType(want) {
				e.putLocal("ldloc", "zero:"+want, want)
			} else {
				e.put("ldnull", "")
			}
			return
		case want == "i8" || it.typ == "i8" && want != "i4":
			e.put("ldc.i8", strconv.FormatInt(it.n, 10))
			return
		case it.typ == "i4" || it.typ == "i8":
			e.put("ldc.i4", strconv.FormatInt(int64(int32(it.n)), 10))
			return
		case it.typ == "r4" || it.typ == "r8":
			bits := math.Float64bits(it.f)
			if it.typ == "r4" {
				bits = uint64(math.Float32bits(float32(it.f)))
			}
			e.put("ldc."+it.typ, strconv.FormatUint(bits, 16))
			return
		default:
			e.refuse("a constant of type %s", it.typ)
		}
	case inSlot:
		e.putLocal("ldloc", slotKey(int(it.n), it.typ), it.typ)
	case inTemp:
		e.putLocal("ldloc", it.key, it.typ)
	case inCmp:
		if it.outside {
			// Not less is not (less): .NET has no such instruction.
			e.push(*it.a, it.kind)
			e.push(*it.b, it.kind)
			e.put("clt.un", "")
			e.put("ldc.i4", "0")
			e.put("ceq", "")
			break
		}
		e.push(*it.a, it.kind)
		e.push(*it.b, it.kind)
		name := "compare"
		if it.un {
			name = "compareUnsigned"
		} else if it.order > 0 {
			name = "compareG"
		}
		e.callRuntime("C:able/net/Ops", name, true, []string{it.kind, it.kind})
	case inNew:
		e.refuse("an object is used before its constructor has run")
	}
	e.convert(it.typ, want)
}

func (e *emitter) convert(from, to string) {
	if inner, ok := unboxed(from); ok && from != to && to != "" {
		if outer, ok := unboxed(to); ok || number(to) {
			if !ok {
				outer = to
			}
			e.convert(stackType(inner), stackType(outer))
			return
		}
		e.box(inner)
		from = "obj"
	}
	switch {
	case from == to || to == "":
	case from == "i4" && to == "i8":
		e.put("conv.i8", "")
	case from == "i8" && to == "i4":
		e.put("conv.i4", "")
	case number(from) || number(to):
		e.refuse("a %s where a %s is needed (instruction %d)", from, to, e.m.Code[e.at].PC)
	case from == "str":
		if to != "obj" {
			e.refuse("a String where a %s is needed", to)
		}
		e.callRuntime("C:able/net/Ops", "box", true, []string{"str"})
	case to == "str":
		e.callRuntime("C:able/net/Ops", "unbox", true, []string{"obj"})
	case unionType(from) && !structType(to):
		e.toObject(from, to)
	case unionType(to) && !structType(from):
		e.toUnion(to)
	case structType(from):
		if structType(to) {
			e.refuse("a %s where a %s is needed", from, to)
		}
		e.l.mention(from)
		e.put("box", from)
	case structType(to):
		e.l.mention(to)
		if strings.HasPrefix(to, "opt(") || strings.HasPrefix(to, "may(") {
			e.callRuntime(to, "of", true, []string{"obj"})
			break
		}
		e.put("unbox.any", to)
	}
}

// pushStored puts an item on .NET's stack as what storage of a type takes.
func (e *emitter) pushStored(it item, t string) {
	s := stackType(t)
	if s == "i8" && it.typ == "i4" && t != "i8" && it.form != inConst {
		e.push(it, "i4")
		e.put("conv.i8", "")
	} else {
		e.push(it, s)
	}
	switch t {
	case "i1", "u1", "i2", "u2", "u4":
		e.put("conv."+t, "")
	}
}

// loaded makes what storage gives a value of the stack.
func (e *emitter) loaded(t string) {
	if t == "u4" {
		e.put("conv.u8", "")
	}
}

// callRuntime calls a method of the runtime whose arguments are on .NET's stack
// with exactly these types, and returns its result type.
func (e *emitter) callRuntime(typ, name string, static bool, args []string) string {
	m, ok := e.l.manifest.Method(typ, name, static, args)
	if !ok {
		e.refuse("the .NET runtime does not have %s.%s(%s) yet", plainName(typ), name, strings.Join(args, ", "))
	}
	e.l.mention(typ)
	e.putCall("call", m)
	return m.Result
}

func (e *emitter) putCall(name string, m Member) {
	kind := "instance"
	if m.Static {
		kind = "static"
	}
	e.put(name, strings.Join(append([]string{m.Type, m.Name, kind, m.Result}, m.Params...), " "))
}

func plainName(typ string) string {
	return strings.ReplaceAll(strings.TrimPrefix(strings.TrimPrefix(typ, "C:"), unionPrefix), "/", ".")
}

// spill saves waiting items that read a variable which is about to change.
func (e *emitter) spill(slot int) {
	reads := func(it *item) bool { return it != nil && it.form == inSlot && it.n == int64(slot) }
	for i := range e.stack {
		it := &e.stack[i]
		if reads(it) || it.form == inCmp && (reads(it.a) || reads(it.b)) {
			e.push(*it, "")
			*it = e.temp(it.typ)
		}
	}
}

func (e *emitter) storeSlot(slot int, it item) {
	if it.form == inNew {
		e.refuse("an object is stored before its constructor has run")
	}
	block := e.b.Flow.Blocks[e.block]
	e.spill(slot)
	e.push(it, "")
	if it.typ == "null" {
		it.typ = "obj"
	}
	e.slots[slot] = it.typ
	e.putLocal("stloc", slotKey(slot, it.typ), it.typ)
	for _, h := range block.Catches {
		e.enterHandler(h, slot)
	}
}
