package clr

import (
	"fmt"
	"strings"
)

// Types are spelled as the writer (v12/clr/writer) reads them:
//
//	i4 i8 r4 r8         what the stack holds; also i1 u1 i2 u2 u4 u8 bool ch in storage
//	str                 a String
//	obj                 any object
//	C:able/prog/X       a class
//	V:able/prog/X       a union (unions.go)
//	arr(T)              an Array T
//	res(T) opt(T)       a !T and a ?T
//	may(T)              a ?T whose T says itself that it is not there: an object or a String
//	[]T                 a .NET array
//	&T                  a place inside one
//	box:T               a number of which the source has an object (boxes.go)
//	null                the constant, until it is used as something
//
// An integer is an i4 when it is known to fit, whatever its Able type, and an
// i8 otherwise: the same number either way, a u64 above the i64 as its bits.

func stackType(t string) string {
	switch t {
	case "i1", "u1", "i2", "u2", "i4", "bool", "ch":
		return "i4"
	case "u4", "i8", "u8":
		return "i8"
	}
	return t
}

func number(t string) bool { return t == "i4" || t == "i8" || t == "r4" || t == "r8" }

func floats(t string) bool { return t == "r4" || t == "r8" }

// structType reports types that are not references on .NET though the JVM's are.
func structType(t string) bool {
	return t == "str" || unionType(t) || strings.HasPrefix(t, "res(") || strings.HasPrefix(t, "opt(") || strings.HasPrefix(t, "may(")
}

// optional is the type of a ?T.
func optional(t string) string {
	if t == "str" || strings.HasPrefix(t, "C:") && t != "C:able/prog/Unit" || strings.HasPrefix(t, "arr(") {
		return "may(" + t + ")"
	}
	return "opt(" + t + ")"
}

func refType(t string) bool { return !number(t) && !structType(t) && t != "" }

func element(t string) string {
	if strings.HasPrefix(t, "[]") {
		return t[2:]
	}
	if i := strings.IndexByte(t, '('); i > 0 && strings.HasSuffix(t, ")") {
		return t[i+1 : len(t)-1]
	}
	return ""
}

// size of an element, 0 when the JIT has to tell.
func elementSize(t string) int {
	switch t {
	case "i1", "u1", "bool":
		return 1
	case "i2", "u2":
		return 2
	case "i4", "u4", "r4", "ch":
		return 4
	case "i8", "u8", "r8":
		return 8
	}
	return 0
}

// Table is what META-INF/able-net-types says.
type Table struct {
	arrays  map[string]string // element types by class
	fields  map[string]string // types by Class.name
	methods map[string][]string
	hosts   map[string]string // Class.method -> package/function
	unions  map[string]*union // classes that are structs here (unions.go)
}

func ReadTable(text string, unions map[string]*union) (*Table, error) {
	t := &Table{unions: unions, arrays: map[string]string{}, fields: map[string]string{}, methods: map[string][]string{}, hosts: map[string]string{}}
	type line struct{ words []string }
	var later []line
	for _, row := range strings.Split(text, "\n") {
		words := strings.Split(row, " ")
		switch {
		case row == "":
		case words[0] == "array" && len(words) == 3:
			t.arrays[words[1]] = words[2]
		case words[0] == "host" && len(words) == 4:
			t.hosts[words[1]] = words[2] + "/" + words[3]
		case words[0] == "field" && len(words) == 4, words[0] == "method" && len(words) >= 4:
			later = append(later, line{words})
		default:
			return nil, fmt.Errorf("damaged table of types: %q", row)
		}
	}
	for class, elem := range t.arrays {
		t.arrays[class] = "name:" + elem
	}
	for _, l := range later {
		if l.words[0] == "field" {
			t.fields[l.words[1]+"."+l.words[2]] = t.name(l.words[3])
			continue
		}
		types := make([]string, len(l.words)-3)
		for i, w := range l.words[3:] {
			types[i] = t.name(w)
		}
		t.methods[l.words[1]+l.words[2]] = types
	}
	return t, nil
}

var scalars = map[string]string{"i8": "i1", "u8": "u1", "i16": "i2", "u16": "u2", "i32": "i4", "u32": "u4", "i64": "i8", "u64": "u8",
	"isize": "i8", "usize": "u8", "f32": "r4", "f64": "r8", "bool": "bool", "char": "ch", "void": "void"}

// name is the type that the lowering calls so.
func (t *Table) name(name string) string {
	if s := scalars[name]; s != "" {
		return s
	}
	outer, inner, generic := strings.Cut(name, "<")
	name = strings.ReplaceAll(outer, ".", "/")
	if generic {
		name += "<" + inner
	}
	return t.class(name)
}

// class is the type of a class as class files name it.
func (t *Table) class(name string) string {
	if strings.HasPrefix(name, "[") {
		return t.desc(name)
	}
	if elem := t.arrays[name]; elem != "" {
		return "arr(" + t.name(strings.TrimPrefix(elem, "name:")) + ")"
	}
	switch name {
	case "java/lang/String":
		return "str"
	case "", "java/lang/Object", "java/lang/Long", "java/lang/Integer", "java/lang/Double", "java/lang/Float", "java/lang/Boolean", "java/lang/Number":
		return "obj"
	}
	if rest, ok := strings.CutPrefix(name, netPackage); ok {
		if i := strings.IndexByte(rest, '<'); i > 0 {
			of := t.name(rest[i+1 : len(rest)-1])
			if rest[:i] == "Result" {
				return "res(" + of + ")"
			}
			return optional(of)
		}
	}
	if t.unions[name] != nil {
		return unionPrefix + name
	}
	return "C:" + name
}

// desc is the type of a descriptor. An integer of 64 bits may be less: callers
// that know better look in the table.
func (t *Table) desc(desc string) string {
	switch desc[0] {
	case 'J':
		return "i8"
	case 'I', 'Z', 'B', 'S', 'C':
		return "i4"
	case 'F':
		return "r4"
	case 'D':
		return "r8"
	case 'V':
		return "void"
	case '[':
		switch desc[1] {
		case 'B':
			return "[]u1"
		case 'Z':
			return "[]bool"
		case 'S':
			return "[]i2"
		case 'C':
			return "[]u2"
		}
		return "[]" + t.desc(desc[1:])
	}
	return t.class(classOf(desc))
}

// signature is what a method of the program takes and returns.
func (t *Table) signature(class, name, desc string) (params []string, result string) {
	args, r := splitDesc(desc)
	if class == programClass {
		if types := t.methods[name+desc]; types != nil {
			// What a function captures comes before its parameters.
			for _, a := range args[:len(args)+1-len(types)] {
				params = append(params, t.desc(a))
			}
			for _, p := range types[1:] {
				params = append(params, stackType(p))
			}
			return params, stackType(types[0])
		}
	}
	for _, a := range args {
		params = append(params, t.desc(a))
	}
	return params, t.desc(r)
}

func splitDesc(desc string) ([]string, string) { return params(desc) }

func (t *Table) field(class, name, desc string) string {
	if f := t.fields[class+"."+name]; f != "" {
		return stackType(f)
	}
	return t.desc(desc)
}

const programClass = "able/prog/Program"

// join is the type of a value that is one thing or the other; "" when no one
// can use it.
func join(a, b string) string {
	switch {
	case a == b:
		return a
	case a == "" || b == "":
		return ""
	case strings.HasPrefix(a, boxPrefix) || strings.HasPrefix(b, boxPrefix):
		return joinBoxes(a, b)
	case a == "null" && !number(b):
		return b
	case b == "null" && !number(a):
		return a
	case a == "i4" && b == "i8", a == "i8" && b == "i4":
		return "i8"
	case number(a) || number(b), structType(a) && structType(b) && !unionType(a) && !unionType(b):
		// Two results of different types are one class on the JVM, but not here.
		return ""
	}
	return "obj"
}
