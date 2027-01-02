package clr

import (
	"slices"
	"strings"
)

// A new object of .NET is all zeros, and nil, 0 and false are zeros too. A
// constructor that stores them again is long enough to be called each time an
// object is made; without them RyuJIT expands it in place, and mostly to
// nothing.

// blank takes the stores of zeros out of the beginning of a constructor, as
// far as only its own fields are stored there.
func (e *emitter) blank() {
	if e.m.Name != "<init>" {
		return
	}
	stores, uses := e.uses()
	own := "C:" + e.m.Class.Name + " "
	zero := map[int]bool{} // variables that hold one
	full := map[string]bool{}
	gone := map[int]bool{}
	for i := 0; i < len(e.code); i++ {
		o := e.code[i]
		switch {
		case i == 0 && o.name == ":" && !e.jumpsTo(o.arg):
		case o.name == "ldarg" || o.name == "ldloc" || o.name == "site" || isZero(o):
		case o.name == "call" && strings.HasPrefix(o.arg, "obj <init> "):
		case o.name == "stloc":
			if i > 0 && isZero(e.code[i-1]) && stores[o.local] == 1 && uses[o.local] == 1 {
				zero[o.local] = true
			}
		case o.name == "stfld" && strings.HasPrefix(o.arg, own) && i >= 2:
			value := e.code[i-1]
			if nothing := isZero(value) || value.name == "ldloc" && zero[value.local]; !nothing {
				full[o.arg] = true
			} else if object := e.code[i-2]; !full[o.arg] && object.name == "ldarg" && object.arg == "0" {
				gone[i-2], gone[i-1], gone[i] = true, true, true
				for k := range e.code[:i] {
					if x := e.code[k]; value.name == "ldloc" && x.name == "stloc" && x.local == value.local {
						gone[k-1], gone[k] = true, true
					}
				}
			}
		default:
			i = len(e.code)
		}
	}
	if len(gone) == 0 {
		return
	}
	var code []op
	for i, o := range e.code {
		if !gone[i] {
			code = append(code, o)
		}
	}
	e.code = code
}

func (e *emitter) jumpsTo(label string) bool {
	return slices.ContainsFunc(e.code, func(o op) bool { return o.name != ":" && strings.Contains(o.arg, label) })
}

// isZero reports an instruction that gives a value of zeros only.
func isZero(o op) bool {
	switch o.name {
	case "ldnull":
		return true
	case "ldc.i4", "ldc.i8":
		return o.arg == "0"
	case "call":
		w := strings.Fields(o.arg)
		return len(w) == 4 && w[1] == "nil" && w[2] == "static" && (strings.HasPrefix(w[0], "may(") || strings.HasPrefix(w[0], "opt("))
	}
	return false
}
