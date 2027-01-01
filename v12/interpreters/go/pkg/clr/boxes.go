package clr

import "strings"

// The JVM's numbers in objects (a Long for every integer, a Boolean, a Double,
// a Float) stay numbers here for as long as the translator sees where they come
// from: a value of type "box:T" is a T of which the source has an object. It
// becomes one when something takes an object that may be anything.

const boxPrefix = "box:"

// boxes are the JVM's classes of numbers, and what their objects hold.
var boxes = map[string]string{"java/lang/Long": "i8", "java/lang/Boolean": "bool", "java/lang/Double": "r8", "java/lang/Float": "r4"}

// unboxed is what a value holds that is an object in the source only.
func unboxed(t string) (string, bool) { return strings.CutPrefix(t, boxPrefix) }

// boxOf is the type of an object that holds a number.
func boxOf(t string) string {
	if t == "bool" {
		return boxPrefix + t
	}
	return boxPrefix + stackType(t)
}

// plain is the type of the variable that holds a value.
func plain(t string) string {
	if inner, ok := unboxed(t); ok {
		return stackType(inner)
	}
	return t
}

// joinBoxes is the type of a value that is one of two, a number in an object
// among them.
func joinBoxes(a, b string) string {
	x, one := unboxed(a)
	y, two := unboxed(b)
	if one && two && x != "bool" && y != "bool" && !floats(x) && !floats(y) {
		return boxPrefix + "i8"
	}
	if number(a) || number(b) {
		return ""
	}
	return "obj"
}

// box makes an object of the number on .NET's stack.
func (e *emitter) box(inner string) {
	switch inner {
	case "i4":
		e.put("conv.i8", "")
		inner = "i8"
	}
	e.put("box", inner)
}

// number of a boxed item, or of an object.
func (e *emitter) unbox(it item, class string) {
	if inner, ok := unboxed(it.typ); ok {
		it.typ = stackType(inner)
		e.have(it)
		return
	}
	e.push(it, "obj")
	e.put("unbox.any", boxes[class])
	e.made(stackType(boxes[class]))
}

// boxing translates the methods that make and read the JVM's numbers in
// objects.
func (e *emitter) boxing(in *Insn, args []item) bool {
	inner := boxes[in.Ref.Class]
	if inner == "" {
		return false
	}
	switch in.Ref.Name {
	case "valueOf":
		if in.Ref.Desc[1] == 'L' {
			return false
		}
		it := args[0]
		if inner == "i8" {
			inner = it.typ
		}
		it.typ = boxOf(inner)
		e.have(it)
	case "longValue", "booleanValue", "doubleValue", "floatValue":
		if want := map[string]string{"longValue": "i8", "booleanValue": "bool", "doubleValue": "r8", "floatValue": "r4"}[in.Ref.Name]; want != inner {
			return false
		}
		e.unbox(args[0], in.Ref.Class)
	default:
		return false
	}
	return true
}

// without are the ways to give a method of the runtime numbers instead of
// objects that hold them, all first. A method that takes a number where the
// JVM's takes an object means the same.
func without(types []string) [][]string {
	var at []int
	for i, t := range types {
		if _, ok := unboxed(t); ok {
			at = append(at, i)
		}
	}
	var ways [][]string
	for object := 0; object < 1<<len(at); object++ {
		way := append([]string(nil), types...)
		for b, i := range at {
			inner, _ := unboxed(types[i])
			if object&(1<<b) != 0 {
				way[i] = "obj"
			} else if inner == "i4" {
				way[i] = "i8"
			} else {
				way[i] = inner
			}
		}
		ways = append(ways, way)
	}
	return ways
}
