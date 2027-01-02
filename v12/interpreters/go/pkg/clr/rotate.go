package clr

import "strings"

// conditional reports the branches that take one or two values.
func conditional(name string) bool {
	name = strings.TrimSuffix(name, ".un")
	return strings.Contains(" beq bne bge bgt ble blt brtrue brfalse ", " "+name+" ")
}

// testSize is how long the test of a loop may be that is written twice.
const testSize = 16

// rotate writes the test at the beginning of a loop again where a round ends,
// so that a round has one jump instead of two. RyuJIT would do it, but not if
// the test has the store of a variable, or looks long to it.
func (e *emitter) rotate() {
	labels := map[string]int{}
	for i, o := range e.code {
		if o.name == ":" {
			labels[o.arg] = i
		}
	}
	var code []op
	for i, o := range e.code {
		if at, ok := labels[o.arg]; ok && o.name == "br" && at < i {
			if test := e.testAt(at); test != nil {
				code = append(code, test...)
				continue
			}
		}
		code = append(code, o)
	}
	e.code = code
}

// testAt is the code from a label to the branch of a test and where it goes on,
// or nil if something else stands there.
func (e *emitter) testAt(at int) []op {
	for i := at + 1; i < len(e.code)-1 && i <= at+testSize; i++ {
		o, next := e.code[i], e.code[i+1]
		switch {
		case o.name == ":" || o.name == "br" || o.name == "switch" || o.name == "leave" || o.name == "ret" || o.name == "throw" || o.name == "try" || o.name == "site":
			return nil
		case conditional(o.name):
			if next.name != ":" && next.name != "br" {
				return nil
			}
			return append(append([]op(nil), e.code[at+1:i+1]...), op{"br", next.arg, -1})
		}
	}
	return nil
}
