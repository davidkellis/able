package clr

import (
	"slices"
	"strings"
)

// Local variables that only carry a value from one instruction to the next make
// the code of a method longer, and RyuJIT decides by length and form what it
// expands in place. fib was 1.5 times slower for them.

// tidy takes needless variables and jumps out of a method.
func (e *emitter) tidy() {
	for before := -1; before != len(e.code); {
		before = len(e.code)
		e.parameters()
		e.drop()
		e.keepOnStack()
		e.blank()
	}
	e.rotate()
}

// uses counts the stores of each variable and its other uses.
func (e *emitter) uses() (stores, uses []int) {
	stores, uses = make([]int, len(e.locals)), make([]int, len(e.locals))
	for _, o := range e.code {
		if o.local >= 0 {
			if o.name == "stloc" {
				stores[o.local]++
			} else {
				uses[o.local]++
			}
		}
	}
	return stores, uses
}

// parameters reads a parameter that never changes where it is.
func (e *emitter) parameters() {
	stores, _ := e.uses()
	addressed := make([]bool, len(e.locals))
	for _, o := range e.code {
		if o.name == "ldloca" {
			addressed[o.local] = true
		}
	}
	from := map[int]string{}
	i := 0
	for ; i+1 < len(e.code) && e.code[i].name == "ldarg" && e.code[i+1].name == "stloc"; i += 2 {
		if l := e.code[i+1].local; stores[l] == 1 && !addressed[l] {
			from[l] = e.code[i].arg
		}
	}
	if len(from) == 0 {
		return
	}
	var code []op
	for at, o := range e.code {
		arg, ok := from[o.local]
		switch {
		case at < i && (ok || at+1 < i && o.name == "ldarg" && from[e.code[at+1].local] != ""): // it was copied here
		case ok:
			code = append(code, op{"ldarg", arg, -1})
		default:
			code = append(code, o)
		}
	}
	e.code = code
}

// drop takes out values that nothing uses and jumps to what follows.
func (e *emitter) drop() {
	_, uses := e.uses()
	var code []op
	for i, o := range e.code {
		switch {
		case o.name == "stloc" && uses[o.local] == 0:
			o = op{"pop", "", -1}
		case o.name == "br" && i+1 < len(e.code) && e.code[i+1].name == ":" && e.code[i+1].arg == o.arg:
			continue
		}
		if n := len(code); o.name == "pop" && n > 0 && (code[n-1].name == "ldloc" || code[n-1].name == "ldarg" || code[n-1].name == "ldnull") {
			code = code[:n-1]
			continue
		}
		code = append(code, o)
	}
	e.code = code
}

// keepOnStack leaves a value on the stack that is stored once and loaded once,
// if it is at the top again where it is loaded. It was computed before what
// stands between, and still is.
func (e *emitter) keepOnStack() {
	stores, uses := e.uses()
	stored := map[int]int{} // where, in the code without jumps up to here
	gone := make([]bool, len(e.code))
	for i, o := range e.code {
		if o.name == "ldloc" {
			if from, ok := stored[o.local]; ok && e.level(from+1, i, gone) {
				gone[from], gone[i] = true, true
			}
		}
		if _, _, straight := stackEffect(o); !straight {
			clear(stored)
		}
		if o.name == "stloc" && stores[o.local] == 1 && uses[o.local] == 1 {
			stored[o.local] = i
		}
	}
	at := 0
	e.code = slices.DeleteFunc(e.code, func(op) bool { at++; return gone[at-1] })
}

// level reports whether a stretch of code leaves the stack as it found it and
// takes nothing that was there.
func (e *emitter) level(from, to int, gone []bool) bool {
	depth := 0
	for i := from; i < to; i++ {
		if gone[i] {
			// The value stays where it is. One from before the stretch would lie
			// below ours where its own use needs it on top.
			if o := e.code[i]; o.name == "ldloc" && !e.storedIn(o.local, from, i) {
				return false
			}
			continue
		}
		pops, pushes, ok := stackEffect(e.code[i])
		if depth -= pops; !ok || depth < 0 {
			return false
		}
		depth += pushes
	}
	return depth == 0
}

func (e *emitter) storedIn(local, from, to int) bool {
	return slices.ContainsFunc(e.code[from:to], func(o op) bool { return o.name == "stloc" && o.local == local })
}

// stackEffect tells how many values an instruction takes and leaves; ok is
// false for one after which another may not follow, or that others lead to.
func stackEffect(o op) (pops, pushes int, ok bool) {
	switch o.name {
	case "barrier": // what stands before it is a statement of its own
		return 0, 0, false
	case "site":
		return 0, 0, true
	case "ldloc", "ldloca", "ldarg", "ldnull", "ldc.i4", "ldc.i8", "ldc.r4", "ldc.r8", "str", "ldsfld", "sizeof":
		return 0, 1, true
	case "stloc", "pop", "stsfld":
		return 1, 0, true
	case "add", "sub", "mul", "div", "rem", "add.ovf", "sub.ovf", "mul.ovf", "and", "or", "xor", "shl", "shr", "shr.un", "ceq", "cgt", "clt", "cgt.un", "clt.un":
		return 2, 1, true
	case "neg", "ldfld", "ldobj", "box", "castclass":
		return 1, 1, true
	case "stfld", "stobj":
		return 2, 0, true
	case "call", "callvirt", "newobj":
		w := strings.Fields(o.arg)
		pops = len(w) - 4
		if o.name == "newobj" {
			return pops, 1, true
		}
		if w[2] == "instance" {
			pops++
		}
		if w[3] != "void" {
			pushes = 1
		}
		return pops, pushes, true
	}
	if strings.HasPrefix(o.name, "conv.") {
		return 1, 1, true
	}
	return 0, 0, false
}
